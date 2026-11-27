package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"time"
)

// Listen inside the dedicated private volume. A killed container may leave
// its socket name behind. Preserve any active listener or unrelated file.
func listenGatewaySocket(path string) (net.Listener, func(), error) {
	if err := removeStaleSocket(path); err != nil {
		return nil, nil, err
	}
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, nil, err
	}
	ln.SetUnlinkOnClose(false)
	info, err := os.Lstat(path)
	if err != nil {
		ln.Close()
		return nil, nil, err
	}
	clean := func() {
		ln.Close()
		_ = removeSameSocket(path, info)
	}
	if err := os.Chmod(path, 0600); err != nil {
		clean()
		return nil, nil, err
	}
	return ln, clean, nil
}

// ECONNREFUSED identifies a leftover Unix socket without a listener.
func removeStaleSocket(path string) error {
	previous, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if previous.Mode()&os.ModeSocket == 0 {
		return fmt.Errorf("refusing to replace a non-socket at %s", path)
	}
	conn, err := net.DialTimeout("unix", path, 250*time.Millisecond)
	if err == nil {
		_ = conn.Close()
		return fmt.Errorf("socket %s: %w", path, syscall.EADDRINUSE)
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return err
	}
	return removeSameSocket(path, previous)
}

func removeSameSocket(path string, old os.FileInfo) error {
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if current.Mode()&os.ModeSocket == 0 || !os.SameFile(old, current) {
		return errors.New("Unix socket was replaced")
	}
	return os.Remove(path)
}
