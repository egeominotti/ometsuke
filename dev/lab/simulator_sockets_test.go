package main

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestSimulatorPreservesLiveSocketsAcrossStartup(t *testing.T) {
	for _, name := range []string{"tetragon.sock", "docker.sock"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, name)
			ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			ln.SetUnlinkOnClose(false)
			if err := prepareSimulatorSockets(dir); err == nil {
				t.Error("startup accepted a socket served by another process")
			}
			conn, err := net.Dial("unix", path)
			if err != nil {
				t.Fatal("active socket became unreachable", err)
			}
			conn.Close()
			if err := ln.Close(); err != nil {
				t.Fatal(err)
			}
			if err := prepareSimulatorSockets(dir); err != nil {
				t.Fatal("stale socket prevented restart", err)
			}
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal("stale socket remains", err)
			}
		})
	}
}
