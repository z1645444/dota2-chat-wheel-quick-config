// Package process detects whether the Dota 2 game is running.
package process

// IsDota2Running reports whether a Dota 2 process is currently running.
// Detection failures are treated as "not running".
func IsDota2Running() bool {
	return isDota2Running()
}
