package bootstrap

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"text/template"
)

// Serve validates the bootstrap before replacing this process with Envoy.
func Serve() error {
	c, err := settings()
	if err != nil {
		return err
	}
	return startEnvoy(c, "/opt/pmf/config/envoy.yaml.tmpl", "/tmp", validateEnvoy, launch)
}

type processCommand func(string, []string) error

func startEnvoy(c options, templatePath, tempDir string, validate, start processCommand) error {
	path, err := renderBootstrap(c, templatePath, tempDir)
	if err != nil {
		return err
	}
	os.Setenv("PMF_AGE_SECONDS", strconv.FormatInt(c.Age, 10))
	os.Setenv("PMF_SKEW_SECONDS", strconv.FormatInt(c.Skew, 10))
	const envoy = "/usr/local/bin/envoy"
	args := []string{"-c", path, "--concurrency", "2", "--log-level", "warning"}
	if err := validate(envoy, args); err != nil {
		return err
	}
	return start(envoy, args)
}

func validateEnvoy(binary string, args []string) error {
	validate := exec.Command(binary, append(args, "--mode", "validate")...)
	validate.Stderr = os.Stderr
	return validate.Run()
}

func renderBootstrap(c options, templatePath, tempDir string) (string, error) {
	funcs := template.FuncMap{"json": func(v any) (string, error) { b, e := json.Marshal(v); return string(b), e }}
	t, err := template.New(filepath.Base(templatePath)).Funcs(funcs).ParseFiles(templatePath)
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(tempDir, "bootstrap-*.yaml")
	if err != nil {
		return "", err
	}
	if err = errors.Join(t.Execute(f, c), f.Close()); err != nil {
		return "", err
	}
	return f.Name(), nil
}
