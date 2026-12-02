//go:build darwin

package process

import (
	"context"
	"os/exec"
	"time"
)

func isDota2Running() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// pgrep exits 0 only when at least one process matches.
	return exec.CommandContext(ctx, "pgrep", "-x", "dota2").Run() == nil
}
