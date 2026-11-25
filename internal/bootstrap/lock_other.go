//go:build !linux && !darwin

package bootstrap

// lockDataDir does nothing where flock is not wired up: ometsuke ships for
// Linux and macOS only, and there it refuses a second instance.
func lockDataDir(string) (func() error, error) { return func() error { return nil }, nil }
