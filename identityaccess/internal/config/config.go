package config

import "storee.com/e-commerce/internal/utils"

type DeploymentEnv string

type (
	AppConfig struct {
		DeploymentConfig *DeploymentConfig `yaml:"deployment_config"`
		DatabaseConfig   *DatabaseConfig   `yaml:"database_config"`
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
)

func InitConfig(configPath string) (*AppConfig, error) {
	cfg := &AppConfig{}
	_, err := utils.LoadYaml(configPath, cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}
