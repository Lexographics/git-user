package gitcfg

import (
	"os"
	"os/exec"
	"strings"
)

const (
	ScopeLocal  = "--local"
	ScopeGlobal = "--global"
)

// DetectScope returns --local if .git exists in cwd, --global otherwise.
func DetectScope() string {
	if _, err := os.Stat(".git"); err == nil {
		return ScopeLocal
	}
	return ScopeGlobal
}

func Get(scope, key string) (string, error) {
	out, err := exec.Command("git", "config", scope, key).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func Set(scope, key, value string) error {
	return exec.Command("git", "config", scope, key, value).Run()
}

// Unset removes a key. Exit code 5 means key not set, treated as success.
func Unset(scope, key string) error {
	cmd := exec.Command("git", "config", scope, "--unset", key)
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 5 {
			return nil
		}
		return err
	}
	return nil
}
