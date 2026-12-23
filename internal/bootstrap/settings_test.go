package bootstrap

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSettings(t *testing.T) {
	modulus := make([]byte, 384)
	modulus[0] = 128
	validKey := map[string]string{"kid": "dev", "kty": "RSA", "use": "sig", "alg": "RS256", "n": base64.RawURLEncoding.EncodeToString(modulus), "e": "AQAB"}
	cases := []struct {
		name, setting, value string
		valid                bool
	}{
		{"development", "APP_ENV", "development", true}, {"production", "APP_ENV", "production", true}, {"invalid_environment", "APP_ENV", "test", false}, {"plaintext_upstream", "UPSTREAM_URL", "http://api:8101", false}, {"invalid_port", "UPSTREAM_URL", "https://api:0", false}, {"missing_issuer", "JWT_ISSUER", "", false}, {"invalid_audience", "JWT_AUDIENCE", "a b", false}, {"unknown_key", "JWT_KEY_ID", "other", false}, {"oversized_header", "JWT_MAX_HEADER_BYTES", "16385", false}, {"invalid_age", "JWT_MAX_LIFETIME", "0s", false}, {"excessive_skew", "JWT_CLOCK_SKEW", "15m", false}, {"missing_file", "fixture", "missing", false}, {"malformed_routes", "fixture", "bad_routes", false}, {"invalid_jwks", "fixture", "bad_key", false}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := map[string]string{"APP_ENV": "development", "UPSTREAM_URL": "https://api:8101", "JWT_ISSUER": "issuer", "JWT_AUDIENCE": "api", "JWT_KEY_ID": "dev", "JWT_MAX_HEADER_BYTES": "4096", "JWT_MAX_LIFETIME": "15m", "JWT_CLOCK_SKEW": "30s"}
			env[tc.setting] = tc.value
			read := func(path string) ([]byte, error) {
				if env["fixture"] == "missing" {
					return nil, os.ErrNotExist
				}
				if filepath.Base(path) == "routes.json" {
					if env["fixture"] == "bad_routes" {
						return []byte("{"), nil
					}
					return []byte(`[{"method":"GET","path":"/health/live","public":true}]`), nil
				}
				if env["fixture"] == "bad_key" {
					return []byte("{}"), nil
				}
				return json.Marshal(map[string]any{"keys": []any{validKey}})
			}
			_, err := loadSettings(func(key string) string { return env[key] }, read)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%t, error=%v", tc.valid, err)
			}
		})
	}
}
func TestRenderBootstrap(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name, template string
		valid          bool
	}{{"valid", "host={{.Host}}", true}, {"invalid_syntax", "{{", false}, {"invalid_field", "{{.Missing}}", false}} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, "input")
			if err := os.WriteFile(path, []byte(tc.template), 0600); err != nil {
				t.Fatal(err)
			}
			output, err := renderBootstrap(options{Host: "api"}, path, dir)
			if (err == nil) != tc.valid {
				t.Fatal(err)
			}
			if tc.valid {
				data, err := os.ReadFile(output)
				if err != nil || string(data) != "host=api" {
					t.Fatalf("rendered %q: %v", data, err)
				}
			}
		})
	}
}
