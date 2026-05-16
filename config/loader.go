package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// APIConfig holds API server configuration
type APIConfig struct {
	Server struct {
		Host         string `yaml:"host"`
		Port         int    `yaml:"port"`
		ReadTimeout  int    `yaml:"read_timeout"`
		WriteTimeout int    `yaml:"write_timeout"`
	} `yaml:"server"`
	Logging struct {
		Level  string `yaml:"level"`
		Format string `yaml:"format"`
	} `yaml:"logging"`
	CORS struct {
		AllowOrigins []string `yaml:"allow_origins"`
		AllowMethods []string `yaml:"allow_methods"`
		AllowHeaders []string `yaml:"allow_headers"`
		MaxAge       int      `yaml:"max_age"`
	} `yaml:"cors"`
	Middleware struct {
		EnableLogging  bool `yaml:"enable_logging"`
		EnableRecovery bool `yaml:"enable_recovery"`
		EnableCORS     bool `yaml:"enable_cors"`
	} `yaml:"middleware"`
}

// ThresholdsConfig holds alert threshold configuration
type ThresholdsConfig struct {
	Default     ThresholdLevel `yaml:"default"`
	Departments map[string]ThresholdLevel `yaml:"departments"`
}

// ThresholdLevel defines Z-Score thresholds for alert levels
type ThresholdLevel struct {
	Attention float64 `yaml:"attention"`
	Warning   float64 `yaml:"warning"`
	Severe    float64 `yaml:"severe"`
}

// RulesConfig holds rule knowledge base configuration
type RulesConfig struct {
	Rules []RuleConfig `yaml:"rules"`
}

// RuleConfig defines a single rule
type RuleConfig struct {
	CauseType           string   `yaml:"cause_type"`
	Keywords            []string `yaml:"keywords"`
	BaseWeight          float64  `yaml:"base_weight"`
	Conditions           []Condition `yaml:"conditions"`
	DepartmentRestrictions []string `yaml:"department_restrictions"`
}

// Condition defines a rule condition
type Condition struct {
	Type     string   `yaml:"type"`
	Patterns []string `yaml:"patterns"`
	Pattern  string   `yaml:"pattern"`
}

// ATCMappingConfig holds ATC code to DDD mapping configuration
type ATCMappingConfig struct {
	Mappings []ATCMappingEntry `yaml:"mappings"`
}

// ATCMappingEntry defines a single ATC mapping
type ATCMappingEntry struct {
	ATCCode  string  `yaml:"atc_code"`
	DrugCode string  `yaml:"drug_code"`
	DrugName string  `yaml:"drug_name"`
	DDDValue float64 `yaml:"ddd_value"`
	DDDUnit  string  `yaml:"ddd_unit"`
	Description string `yaml:"description"`
}

// AppConfig holds application global configuration
type AppConfig struct {
	App struct {
		Name        string `yaml:"name"`
		Version     string `yaml:"version"`
		Environment string `yaml:"environment"`
	} `yaml:"app"`
	Database struct {
		Type string `yaml:"type"`
		Path string `yaml:"path"`
	} `yaml:"database"`
	Server struct {
		Host           string `yaml:"host"`
		Port           int    `yaml:"port"`
		ContextTimeout int    `yaml:"context_timeout"`
	} `yaml:"server"`
	Logging struct {
		Level    string `yaml:"level"`
		Format   string `yaml:"format"`
		Output   string `yaml:"output"`
		FilePath string `yaml:"file_path"`
	} `yaml:"logging"`
	DDD struct {
		DefaultThreshold     float64 `yaml:"default_threshold"`
		UpdateInterval      int     `yaml:"update_interval"`
		AggregationGranularity string `yaml:"aggregation_granularity"`
	} `yaml:"ddd"`
	Alert struct {
		EnableNotifications   bool     `yaml:"enable_notifications"`
		NotificationChannels  []string `yaml:"notification_channels"`
		MaxAlertsPerDept      int      `yaml:"max_alerts_per_dept"`
	} `yaml:"alert"`
	Simulation struct {
		MaxDrugsPerSimulation      int `yaml:"max_drugs_per_simulation"`
		MaxConcurrentSimulations   int `yaml:"max_concurrent_simulations"`
		DefaultReductionStep       int `yaml:"default_reduction_step"`
	} `yaml:"simulation"`
	Report struct {
		TemplatePath         string   `yaml:"template_path"`
		OutputFormats        []string `yaml:"output_formats"`
		IncludeRecommendations bool   `yaml:"include_recommendations"`
	} `yaml:"report"`
}

// LoadAPIConfig loads API configuration from YAML file
func LoadAPIConfig(path string) (*APIConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read API config file: %w", err)
	}

	var config APIConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse API config: %w", err)
	}

	return &config, nil
}

// LoadThresholdsConfig loads thresholds configuration from YAML file
func LoadThresholdsConfig(path string) (*ThresholdsConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read thresholds config file: %w", err)
	}

	var config ThresholdsConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse thresholds config: %w", err)
	}

	return &config, nil
}

// LoadRulesConfig loads rules configuration from YAML file
func LoadRulesConfig(path string) (*RulesConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read rules config file: %w", err)
	}

	var config RulesConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse rules config: %w", err)
	}

	return &config, nil
}

// LoadATCMappingConfig loads ATC mapping configuration from YAML file
func LoadATCMappingConfig(path string) (*ATCMappingConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read ATC mapping config file: %w", err)
	}

	var config ATCMappingConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse ATC mapping config: %w", err)
	}

	return &config, nil
}

// LoadAppConfig loads application configuration from YAML file
func LoadAppConfig(path string) (*AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read app config file: %w", err)
	}

	var config AppConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse app config: %w", err)
	}

	return &config, nil
}

// GetEnvOrDefault returns environment variable value or default
func GetEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// OverrideWithEnvVars applies environment variable overrides to config
func OverrideWithEnvVars(config *AppConfig) {
	if port := os.Getenv("PORT"); port != "" {
		config.Server.Port = 8080 // Parse port if needed
	}
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		config.Logging.Level = logLevel
	}
	if dbPath := os.Getenv("DATABASE_PATH"); dbPath != "" {
		config.Database.Path = dbPath
	}
}