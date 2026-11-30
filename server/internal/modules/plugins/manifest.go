package plugins

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	ManifestVersion = 1
	SourceV1        = "source/v1"
)

var pluginIDPattern = regexp.MustCompile(`^[a-z0-9]+(?:[.-][a-z0-9]+)*$`)

// Manifest is the signed, immutable identity and capability declaration of a plugin version.
type Manifest struct {
	ManifestVersion int             `json:"manifest_version"`
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Version         string          `json:"version"`
	Host            string          `json:"host"`
	ABI             string          `json:"abi"`
	Capabilities    []Capability    `json:"capabilities"`
	Permissions     Permissions     `json:"permissions"`
	ConfigSchema    json.RawMessage `json:"config_schema"`
	PublisherKeyID  string          `json:"publisher_key_id"`
}

// Capability binds a versioned host contract to exported WASM entrypoints.
type Capability struct {
	Type        string            `json:"type"`
	Entrypoints map[string]string `json:"entrypoints"`
}

// Permissions are denied by default and approved by the host before activation.
type Permissions struct {
	NetworkDomains []string `json:"network_domains,omitempty"`
	SecretRefs     []string `json:"secret_refs,omitempty"`
	KVMaxBytes     int64    `json:"kv_max_bytes,omitempty"`
	Schedule       bool     `json:"schedule,omitempty"`
	Budget         Budget   `json:"budget"`
}

// Budget limits one plugin invocation.
type Budget struct {
	Timeout        time.Duration `json:"-"`
	TimeoutText    string        `json:"timeout"`
	MemoryMiB      uint32        `json:"memory_mib"`
	MaxInputBytes  uint32        `json:"max_input_bytes"`
	MaxOutputBytes uint32        `json:"max_output_bytes"`
}

func (b *Budget) UnmarshalJSON(data []byte) error {
	type wire Budget
	var value wire
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*b = Budget(value)
	if b.TimeoutText != "" {
		d, err := time.ParseDuration(b.TimeoutText)
		if err != nil {
			return fmt.Errorf("budget.timeout: %w", err)
		}
		b.Timeout = d
	}
	return nil
}

func (b Budget) MarshalJSON() ([]byte, error) {
	type wire Budget
	value := wire(b)
	if value.TimeoutText == "" && b.Timeout > 0 {
		value.TimeoutText = b.Timeout.String()
	}
	return json.Marshal(value)
}

// ParseManifest decodes and validates a manifest without applying host compatibility policy.
func ParseManifest(data []byte) (Manifest, error) {
	var manifest Manifest
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&manifest); err != nil {
		return Manifest{}, fmt.Errorf("decode manifest: %w", err)
	}
	if err := manifest.Validate(); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

// Validate checks the stable package contract.
func (m Manifest) Validate() error {
	var problems []error
	if m.ManifestVersion != ManifestVersion {
		problems = append(problems, fmt.Errorf("manifest_version must be %d", ManifestVersion))
	}
	if !pluginIDPattern.MatchString(m.ID) {
		problems = append(problems, errors.New("id must contain lowercase letters, numbers, dots or hyphens"))
	}
	if strings.TrimSpace(m.Name) == "" || len(m.Name) > 128 {
		problems = append(problems, errors.New("name must contain 1 to 128 characters"))
	}
	if _, err := ParseVersion(m.Version); err != nil {
		problems = append(problems, fmt.Errorf("version: %w", err))
	}
	if strings.TrimSpace(m.Host) == "" {
		problems = append(problems, errors.New("host compatibility range is required"))
	}
	if m.ABI == "" {
		problems = append(problems, errors.New("abi is required"))
	}
	if len(m.Capabilities) == 0 {
		problems = append(problems, errors.New("at least one capability is required"))
	}
	seen := map[string]bool{}
	for _, capability := range m.Capabilities {
		if capability.Type == "" || seen[capability.Type] {
			problems = append(problems, fmt.Errorf("capability %q is empty or duplicated", capability.Type))
		}
		seen[capability.Type] = true
		if len(capability.Entrypoints) == 0 {
			problems = append(problems, fmt.Errorf("capability %q has no entrypoints", capability.Type))
		}
	}
	if len(m.ConfigSchema) == 0 || !json.Valid(m.ConfigSchema) {
		problems = append(problems, errors.New("config_schema must be valid JSON"))
	}
	if m.PublisherKeyID == "" {
		problems = append(problems, errors.New("publisher_key_id is required"))
	}
	if m.Permissions.Budget.Timeout <= 0 || m.Permissions.Budget.Timeout > 5*time.Minute {
		problems = append(problems, errors.New("budget.timeout must be between 1ns and 5m"))
	}
	if m.Permissions.Budget.MemoryMiB < 1 || m.Permissions.Budget.MemoryMiB > 256 {
		problems = append(problems, errors.New("budget.memory_mib must be between 1 and 256"))
	}
	if m.Permissions.Budget.MaxInputBytes == 0 || m.Permissions.Budget.MaxOutputBytes == 0 {
		problems = append(problems, errors.New("budget input and output limits must be positive"))
	}
	return errors.Join(problems...)
}

// Version is a strict semantic version without pre-release metadata.
type Version struct{ Major, Minor, Patch int }

func ParseVersion(value string) (Version, error) {
	var version Version
	if _, err := fmt.Sscanf(value, "%d.%d.%d", &version.Major, &version.Minor, &version.Patch); err != nil || version.String() != value {
		return Version{}, fmt.Errorf("expected major.minor.patch, got %q", value)
	}
	return version, nil
}

func (v Version) String() string { return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch) }

func compareVersion(a, b Version) int {
	if a.Major != b.Major {
		return a.Major - b.Major
	}
	if a.Minor != b.Minor {
		return a.Minor - b.Minor
	}
	return a.Patch - b.Patch
}

// HostCompatible supports exact versions and whitespace-separated >=, >, <=, < constraints.
func HostCompatible(host Version, constraint string) bool {
	for _, token := range strings.Fields(constraint) {
		op := "="
		value := token
		for _, candidate := range []string{">=", "<=", ">", "<", "="} {
			if strings.HasPrefix(token, candidate) {
				op, value = candidate, strings.TrimPrefix(token, candidate)
				break
			}
		}
		wanted, err := ParseVersion(value)
		if err != nil {
			return false
		}
		cmp := compareVersion(host, wanted)
		if (op == "=" && cmp != 0) || (op == ">=" && cmp < 0) || (op == "<=" && cmp > 0) || (op == ">" && cmp <= 0) || (op == "<" && cmp >= 0) {
			return false
		}
	}
	return strings.TrimSpace(constraint) != ""
}
