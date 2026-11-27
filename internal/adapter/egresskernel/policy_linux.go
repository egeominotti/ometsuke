package egresskernel

import (
	"bytes"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"github.com/cilium/ebpf"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"golang.org/x/sys/unix"
)

const (
	observe uint32 = iota
	trial
	enforce
)

// A single array-of-maps entry points both connect hooks at one frozen table.
// Each lane has a header (port zero) and immutable destination/expiry pairs.
// Lane one is the complete rollback policy, selected in the hook on timeout.
type key struct {
	Lane uint32
	Port uint32
	Addr [16]byte
}

type value struct {
	Deadline uint64
	Mode     uint32
	Reserved uint32
	Revision [64]byte
}

type image map[key]value

func label(s string) (r [64]byte) { copy(r[:], s); return }
func revision(r [64]byte) string  { return string(bytes.TrimRight(r[:], "\x00")) }

type clockPair struct {
	boot uint64
	utc  time.Time
}

func clockNow() (clockPair, error) {
	var ts unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_BOOTTIME, &ts); err != nil {
		return clockPair{}, err
	}
	return clockPair{uint64(ts.Nano()), time.Now().UTC()}, nil
}

func (c clockPair) utcAt(boot uint64) time.Time {
	return c.utc.Add(time.Duration(int64(boot) - int64(c.boot)))
}

func (p image) effective(now uint64) (uint32, value, error) {
	v, ok := p[key{}]
	lane := uint32(0)
	if ok && v.Mode == trial && now >= v.Deadline {
		lane = 1
		v, ok = p[key{Lane: lane}]
	}
	if !ok || v.Mode > enforce || (lane == 1 && v.Mode == trial) {
		return 0, value{}, errors.New("invalid pinned policy header")
	}
	return lane, v, nil
}

func (p image) status(now clockPair) (egress.Status, error) {
	_, v, err := p.effective(now.boot)
	if err != nil {
		return egress.Status{}, err
	}
	s := egress.Status{Mode: [...]string{"observe", "trial", "enforced"}[v.Mode], Revision: revision(v.Revision)}
	if v.Mode == trial {
		deadline := now.utcAt(v.Deadline)
		s.Deadline = &deadline
	}
	return s, nil
}

func (p image) copyLane(from, to uint32, into image) {
	for k, v := range p {
		if k.Lane == from {
			k.Lane = to
			into[k] = v
		}
	}
}

func candidate(cmd egress.Command, now clockPair) (image, error) {
	var rules []egress.Rule
	var err error
	if len(cmd.Rules) != 0 {
		rules, err = egress.Normalize(cmd.Rules)
		if err != nil {
			return nil, err
		}
	}
	if cmd.Revision != egress.Revision(rules) {
		return nil, errors.New("rules disagree with reviewed revision")
	}
	p := image{key{}: {Revision: label(cmd.Revision)}}
	for _, r := range rules {
		addr := netip.MustParseAddr(r.Address)
		k := key{Port: uint32(r.Port), Addr: addr.As16()}
		var v value
		if r.ExpiresAt != nil {
			d := r.ExpiresAt.Sub(now.utc)
			if d <= 0 {
				v.Deadline = 1
			} else {
				v.Deadline = now.boot + uint64(d)
			}
		}
		p[k] = v
	}
	return p, nil
}

func (p image) change(cmd egress.Command, now clockPair) (image, error) {
	lane, live, err := p.effective(now.boot)
	if err != nil {
		return nil, err
	}
	out := image{}
	switch cmd.Action {
	case "observe":
		if live.Mode != observe {
			return nil, errors.New("restore observation before replacing a monitored policy")
		}
		return candidate(cmd, now)
	case "trial":
		if live.Mode == trial || cmd.Revision == "" {
			return nil, errors.New("a new trial requires a reviewed policy")
		}
		if live.Mode == observe && revision(live.Revision) != cmd.Revision {
			return nil, errors.New("observe the candidate before trial")
		}
		if live.Mode == enforce && revision(live.Revision) == cmd.Revision {
			return nil, errors.New("revision is already confirmed")
		}
		out, err = candidate(cmd, now)
		if err != nil {
			return nil, err
		}
		p.copyLane(lane, 1, out)
		h := out[key{}]
		h.Mode = trial
		h.Deadline = now.boot + uint64(60*time.Second)
		out[key{}] = h
	case "confirm":
		if live.Mode != trial || cmd.Revision != revision(live.Revision) {
			return nil, errors.New("trial expired or revision changed")
		}
		p.copyLane(lane, 0, out)
		live.Mode = enforce
		live.Deadline = 0
		out[key{}] = live
	case "restore":
		p.copyLane(lane, 0, out)
		live.Mode = observe
		live.Deadline = 0
		out[key{}] = live
	default:
		return nil, fmt.Errorf("unknown egress action %q", cmd.Action)
	}
	return out, nil
}

func tableSpec() *ebpf.MapSpec {
	return &ebpf.MapSpec{Name: "ome_rules", Type: ebpf.Hash, KeySize: 24, ValueSize: 80, MaxEntries: 2 * (egress.MaxRules + 1), Flags: unix.BPF_F_RDONLY_PROG}
}

func (p image) publish(selector *ebpf.Map) error {
	table, err := ebpf.NewMap(tableSpec())
	if err != nil {
		return err
	}
	defer table.Close()
	for k, v := range p {
		if err := table.Put(k, v); err != nil {
			return err
		}
	}
	if err := table.Freeze(); err != nil {
		return err
	}
	return selector.Put(uint32(0), table)
}

func readImage(selector *ebpf.Map) (image, error) {
	var table *ebpf.Map
	if err := selector.Lookup(uint32(0), &table); err != nil {
		return nil, err
	}
	defer table.Close()
	p := image{}
	var k key
	var v value
	it := table.Iterate()
	for it.Next(&k, &v) {
		p[k] = v
	}
	return p, it.Err()
}
