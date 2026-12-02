//go:build linux

package process

import (
	"os"
	"path/filepath"
	"strings"
)

func isDota2Running() bool {
	entries, err := filepath.Glob("/proc/[0-9]*/comm")
	if err != nil {
		return false
	}
	for _, p := range entries {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(data))
		if name == "dota2" || name == "dota2.sh" {
			return true
		}
	}
	return false
}
