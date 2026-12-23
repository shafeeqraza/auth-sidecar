//go:build !linux

package bootstrap

import "errors"

func launch(string, []string) error { return errors.New("use the Linux container image") }
