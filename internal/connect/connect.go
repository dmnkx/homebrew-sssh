package connect

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func SSHPath() (string, error) {
	p, err := exec.LookPath("ssh")
	if err != nil {
		return "", fmt.Errorf("ssh not found in PATH")
	}
	return p, nil
}

func PrintCmd(alias string) (string, error) {
	p, err := SSHPath()
	if err != nil {
		return "", err
	}
	return p + " " + alias, nil
}

func Exec(alias string) error {
	p, err := SSHPath()
	if err != nil {
		return err
	}
	argv := []string{"ssh", alias}
	env := os.Environ()
	return syscall.Exec(p, argv, env)
}
