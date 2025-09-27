// Package config gère la configuration de l'application
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config représente la configuration de l'application
type Config struct {
	Capture    CaptureConfig    `yaml:"capture"`
	Output     OutputConfig     `yaml:"output"`
	Processing ProcessingConfig `yaml:"processing"`
	Advanced   AdvancedConfig   `yaml:"advanced"`
}

// CaptureConfig contient les paramètres de capture réseau
type CaptureConfig struct {
	Interface string `yaml:"interface"`
	Port      int    `yaml:"port"`
	BPFFilter string `yaml:"bpf_filter"`
	Timeout   int    `yaml:"timeout"`
}

// OutputConfig contient les paramètres de sortie
type OutputConfig struct {
	LogFile  string `yaml:"log_file"`
	LogLevel string `yaml:"log_level"`
	Format   string `yaml:"format"`
}

// ProcessingConfig contient les paramètres de traitement
type ProcessingConfig struct {
	JA4Enabled     bool `yaml:"ja4_enabled"`
	LogErrors      bool `yaml:"log_errors"`
	MaxConcurrent  int  `yaml:"max_concurrent"`
}

// AdvancedConfig contient les paramètres avancés
type AdvancedConfig struct {
	BufferSize  int  `yaml:"buffer_size"`
	BlockingMode bool `yaml:"blocking_mode"`
}

// validateFilePath ensures the file path is secure and doesn't allow path traversal
// Checks that the path is within allowed directory boundaries
func validateFilePath(path string) error {
	// Clean the path to resolve any relative components
	cleanPath := filepath.Clean(path)
	
	// Check if the path contains path traversal sequences
	if strings.Contains(cleanPath, "..") {
		return fmt.Errorf("file path contains invalid characters: %s", path)
	}
	
	// Get current working directory and compute absolute path in one flow
	// to ensure the path is within allowed directory boundaries
	currentDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("error getting current directory: %v", err)
	}
	
	absPath, err := filepath.Abs(cleanPath)
	if err != nil {
		return fmt.Errorf("invalid file path: %v", err)
	}
	
	// Ensure the absolute path is within the current directory
	if !strings.HasPrefix(absPath, currentDir) {
		return fmt.Errorf("file path is outside the allowed directory: %s", path)
	}
	
	return nil
}

// validateYAMLContent performs basic validation on YAML content
// to prevent potential vulnerabilities during unmarshaling
func validateYAMLContent(data []byte) error {
	// Check for potential Billion Laughs attack patterns
	// by looking for excessive repetition of keys
	content := string(data)
	
	// Look for excessive repetition of common configuration keys
	if strings.Count(content, "interface:") > 10 {
		return fmt.Errorf("configuration contains excessive interface definitions")
	}
	if strings.Count(content, "port:") > 10 {
		return fmt.Errorf("configuration contains excessive port definitions")
	}
	if strings.Count(content, "bpf_filter:") > 10 {
		return fmt.Errorf("configuration contains excessive bpf_filter definitions")
	}
	
	// Check for extremely long strings that might indicate memory exhaustion attempts
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		if len(line) > 10000 { // Arbitrary limit to prevent extremely long lines
			return fmt.Errorf("configuration contains lines that are too long")
		}
	}
	
	return nil
}

// validateInterfaceName validates the network interface name
func validateInterfaceName(iface string) error {
	if iface == "any" {
		return nil // "any" is a special interface name used by pcap
	}
	
	// Interface names should match typical OS interface naming patterns
	// Allow alphanumeric characters, hyphens, underscores, and dots
	// Maximum length of 15 characters is common for most systems
	if len(iface) == 0 || len(iface) > 15 {
		return fmt.Errorf("interface name must be 1-15 characters: %s", iface)
	}
	
	// Regular expression for valid interface names
	// Allows alphanumeric, hyphens, underscores, and dots
	validName := regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
	if !validName.MatchString(iface) {
		return fmt.Errorf("interface name contains invalid characters: %s", iface)
	}
	
	return nil
}

// validateConfig performs validation on loaded configuration
func validateConfig(config *Config) error {
	// Validate capture settings
	if config.Capture.Port < 1 || config.Capture.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got: %d", config.Capture.Port)
	}
	
	// Validate interface name
	if err := validateInterfaceName(config.Capture.Interface); err != nil {
		return fmt.Errorf("invalid capture interface: %v", err)
	}
	
	// Validate buffer size
	if config.Advanced.BufferSize < 100 {
		return fmt.Errorf("buffer size must be at least 100, got: %d", config.Advanced.BufferSize)
	}
	
	// Validate max concurrent processing
	if config.Processing.MaxConcurrent < 1 || config.Processing.MaxConcurrent > 10000 {
		return fmt.Errorf("max_concurrent must be between 1 and 10000, got: %d", config.Processing.MaxConcurrent)
	}
	
	return nil
}

// LoadFromFile charge la configuration depuis un fichier YAML
func LoadFromFile(filename string) (*Config, error) {
	// Validate file path to prevent path traversal
	if err := validateFilePath(filename); err != nil {
		return nil, fmt.Errorf("invalid configuration file path: %v", err)
	}
	
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	// Validate YAML content before unmarshaling
	if err := validateYAMLContent(data); err != nil {
		return nil, fmt.Errorf("invalid configuration file content: %v", err)
	}

	config := &Config{}

	err = yaml.Unmarshal(data, config)
	if err != nil {
		return nil, err
	}
	
	// Validate the loaded configuration values
	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %v", err)
	}

	return config, nil
}

// NewDefaultConfig retourne une configuration par défaut
func NewDefaultConfig() *Config {
	return &Config{
		Capture: CaptureConfig{
			Interface: "any",
			Port:      443,
			BPFFilter: "",
			Timeout:   0,
		},
		Output: OutputConfig{
			LogFile:  "",
			LogLevel: "info",
			Format:   "ncsa",
		},
		Processing: ProcessingConfig{
			JA4Enabled:    true,
			LogErrors:     true,
			MaxConcurrent: 100,
		},
		Advanced: AdvancedConfig{
			BufferSize:   1600,
			BlockingMode: true,
		},
	}
}