package config

import (
	"slices"
	"testing"
)

func TestParseOrigins(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    []string
		wantErr bool
	}{
		{name: "empty", value: ""},
		{name: "list", value: " http://localhost:3000/ , https://app.example.com ", want: []string{"http://localhost:3000", "https://app.example.com"}},
		{name: "wildcard", value: "*", wantErr: true},
		{name: "wildcard host", value: "https://*.example.com", wantErr: true},
		{name: "no scheme", value: "localhost:3000", wantErr: true},
		{name: "has a path", value: "http://example.com/app", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseOrigins(tt.value)

			if (err != nil) != tt.wantErr || !slices.Equal(got, tt.want) {
				t.Errorf("parseOrigins(%q) = %v, %v", tt.value, got, err)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	valid := map[string]string{
		"APP_PORT": "", "DB_HOST": "localhost", "DB_PORT": "5432", "DB_USER": "u",
		"DB_PASSWORD": "p", "DB_NAME": "n", "DB_SSLMODE": "disable",
		"JWT_SECRET": "s", "CORS_ALLOWED_ORIGINS": "",
	}

	tests := []struct {
		name    string
		key     string // variable to override
		value   string
		wantErr bool
	}{
		{name: "valid"},
		{name: "bad port", key: "DB_PORT", value: "abc", wantErr: true},
		{name: "missing database setting", key: "DB_HOST", wantErr: true},
		{name: "missing secret", key: "JWT_SECRET", wantErr: true},
		{name: "bad origin", key: "CORS_ALLOWED_ORIGINS", value: "*", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for key, value := range valid {
				t.Setenv(key, value)
			}
			if tt.key != "" {
				t.Setenv(tt.key, tt.value)
			}

			cfg, err := Load()

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && cfg.AppPort != "8080" {
				t.Errorf("port = %q, want the default 8080", cfg.AppPort)
			}
		})
	}
}
