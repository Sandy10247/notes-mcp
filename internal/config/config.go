package config

import (
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/sandilya/notes-mcp/internal/constants"
	"github.com/sandilya/notes-mcp/internal/errs"
)

type Config struct {
	DatabaseURL string
	HTTPHost    string
	HTTPPort    string
	HTTPPath    string
	PIDFile     string
	LogFile     string
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseURL: envOrDefault(constants.EnvDatabaseURL, constants.DefaultDatabaseURL),
		HTTPHost:    envOrDefault(constants.EnvHTTPHost, constants.DefaultHTTPHost),
		HTTPPort:    envOrDefault(constants.EnvHTTPPort, constants.DefaultHTTPPort),
		HTTPPath:    constants.DefaultHTTPPath,
		PIDFile:     envOrDefault(constants.EnvPIDFile, constants.DefaultPIDFile),
		LogFile:     envOrDefault(constants.EnvLogFile, constants.DefaultLogFile),
	}

	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return Config{}, errs.ConfigMessage(constants.EnvDatabaseURL)
	}
	if strings.TrimSpace(cfg.HTTPHost) == "" {
		return Config{}, errs.ConfigMessage(constants.EnvHTTPHost)
	}
	if strings.TrimSpace(cfg.HTTPPort) == "" {
		return Config{}, errs.ConfigMessage(constants.EnvHTTPPort)
	}
	if _, err := url.Parse(cfg.DatabaseURL); err != nil {
		return Config{}, errs.Config(err)
	}

	return cfg, nil
}

func (c Config) HTTPAddr() string {
	return net.JoinHostPort(c.HTTPHost, c.HTTPPort)
}

func (c Config) HTTPEndpoint() string {
	return "http://" + c.HTTPAddr() + c.HTTPPath
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
