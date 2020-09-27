package internal

import (
	"time"

	"github.com/wailsapp/wails/lib/logger"
	"gopkg.in/yaml.v3"
)

type (
	Config struct {
		SPMK     SPMKConfig `yaml:"spmk"`
		Database Database   `yaml:"database"`
	}

	SPMKConfig struct {
		Baud    int           `yaml:"baud"`
		Port    string        `yaml:"port"`
		Timeout time.Duration `yaml:"timeout"`
	}

	Database struct {
		Driver  string        `yaml:"driver"`
		DSN     string        `yaml:"dsn"`
		Timeout time.Duration `yaml:"timeout"`
	}
)

func NewConfig(cfg []byte, log *logger.CustomLogger) *Config {
	var config Config
	if err := yaml.Unmarshal(cfg, &config); err != nil {
		log.Fatalf("can't unmarshal config: %v", err)
	}

	log.Debugf("config was loaded: %+v", config)

	return &config
}
