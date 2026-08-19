package config

import "testing"

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("HTTP_ADDRESS", "")
	t.Setenv("HTTP_MAX_BODY_BYTES", "")

	config, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if config.HTTPAddress != ":8080" {
		t.Errorf(
			"HTTPAddress = %q; want %q",
			config.HTTPAddress,
			":8080",
		)
	}

	if config.HTTPMaxBodyBytes != 1<<20 {
		t.Errorf(
			"HTTPMaxBodyBytes = %d; want %d",
			config.HTTPMaxBodyBytes,
			1<<20,
		)
	}
}

func TestLoadRejectsInvalidMaxBodyBytes(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("HTTP_MAX_BODY_BYTES", "not-a-number")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil; want an error")
	}
}
