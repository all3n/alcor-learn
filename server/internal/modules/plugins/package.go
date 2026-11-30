package plugins

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	manifestFilename  = "manifest.json"
	wasmFilename      = "plugin.wasm"
	checksumFilename  = "plugin.wasm.sha256"
	signatureFilename = "signature.ed25519"
)

// VerifiedPackage is safe to compile but still requires permission approval before activation.
type VerifiedPackage struct {
	Manifest    Manifest
	ManifestRaw []byte
	WASM        []byte
	Digest      [sha256.Size]byte
}

// TrustStore holds administrator-configured publisher keys by stable key ID.
type TrustStore map[string]ed25519.PublicKey

// Verifier authenticates immutable plugin directories.
type Verifier struct {
	Trust       TrustStore
	HostVersion Version
	ABI         string
	Catalog     *Catalog
}

func (v Verifier) LoadDirectory(path string) (VerifiedPackage, error) {
	manifestRaw, err := readPackageFile(path, manifestFilename, 256<<10)
	if err != nil {
		return VerifiedPackage{}, err
	}
	manifest, err := ParseManifest(manifestRaw)
	if err != nil {
		return VerifiedPackage{}, err
	}
	if manifest.ABI != v.ABI {
		return VerifiedPackage{}, fmt.Errorf("unsupported ABI %q", manifest.ABI)
	}
	if !HostCompatible(v.HostVersion, manifest.Host) {
		return VerifiedPackage{}, fmt.Errorf("plugin requires host %q, current host is %s", manifest.Host, v.HostVersion)
	}
	if v.Catalog == nil {
		return VerifiedPackage{}, fmt.Errorf("capability catalog is required")
	}
	if err := v.Catalog.Validate(manifest); err != nil {
		return VerifiedPackage{}, err
	}
	publicKey, ok := v.Trust[manifest.PublisherKeyID]
	if !ok {
		return VerifiedPackage{}, fmt.Errorf("publisher key %q is not trusted", manifest.PublisherKeyID)
	}

	wasm, err := readPackageFile(path, wasmFilename, 64<<20)
	if err != nil {
		return VerifiedPackage{}, err
	}
	checksumRaw, err := readPackageFile(path, checksumFilename, 1<<10)
	if err != nil {
		return VerifiedPackage{}, err
	}
	expected, err := hex.DecodeString(strings.TrimSpace(string(checksumRaw)))
	if err != nil || len(expected) != sha256.Size {
		return VerifiedPackage{}, fmt.Errorf("invalid %s", checksumFilename)
	}
	wasmDigest := sha256.Sum256(wasm)
	if !bytes.Equal(expected, wasmDigest[:]) {
		return VerifiedPackage{}, fmt.Errorf("plugin WASM checksum mismatch")
	}

	signatureRaw, err := readPackageFile(path, signatureFilename, 1<<10)
	if err != nil {
		return VerifiedPackage{}, err
	}
	signature, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(signatureRaw)))
	if err != nil {
		return VerifiedPackage{}, fmt.Errorf("decode signature: %w", err)
	}
	digest := packageDigest(manifestRaw, wasmDigest)
	if !ed25519.Verify(publicKey, digest[:], signature) {
		return VerifiedPackage{}, fmt.Errorf("plugin signature is invalid")
	}
	return VerifiedPackage{Manifest: manifest, ManifestRaw: manifestRaw, WASM: wasm, Digest: digest}, nil
}

func packageDigest(manifest []byte, wasmDigest [sha256.Size]byte) [sha256.Size]byte {
	hash := sha256.New()
	_, _ = hash.Write(manifest)
	_, _ = hash.Write([]byte{0})
	_, _ = hash.Write(wasmDigest[:])
	var digest [sha256.Size]byte
	copy(digest[:], hash.Sum(nil))
	return digest
}

func readPackageFile(dir, name string, limit int64) ([]byte, error) {
	path := filepath.Join(dir, name)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%s must be a regular file", name)
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("%s exceeds %d bytes", name, limit)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	return data, nil
}
