package hostinfo_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
)

func TestReadLiveSocketsFromParsesListenAndEstablished(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "net"), 0o755); err != nil {
		t.Fatal(err)
	}
	// 0100007F:1B9E = 127.0.0.1:7070 LISTEN (0A)
	// 00000000:0016 = 0.0.0.0:22 LISTEN (0A)
	// 8C001E0A:C350 -> 01010101:01BB = 10.30.0.140:50000 -> 1.1.1.1:443 ESTABLISHED (01)
	tcp := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:1B9E 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 100
   1: 00000000:0016 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 101
   2: 8C001E0A:C350 01010101:01BB 01 00000000:00000000 00:00000000 00000000     0        0 102
`
	if err := os.WriteFile(filepath.Join(root, "net/tcp"), []byte(tcp), 0o600); err != nil {
		t.Fatal(err)
	}
	socks, live := hostinfo.ReadLiveSocketsFrom(root)
	if !live || len(socks) != 3 {
		t.Fatalf("live=%v len=%d, want true/3", live, len(socks))
	}
	if socks[0].LocalAddr != "127.0.0.1" || socks[0].LocalPort != 7070 || socks[0].Scope != "loopback" {
		t.Fatalf("unexpected loopback listener: %+v", socks[0])
	}
	if socks[1].LocalAddr != "0.0.0.0" || socks[1].LocalPort != 22 || socks[1].Scope != "exposed" {
		t.Fatalf("unexpected exposed listener: %+v", socks[1])
	}
	if socks[2].State != "ESTABLISHED" || socks[2].RemoteAddr != "1.1.1.1" || socks[2].RemotePort != 443 {
		t.Fatalf("unexpected established flow: %+v", socks[2])
	}

	udp6 := `  sl  local_address                         remote_address                        st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 00000000000000000000000000000000:0035 00000000000000000000000000000000:0000 07 00000000:00000000 00:00000000 00000000     0        0 200
`
	if err := os.WriteFile(filepath.Join(root, "net/udp6"), []byte(udp6), 0o600); err != nil {
		t.Fatal(err)
	}
	socks, live = hostinfo.ReadLiveSocketsFrom(root)
	if !live || len(socks) != 4 || socks[3].Protocol != "udp6" || socks[3].LocalPort != 53 || socks[3].State != "LISTEN" {
		t.Fatalf("udp6 socket not parsed: %+v", socks)
	}
}
