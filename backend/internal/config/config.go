package config

import (
	"time"

	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

type (
	Config struct {
		SPMK     SPMKConfig     `yaml:"spmk"`
		Database DatabaseConfig `yaml:"database"`
		API      APIConfig      `yaml:"api"`
		Web      WebConfig      `yaml:"web"`
	}

	APIConfig struct {
		Address string `yaml:"address"`
		Mode    string `yaml:"mode"`
	}

	WebConfig struct {
		Address string `yaml:"address"`
	}

	SPMKConfig struct {
		Baud    int           `yaml:"baud"`
		Port    string        `yaml:"address"`
		Timeout time.Duration `yaml:"timeout"`
	}

	DatabaseConfig struct {
		Driver  string        `yaml:"driver"`
		DSN     string        `yaml:"dsn"`
		Timeout time.Duration `yaml:"timeout"`
	}
)

func NewConfig(cfg []byte, logger *logrus.Logger) *Config {
	l := logger.WithFields(logrus.Fields{"component": "config"})

	var config Config
	if err := yaml.Unmarshal(cfg, &config); err != nil {
		l.Fatalf("can't unmarshal config: %v", err)
	}

	l.Infof("config was loaded: %+v", config)

	return &config
}
