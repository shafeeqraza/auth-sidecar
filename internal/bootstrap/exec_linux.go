package bootstrap

import (
	"os"
	"syscall"
)

func launch(binary string, args []string) error {
	return syscall.Exec(binary, append([]string{binary}, args...), os.Environ())
}
