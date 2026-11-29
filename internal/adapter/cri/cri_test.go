package cri

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestDetectAndPauseValidation(t *testing.T) {
	if Detect("off") != nil {
		t.Fatal("expected nil when configured off")
	}
	dir, err := os.MkdirTemp("/tmp", "om-cri-*")
	if err != nil {
		t.Fatalf("mkdirtemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "containerd.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	defer ln.Close()

	rt := Detect("unix://" + sock)
	if rt == nil || rt.Kind != "containerd" || rt.Socket != sock {
		t.Fatalf("unexpected detected runtime: %+v", rt)
	}
	if err := rt.PauseContainer(context.Background(), "../bad/id"); err == nil {
		t.Fatal("expected invalid container id error")
	}
}
