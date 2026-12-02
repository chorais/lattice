// Package operator realises the WS-14-C operator estate (ECOS-F:14:3,
// AUTHORITY-ECOS-F-14-3-COMMISSION-01 plus ADDENDUM-01..05 and
// AUTHORITY-ECOS-F-14-3B-COMMISSION-01): provider configuration, document
// craft and object lifecycle operations over the certified substrate.
//
// Layering: the package composes the certified surfaces (internal/store,
// internal/repository, internal/addressing, internal/registryseam) and adds
// no provider behaviour and no Store semantics. Every lifecycle operation
// enters the repository layer (Registry Mode) exactly as the addressing
// resolver does; nothing bypasses admission.
//
// Import semantics (ADDENDUM-05 round-trip, E2E-10): import persists only
// when the record identity is absent. When the identity is present and the
// stored record is byte-identical to the imported document, import succeeds
// as a disclosed no-op (CREATED vs PRESENT-IDENTICAL is disclosed). When the
// identity is present with different content, import refuses ET-1. This is
// an operator-layer convention: the certified admission path is never
// asked to overwrite (store persist is fail-closed on duplicate identity,
// IA-01 §9.3) and retirement is never reversed (DEL-3 terminality holds).
package operator

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config is the operator provider configuration (F14-3B-D1, F14-3-D6):
// provider selection is configuration only — switching providers never
// requires implementation modification (AC-CLI-8, AC-B3-7).
type Config struct {
	// Provider is the declared provider name (filesystem, sqlite, postgres).
	Provider string `yaml:"provider"`
	// Location is the storage root (filesystem, sqlite) or connection
	// string (postgres).
	Location string `yaml:"location"`
}

// Declared provider posture and configuration resolution order.
const (
	// DefaultProvider is the provider used when nothing else declares one.
	DefaultProvider = "filesystem"
	// DefaultConfigPath is the default operator configuration file,
	// resolved against the working directory.
	DefaultConfigPath = ".lattice/config.yaml"
	// EnvProvider names the environment variable overriding the config
	// file's provider (LATTICE_PROVIDER).
	EnvProvider = "LATTICE_PROVIDER"
	// EnvLocation names the environment variable overriding the config
	// file's location (LATTICE_LOCATION).
	EnvLocation = "LATTICE_LOCATION"
)

// DeclaredProviders lists the certified provider estate (AC-CLI-8: all
// three demonstrated through executable workflows).
var DeclaredProviders = []string{"filesystem", "sqlite", "postgres"}

// ProviderDeclared reports whether name is a declared provider.
func ProviderDeclared(name string) bool {
	for _, p := range DeclaredProviders {
		if p == name {
			return true
		}
	}
	return false
}

// LoadConfigFile reads an operator configuration file. An absent file is a
// legitimate, deterministic outcome (zero config, no error) so that a fresh
// installation resolves to defaults; a malformed file is an error.
func LoadConfigFile(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Config{}, nil
		}
		return Config{}, fmt.Errorf("operator: config file %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("operator: config file %s is not parseable YAML: %w", path, err)
	}
	return cfg, nil
}

// SaveConfigFile writes an operator configuration file (lattice provider
// use). Parent directories are created as needed.
func SaveConfigFile(path string, cfg Config) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("operator: config directory %s: %w", dir, err)
		}
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("operator: config encode: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("operator: config write %s: %w", path, err)
	}
	return nil
}

// ResolveConfig resolves the effective provider configuration in declared
// precedence order: explicit flags, then environment (LATTICE_PROVIDER /
// LATTICE_LOCATION), then the configuration file, then defaults
// (AC-CLI-7: providers configurable through operator-visible surfaces).
// The resolved provider must be declared; an undeclared provider is an
// error, never a synthesised fallback.
func ResolveConfig(providerFlag, locationFlag, configPath string) (Config, error) {
	if configPath == "" {
		configPath = DefaultConfigPath
	}
	cfg := Config{Provider: DefaultProvider}
	file, err := LoadConfigFile(configPath)
	if err != nil {
		return Config{}, err
	}
	if file.Provider != "" {
		cfg.Provider = file.Provider
	}
	if file.Location != "" {
		cfg.Location = file.Location
	}
	if v := os.Getenv(EnvProvider); v != "" {
		cfg.Provider = v
	}
	if v := os.Getenv(EnvLocation); v != "" {
		cfg.Location = v
	}
	if providerFlag != "" {
		cfg.Provider = providerFlag
	}
	if locationFlag != "" {
		cfg.Location = locationFlag
	}
	if !ProviderDeclared(cfg.Provider) {
		return Config{}, fmt.Errorf("operator: provider %q is not declared (declared: filesystem, sqlite, postgres)", cfg.Provider)
	}
	return cfg, nil
}
