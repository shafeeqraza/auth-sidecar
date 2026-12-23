package bootstrap

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestStartup(t *testing.T) {
	for _, scenario := range []string{"render_failure", "validation_failure", "launch_failure", "success"} {
		t.Run(scenario, func(t *testing.T) {
			t.Setenv("PMF_AGE_SECONDS", "")
			t.Setenv("PMF_SKEW_SECONDS", "")
			dir := t.TempDir()
			path := filepath.Join(dir, "input")
			if scenario != "render_failure" {
				if err := os.WriteFile(path, []byte("{{json .Routes}}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			validated, started := false, false
			validate := func(_ string, _ []string) error {
				validated = true
				if scenario == "validation_failure" {
					return errors.New("invalid config")
				}
				return nil
			}
			launch := func(_ string, args []string) error {
				started = true
				if !validated || len(args) == 0 {
					t.Fatal("invalid process sequence")
				}
				if scenario == "launch_failure" {
					return errors.New("launch failed")
				}
				return nil
			}
			err := startEnvoy(options{Age: 900, Skew: 30}, path, dir, validate, launch)
			if (err == nil) != (scenario == "success") || validated != (scenario != "render_failure") || started != (scenario == "launch_failure" || scenario == "success") {
				t.Fatal("unexpected startup outcome", err)
			}
		})
	}
}
func TestInvalidEnvironmentStopsStartup(t *testing.T) {
	t.Setenv("APP_ENV", "invalid")
	if Serve() == nil {
		t.Fatal("accepted invalid environment")
	}
}
func TestMissingEnvoyBinary(t *testing.T) {
	if validateEnvoy(filepath.Join(t.TempDir(), "missing"), nil) == nil {
		t.Fatal("accepted missing binary")
	}
}
