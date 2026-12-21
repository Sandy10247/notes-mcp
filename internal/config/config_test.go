package config

import (
	"testing"

	"github.com/sandilya/notes-mcp/internal/constants"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv(constants.EnvDatabaseURL, "")
	t.Setenv(constants.EnvHTTPHost, "")
	t.Setenv(constants.EnvHTTPPort, "")
	t.Setenv(constants.EnvPIDFile, "")
	t.Setenv(constants.EnvLogFile, "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DatabaseURL != constants.DefaultDatabaseURL {
		t.Fatalf("dsn = %q", cfg.DatabaseURL)
	}
	if cfg.HTTPAddr() != constants.DefaultHTTPHost+":"+constants.DefaultHTTPPort {
		t.Fatalf("addr = %q", cfg.HTTPAddr())
	}
	if cfg.HTTPEndpoint() != "http://"+constants.DefaultHTTPHost+":"+constants.DefaultHTTPPort+constants.DefaultHTTPPath {
		t.Fatalf("endpoint = %q", cfg.HTTPEndpoint())
	}
}
