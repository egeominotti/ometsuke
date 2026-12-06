package hostinfo

import (
	"bufio"
	"encoding/hex"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
)

const (
	maxListenSockets      = 2048
	maxEstablishedSockets = 2048
	socketCacheTTL        = 1 * time.Second
)

var (
	socketCacheMu   sync.Mutex
	socketCacheAt   time.Time
	socketCacheData []firewallmap.SocketInfo
	socketCacheLive bool
)

// ReadLiveSockets reads listening and established sockets from Linux /proc/net/{tcp,tcp6,udp,udp6},
// using a short 1-second TTL cache to coalesce rapid UI polls.
func ReadLiveSockets() ([]firewallmap.SocketInfo, bool) {
	socketCacheMu.Lock()
	defer socketCacheMu.Unlock()
	if !socketCacheAt.IsZero() && time.Since(socketCacheAt) < socketCacheTTL {
		return slicesCloneSockets(socketCacheData), socketCacheLive
	}
	socks, live := ReadLiveSocketsFrom("/proc")
	socketCacheData = socks
	socketCacheLive = live
	socketCacheAt = time.Now()
	return slicesCloneSockets(socks), live
}

func slicesCloneSockets(in []firewallmap.SocketInfo) []firewallmap.SocketInfo {
	if len(in) == 0 {
		return nil
	}
	out := make([]firewallmap.SocketInfo, len(in))
	copy(out, in)
	return out
}

// ReadLiveSocketsFrom reads sockets relative to procRoot (injectable for deterministic unit tests).
func ReadLiveSocketsFrom(procRoot string) ([]firewallmap.SocketInfo, bool) {
	var out []firewallmap.SocketInfo
	foundAny := false
	listens, estabs := 0, 0
	for _, src := range []struct {
		rel, proto string
		v6         bool
	}{
		{"net/tcp", "tcp", false},
		{"net/tcp6", "tcp6", true},
		{"net/udp", "udp", false},
		{"net/udp6", "udp6", true},
	} {
		f, err := os.Open(filepath.Join(procRoot, src.rel))
		if err != nil {
			continue
		}
		foundAny = true
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 16*1024), 256*1024)
		first := true
		for sc.Scan() {
			if first {
				first = false
				continue
			}
			if listens >= maxListenSockets && estabs >= maxEstablishedSockets {
				break
			}
			fields := strings.Fields(sc.Text())
			if len(fields) < 4 {
				continue
			}
			state := procNetState(fields[3], src.proto)
			if state == "LISTEN" {
				if listens >= maxListenSockets {
					continue
				}
			} else if state == "ESTABLISHED" {
				if estabs >= maxEstablishedSockets {
					continue
				}
			} else {
				continue
			}
			lAddr, lPort, ok1 := parseProcNetAddr(fields[1], src.v6)
			rAddr, rPort, ok2 := parseProcNetAddr(fields[2], src.v6)
			if !ok1 || !ok2 {
				continue
			}
			if state == "LISTEN" {
				listens++
			} else {
				estabs++
			}
			scope := "loopback"
			if lAddr == "0.0.0.0" || lAddr == "::" || (!strings.HasPrefix(lAddr, "127.") && lAddr != "::1") {
				scope = "exposed"
			}
			out = append(out, firewallmap.SocketInfo{
				Protocol:   src.proto,
				LocalAddr:  lAddr,
				LocalPort:  lPort,
				RemoteAddr: rAddr,
				RemotePort: rPort,
				State:      state,
				Scope:      scope,
			})
		}
		_ = f.Close()
		if listens >= maxListenSockets && estabs >= maxEstablishedSockets {
			break
		}
	}
	return out, foundAny
}

func parseProcNetAddr(token string, v6 bool) (string, int, bool) {
	hexIP, hexPort, ok := strings.Cut(token, ":")
	if !ok {
		return "", 0, false
	}
	p, err := strconv.ParseUint(hexPort, 16, 16)
	if err != nil {
		return "", 0, false
	}
	b, err := hex.DecodeString(hexIP)
	if err != nil {
		return "", 0, false
	}
	if !v6 && len(b) == 4 {
		addr := netip.AddrFrom4([4]byte{b[3], b[2], b[1], b[0]})
		return addr.String(), int(p), true
	}
	if v6 && len(b) == 16 {
		var raw [16]byte
		for word := range 4 {
			off := word * 4
			raw[off+0] = b[off+3]
			raw[off+1] = b[off+2]
			raw[off+2] = b[off+1]
			raw[off+3] = b[off+0]
		}
		addr := netip.AddrFrom16(raw).Unmap()
		return addr.String(), int(p), true
	}
	return "", 0, false
}

func procNetState(code, proto string) string {
	if strings.HasPrefix(proto, "udp") {
		if code == "07" {
			return "LISTEN"
		}
		if code == "01" {
			return "ESTABLISHED"
		}
		return "OTHER"
	}
	switch code {
	case "0A":
		return "LISTEN"
	case "01":
		return "ESTABLISHED"
	default:
		return "OTHER"
	}
}
