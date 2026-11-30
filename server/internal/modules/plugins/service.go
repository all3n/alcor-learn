package plugins

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

type Service interface {
	List(context.Context) ([]InstallationDTO, error)
	Get(context.Context, string) (InstallationDTO, error)
	InstallDirectory(context.Context, string, bool, uint64, string) (InstallationDTO, error)
	InstallFromRegistry(context.Context, string, string, string, bool, uint64) (InstallationDTO, error)
	CheckUpdate(context.Context, string) (RegistryEntry, bool, error)
	ApplyUpdate(context.Context, string, uint64) (InstallationDTO, bool, error)
	Approve(context.Context, string, string, uint64) (InstallationDTO, error)
	SetEnabled(context.Context, string, bool) (InstallationDTO, error)
	SetUpdatePolicy(context.Context, string, string) (InstallationDTO, error)
	Rollback(context.Context, string, uint64) (InstallationDTO, error)
	Uninstall(context.Context, string, uint64) error
	Operations(context.Context, string, int) ([]Operation, error)
	Invoke(context.Context, string, string, string, []byte) ([]byte, error)
}

type service struct {
	repo       Repository
	tx         database.Transactor
	verifier   Verifier
	runtime    Runtime
	storeRoot  string
	registries map[string]Registry
	enabled    bool
	now        func() time.Time
}

func NewService(repo Repository, tx database.Transactor, verifier Verifier, storeRoot string, enabled bool, registries ...map[string]Registry) Service {
	configured := map[string]Registry{}
	if len(registries) > 0 {
		configured = registries[0]
	}
	return &service{repo: repo, tx: tx, verifier: verifier, runtime: Runtime{}, storeRoot: storeRoot, registries: configured, enabled: enabled, now: time.Now}
}

func DecodeTrustStore(values map[string]string) (TrustStore, error) {
	store := TrustStore{}
	for keyID, encoded := range values {
		raw, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("plugins.trusted_keys.%s must be a base64 Ed25519 public key", keyID)
		}
		store[keyID] = ed25519.PublicKey(raw)
	}
	return store, nil
}

func (s *service) List(ctx context.Context) ([]InstallationDTO, error) {
	installations, err := s.repo.ListInstallations(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]InstallationDTO, 0, len(installations))
	for _, installation := range installations {
		dto, err := s.dto(ctx, installation)
		if err != nil {
			return nil, err
		}
		out = append(out, dto)
	}
	return out, nil
}

func (s *service) Get(ctx context.Context, id string) (InstallationDTO, error) {
	installation, err := s.repo.GetInstallation(ctx, id)
	if err != nil {
		return InstallationDTO{}, err
	}
	return s.dto(ctx, installation)
}

func (s *service) InstallDirectory(ctx context.Context, sourceDir string, approve bool, actor uint64, registry string) (InstallationDTO, error) {
	if !s.enabled {
		return InstallationDTO{}, errs.ErrForbidden.WithMessage("动态插件功能已关闭")
	}
	pkg, err := s.verifier.LoadDirectory(sourceDir)
	if err != nil {
		return InstallationDTO{}, errs.ErrValidation.WithMessage("插件包校验失败").Wrap(err)
	}
	destination := filepath.Join(s.storeRoot, pkg.Manifest.ID, pkg.Manifest.Version)
	created, err := copyPackageDirectory(sourceDir, destination)
	if err != nil {
		return InstallationDTO{}, err
	}
	cleanup := func() {
		if created {
			_ = os.RemoveAll(destination)
		}
	}
	permissionsJSON, _ := json.Marshal(pkg.Manifest.Permissions)
	now := s.now().UTC()
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		existing, getErr := s.repo.GetVersion(ctx, pkg.Manifest.ID, pkg.Manifest.Version)
		switch {
		case getErr == nil && existing.Digest != hex.EncodeToString(pkg.Digest[:]):
			return errs.ErrConflict.WithMessage("相同插件版本已存在但内容不同")
		case getErr == nil:
		case errors.Is(getErr, gorm.ErrRecordNotFound):
			record := &VersionRecord{PluginID: pkg.Manifest.ID, Version: pkg.Manifest.Version, Digest: hex.EncodeToString(pkg.Digest[:]), Manifest: string(pkg.ManifestRaw), PackagePath: destination, Health: "installed", InstalledAt: now}
			if err := s.repo.CreateVersion(ctx, record); err != nil {
				return err
			}
		default:
			return getErr
		}
		permission := &PermissionRecord{PluginID: pkg.Manifest.ID, Version: pkg.Manifest.Version, Declaration: string(permissionsJSON), Approved: approve, CreatedAt: now}
		if approve {
			permission.ApprovedBy, permission.ApprovedAt = &actor, &now
		}
		if err := s.repo.SavePermission(ctx, permission); err != nil {
			return err
		}
		installation, getErr := s.repo.GetInstallation(ctx, pkg.Manifest.ID)
		if errors.Is(getErr, gorm.ErrRecordNotFound) {
			installation = Installation{PluginID: pkg.Manifest.ID, UpdatePolicy: UpdateManual, Registry: registry, CreatedAt: now}
		} else if getErr != nil {
			return getErr
		}
		if registry != "" {
			installation.Registry = registry
		}
		if err := s.repo.SaveInstallation(ctx, &installation); err != nil {
			return err
		}
		return s.repo.CreateOperation(ctx, completedOperation(pkg.Manifest.ID, "install", "", pkg.Manifest.Version, now))
	})
	if err != nil {
		cleanup()
		return InstallationDTO{}, err
	}
	if approve {
		if _, err := s.activate(ctx, pkg.Manifest.ID, pkg.Manifest.Version, "activate", actor); err != nil {
			return InstallationDTO{}, err
		}
	}
	return s.Get(ctx, pkg.Manifest.ID)
}

func (s *service) InstallFromRegistry(ctx context.Context, registryName, id, version string, approve bool, actor uint64) (InstallationDTO, error) {
	registry, ok := s.registries[registryName]
	if !ok {
		return InstallationDTO{}, errs.ErrNotFound.WithMessage("插件仓库不存在")
	}
	dir, cleanup, err := registry.FetchPackage(ctx, id, version)
	if err != nil {
		return InstallationDTO{}, errs.ErrValidation.WithMessage("下载插件失败").Wrap(err)
	}
	defer cleanup()
	return s.InstallDirectory(ctx, dir, approve, actor, registryName)
}

func (s *service) CheckUpdate(ctx context.Context, id string) (RegistryEntry, bool, error) {
	installation, err := s.repo.GetInstallation(ctx, id)
	if err != nil {
		return RegistryEntry{}, false, err
	}
	registry, ok := s.registries[installation.Registry]
	if !ok || installation.CurrentVersion == "" {
		return RegistryEntry{}, false, nil
	}
	entries, err := registry.Available(ctx, id)
	if err != nil {
		return RegistryEntry{}, false, err
	}
	entry, found := SelectUpdate(installation.CurrentVersion, installation.UpdatePolicy, entries)
	return entry, found, nil
}

func (s *service) ApplyUpdate(ctx context.Context, id string, actor uint64) (InstallationDTO, bool, error) {
	if !s.enabled {
		return InstallationDTO{}, false, errs.ErrForbidden.WithMessage("动态插件功能已关闭")
	}
	installation, err := s.repo.GetInstallation(ctx, id)
	if err != nil {
		return InstallationDTO{}, false, err
	}
	entry, found, err := s.CheckUpdate(ctx, id)
	if err != nil || !found {
		return InstallationDTO{}, false, err
	}
	registry := s.registries[installation.Registry]
	dir, cleanup, err := registry.FetchPackage(ctx, id, entry.Version)
	if err != nil {
		return InstallationDTO{}, false, err
	}
	defer cleanup()
	pkg, err := s.verifier.LoadDirectory(dir)
	if err != nil {
		return InstallationDTO{}, false, err
	}
	currentRecord, err := s.repo.GetVersion(ctx, id, installation.CurrentVersion)
	if err != nil {
		return InstallationDTO{}, false, err
	}
	currentManifest, err := ParseManifest([]byte(currentRecord.Manifest))
	if err != nil {
		return InstallationDTO{}, false, err
	}
	if permissionsExpanded(currentManifest.Permissions, pkg.Manifest.Permissions) {
		dto, installErr := s.InstallDirectory(ctx, dir, false, actor, installation.Registry)
		if installErr != nil {
			return InstallationDTO{}, false, installErr
		}
		return dto, false, errs.ErrConflict.WithMessage("新版本扩大了权限，已安装但需要管理员批准")
	}
	dto, err := s.InstallDirectory(ctx, dir, true, actor, installation.Registry)
	return dto, err == nil, err
}

func permissionsExpanded(old, next Permissions) bool {
	if next.KVMaxBytes > old.KVMaxBytes || (next.Schedule && !old.Schedule) || next.Budget.MemoryMiB > old.Budget.MemoryMiB || next.Budget.MaxInputBytes > old.Budget.MaxInputBytes || next.Budget.MaxOutputBytes > old.Budget.MaxOutputBytes || next.Budget.Timeout > old.Budget.Timeout {
		return true
	}
	contains := func(values []string, wanted string) bool {
		for _, value := range values {
			if value == wanted {
				return true
			}
		}
		return false
	}
	for _, domain := range next.NetworkDomains {
		if !contains(old.NetworkDomains, domain) {
			return true
		}
	}
	for _, secret := range next.SecretRefs {
		if !contains(old.SecretRefs, secret) {
			return true
		}
	}
	return false
}

func (s *service) Approve(ctx context.Context, id, version string, actor uint64) (InstallationDTO, error) {
	permission, err := s.repo.GetPermission(ctx, id, version)
	if err != nil {
		return InstallationDTO{}, err
	}
	now := s.now().UTC()
	permission.Approved, permission.ApprovedBy, permission.ApprovedAt = true, &actor, &now
	if err := s.repo.SavePermission(ctx, &permission); err != nil {
		return InstallationDTO{}, err
	}
	return s.activate(ctx, id, version, "activate", actor)
}

func (s *service) activate(ctx context.Context, id, version, action string, actor uint64) (InstallationDTO, error) {
	record, err := s.repo.GetVersion(ctx, id, version)
	if err != nil {
		return InstallationDTO{}, err
	}
	permission, err := s.repo.GetPermission(ctx, id, version)
	if err != nil {
		return InstallationDTO{}, err
	}
	if !permission.Approved {
		return InstallationDTO{}, errs.ErrForbidden.WithMessage("插件权限尚未批准")
	}
	pkg, err := s.verifier.LoadDirectory(record.PackagePath)
	if err != nil {
		return InstallationDTO{}, errs.ErrValidation.WithMessage("已安装插件校验失败").Wrap(err)
	}
	loaded, err := s.runtime.Load(ctx, pkg)
	if err != nil {
		return InstallationDTO{}, errs.ErrValidation.WithMessage("插件健康检查失败").Wrap(err)
	}
	_ = loaded.Close(ctx)
	now := s.now().UTC()
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		installation, err := s.repo.GetInstallation(ctx, id)
		if err != nil {
			return err
		}
		from := installation.CurrentVersion
		if from != version {
			installation.PreviousVersion = from
		}
		installation.CurrentVersion, installation.Enabled = version, true
		if err := s.repo.SaveInstallation(ctx, &installation); err != nil {
			return err
		}
		return s.repo.CreateOperation(ctx, completedOperation(id, action, from, version, now))
	})
	if err != nil {
		return InstallationDTO{}, err
	}
	return s.Get(ctx, id)
}

func (s *service) SetEnabled(ctx context.Context, id string, enabled bool) (InstallationDTO, error) {
	installation, err := s.repo.GetInstallation(ctx, id)
	if err != nil {
		return InstallationDTO{}, err
	}
	if enabled && installation.CurrentVersion == "" {
		return InstallationDTO{}, errs.ErrConflict.WithMessage("插件没有已激活版本")
	}
	installation.Enabled = enabled
	if err := s.repo.SaveInstallation(ctx, &installation); err != nil {
		return InstallationDTO{}, err
	}
	return s.Get(ctx, id)
}

func (s *service) SetUpdatePolicy(ctx context.Context, id, policy string) (InstallationDTO, error) {
	if policy != UpdateManual && policy != UpdatePatch && policy != UpdateMinor {
		return InstallationDTO{}, errs.ErrValidation.WithMessage("更新策略必须是 manual、patch 或 minor")
	}
	installation, err := s.repo.GetInstallation(ctx, id)
	if err != nil {
		return InstallationDTO{}, err
	}
	installation.UpdatePolicy = policy
	if err := s.repo.SaveInstallation(ctx, &installation); err != nil {
		return InstallationDTO{}, err
	}
	return s.Get(ctx, id)
}

func (s *service) Rollback(ctx context.Context, id string, actor uint64) (InstallationDTO, error) {
	installation, err := s.repo.GetInstallation(ctx, id)
	if err != nil {
		return InstallationDTO{}, err
	}
	if installation.PreviousVersion == "" {
		return InstallationDTO{}, errs.ErrConflict.WithMessage("没有可回滚版本")
	}
	return s.activate(ctx, id, installation.PreviousVersion, "rollback", actor)
}

func (s *service) Uninstall(ctx context.Context, id string, actor uint64) error {
	installation, err := s.repo.GetInstallation(ctx, id)
	if err != nil {
		return err
	}
	count, err := s.repo.CountChannelReferences(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return errs.ErrConflict.WithMessage("插件仍被内容渠道引用")
	}
	versions, err := s.repo.ListVersions(ctx, id)
	if err != nil {
		return err
	}
	now := s.now().UTC()
	if err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.DeletePermissions(ctx, id); err != nil {
			return err
		}
		if err := s.repo.DeleteVersions(ctx, id); err != nil {
			return err
		}
		if err := s.repo.DeleteInstallation(ctx, id); err != nil {
			return err
		}
		return s.repo.CreateOperation(ctx, completedOperation(id, "uninstall", installation.CurrentVersion, "", now))
	}); err != nil {
		return err
	}
	for _, version := range versions {
		_ = os.RemoveAll(version.PackagePath)
	}
	_ = os.Remove(filepath.Join(s.storeRoot, id))
	return nil
}

func (s *service) Operations(ctx context.Context, id string, limit int) ([]Operation, error) {
	return s.repo.ListOperations(ctx, id, limit)
}

func (s *service) Invoke(ctx context.Context, id, capabilityType, logicalEntrypoint string, input []byte) ([]byte, error) {
	if !s.enabled {
		return nil, errs.ErrForbidden.WithMessage("动态插件功能已关闭")
	}
	installation, err := s.repo.GetInstallation(ctx, id)
	if err != nil {
		return nil, err
	}
	if !installation.Enabled || installation.CurrentVersion == "" {
		return nil, errs.ErrConflict.WithMessage("插件未启用")
	}
	record, err := s.repo.GetVersion(ctx, id, installation.CurrentVersion)
	if err != nil {
		return nil, err
	}
	pkg, err := s.verifier.LoadDirectory(record.PackagePath)
	if err != nil {
		return nil, errs.ErrValidation.WithMessage("已安装插件校验失败").Wrap(err)
	}
	var exportedName string
	for _, capability := range pkg.Manifest.Capabilities {
		if capability.Type == capabilityType {
			exportedName = capability.Entrypoints[logicalEntrypoint]
			break
		}
	}
	if exportedName == "" {
		return nil, errs.ErrValidation.WithMessage("插件不支持请求的能力入口")
	}
	loaded, err := s.runtime.Load(ctx, pkg)
	if err != nil {
		return nil, errs.ErrValidation.WithMessage("插件加载失败").Wrap(err)
	}
	defer loaded.Close(context.Background())
	return loaded.Invoke(ctx, exportedName, input)
}

func (s *service) dto(ctx context.Context, installation Installation) (InstallationDTO, error) {
	version := installation.CurrentVersion
	if version == "" {
		versions, err := s.repo.ListVersions(ctx, installation.PluginID)
		if err != nil || len(versions) == 0 {
			return InstallationDTO{Installation: installation}, err
		}
		version = versions[0].Version
	}
	record, err := s.repo.GetVersion(ctx, installation.PluginID, version)
	if err != nil {
		return InstallationDTO{}, err
	}
	manifest, err := ParseManifest([]byte(record.Manifest))
	if err != nil {
		return InstallationDTO{}, err
	}
	permission, err := s.repo.GetPermission(ctx, installation.PluginID, version)
	if err != nil {
		return InstallationDTO{}, err
	}
	return InstallationDTO{Installation: installation, Name: manifest.Name, Capabilities: manifest.Capabilities, Permissions: manifest.Permissions, Approved: permission.Approved, Digest: record.Digest, Health: record.Health, ConfigSchema: manifest.ConfigSchema}, nil
}

func completedOperation(id, action, from, to string, now time.Time) *Operation {
	return &Operation{PluginID: id, Action: action, Status: "succeeded", FromVersion: from, ToVersion: to, StartedAt: now, FinishedAt: &now}
}

func copyPackageDirectory(source, destination string) (bool, error) {
	if info, err := os.Stat(destination); err == nil && info.IsDir() {
		return false, nil
	}
	temp := destination + ".tmp-" + fmt.Sprint(time.Now().UnixNano())
	if err := os.MkdirAll(temp, 0o700); err != nil {
		return false, err
	}
	cleanup := func(err error) (bool, error) { _ = os.RemoveAll(temp); return false, err }
	for _, name := range []string{manifestFilename, wasmFilename, checksumFilename, signatureFilename} {
		data, err := readPackageFile(source, name, 64<<20)
		if err != nil {
			return cleanup(err)
		}
		if err := os.WriteFile(filepath.Join(temp, name), data, 0o600); err != nil {
			return cleanup(err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
		return cleanup(err)
	}
	if err := os.Rename(temp, destination); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "exist") {
			return cleanup(nil)
		}
		return cleanup(err)
	}
	return true, nil
}
