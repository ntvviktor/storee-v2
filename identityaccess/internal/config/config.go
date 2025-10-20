package config

import (
	"time"

	"storee.com/e-commerce/internal/utils"
)

type DeploymentEnv string

type (
	AppConfig struct {
		DeploymentConfig    *DeploymentConfig    `yaml:"deployment_config"`
		DatabaseConfig      *DatabaseConfig      `yaml:"database_config"`
		ElasticsearchConfig *ElasticsearchConfig `yaml:"elasticsearch_config"`
		OutboxConfig        *OutboxConfig        `yaml:"outbox_config"`
	}

	DeploymentConfig struct {
		Host string        `yaml:"host"`
		Env  DeploymentEnv `yaml:"env"`
		// Allowed frontend's host+port
		AllowOrigins []string `yaml:"allow_origins"`
		// Allowed api's headers
		AllowHeaders      []string `yaml:"allow_headers"`
		WarmUpPresignUrls bool     `yaml:"warm_up_presign_urls"`
	}

	DatabaseConfig struct {
		Host         string `yaml:"host"`
		Port         string `yaml:"port"`
		User         string `yaml:"user"`
		Password     string `yaml:"password"`
		DatabaseName string `yaml:"database_name"`
	}

	ElasticsearchConfig struct {
		Addresses       []string `yaml:"addresses"`
		Username        string   `yaml:"username"`
		Password        string   `yaml:"password"`
		VendorIndex     string   `yaml:"vendor_index"`
		CertFingerprint string   `yaml:"cert_fingerprint"`
	}

	OutboxConfig struct {
		Enabled      bool          `yaml:"enabled"`
		PollInterval time.Duration `yaml:"poll_interval"`
		BatchSize    int           `yaml:"batch_size"`
	}
)

func InitConfig(configPath string) (*AppConfig, error) {
	cfg := &AppConfig{}
	_, err := utils.LoadYaml(configPath, cfg)
	if err != nil {
		return nil, err
	}

	// Set defaults for outbox config if not provided
	if cfg.OutboxConfig == nil {
		cfg.OutboxConfig = &OutboxConfig{
			Enabled:      true,
			PollInterval: 5 * time.Second,
			BatchSize:    OutboxPollBatchSize,
		}
	}

	return cfg, nil
}
