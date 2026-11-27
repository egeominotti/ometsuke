package egresskernel

import (
	"context"
	"encoding/binary"
	"errors"
	"net/netip"
	"os"

	"github.com/cilium/ebpf/ringbuf"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

type sample struct {
	At       uint64
	IP       [16]byte
	Port     uint32
	Verdict  uint32
	Revision [64]byte
}

var verdict = [...]string{"observed", "allowed", "outside", "denied"}

func (k *Kernel) Drain(ctx context.Context, t egress.Target) (attempts []egress.Attempt, lost uint64, err error) {
	err = k.withRecord(ctx, t.Key, func(b *binding) error {
		if b == nil {
			return nil
		}
		if !b.Ready || !sameBinding(b.Target, t) {
			return errors.New("workload generation or observation ownership changed")
		}
		events, err := checkedMap(b, 1)
		if err != nil {
			return err
		}
		defer events.Close()
		loss, err := checkedMap(b, 2)
		if err != nil {
			return err
		}
		defer loss.Close()
		r, err := ringbuf.NewReader(events)
		if err != nil {
			return err
		}
		defer r.Close()
		now, err := clockNow()
		if err != nil {
			return err
		}
		// Consume only the current batch. Bound contention with mutations under
		// sustained traffic and do not wait for a new connect to finish polling.
		r.SetDeadline(now.utc)
		var record ringbuf.Record
		for range 1024 {
			err := r.ReadInto(&record)
			if errors.Is(err, os.ErrDeadlineExceeded) {
				break
			}
			if err != nil {
				return err
			}
			var s sample
			if _, err := binary.Decode(record.RawSample, binary.NativeEndian, &s); err != nil {
				return err
			}
			if s.Port > 65535 || s.Verdict >= uint32(len(verdict)) {
				return errors.New("invalid egress sample")
			}
			attempts = append(attempts, egress.Attempt{Address: netip.AddrFrom16(s.IP).Unmap().String(), Port: uint16(s.Port), At: now.utcAt(s.At), Verdict: verdict[s.Verdict], Revision: revision(s.Revision), Count: 1})
		}
		var total, seen uint64
		if err := loss.Lookup(uint32(0), &total); err != nil {
			return err
		}
		if err := loss.Lookup(uint32(1), &seen); err != nil {
			return err
		}
		lost = total - seen
		if lost != 0 {
			return loss.Put(uint32(1), total)
		}
		return nil
	})
	return attempts, lost, err
}
