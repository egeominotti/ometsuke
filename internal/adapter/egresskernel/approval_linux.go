package egresskernel

import (
	"errors"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/asm"
)

func approvalSpec() *ebpf.MapSpec {
	return &ebpf.MapSpec{Name: "ome_confirmed", Type: ebpf.Array, KeySize: 4, ValueSize: 8, MaxEntries: 1}
}

// Confirmation stores the unique trial deadline while that deadline is still
// in the future. Checking the clock in the same BPF invocation as the store
// prevents a descheduled userspace caller from reviving an expired trial.
// This short socket filter is executed once by BPF_PROG_TEST_RUN, unattached.
func acknowledge(m *ebpf.Map, deadline uint64) error {
	i := asm.Instructions{
		asm.StoreImm(asm.RFP, -4, 0, asm.Word),
		asm.LoadMapPtr(asm.R1, m.FD()),
	}
	i = append(i, stackPtr(asm.R2, -4)...)
	i = append(i, asm.FnMapLookupElem.Call(), asm.JEq.Imm(asm.R0, 0, "expired"),
		asm.Mov.Reg(asm.R6, asm.R0), asm.LoadImm(asm.R7, int64(deadline), asm.DWord),
		asm.FnKtimeGetBootNs.Call(), asm.JGE.Reg(asm.R0, asm.R7, "expired"),
		asm.StoreMem(asm.R6, 0, asm.R7, asm.DWord),
		asm.Mov.Imm(asm.R0, 1), asm.Return(),
		asm.Mov.Imm(asm.R0, 0).WithSymbol("expired"), asm.Return())
	p, err := ebpf.NewProgram(&ebpf.ProgramSpec{Name: "ome_confirm", Type: ebpf.SocketFilter, License: "GPL", Instructions: i})
	if err != nil {
		return err
	}
	defer p.Close()
	result, _, err := p.Test(make([]byte, 64))
	if err != nil {
		return err
	}
	if result != 1 {
		return errors.New("trial expired before confirmation reached the kernel")
	}
	return nil
}

func currentImage(b *binding, m *ebpf.Map) (image, error) {
	p, err := readImage(m)
	if err != nil {
		return nil, err
	}
	h := p[key{}]
	if h.Mode != trial {
		return p, nil
	}
	a, err := checkedMap(b, 3)
	if err != nil {
		return nil, err
	}
	defer a.Close()
	var ack uint64
	if err := a.Lookup(uint32(0), &ack); err != nil {
		return nil, err
	}
	if ack != 0 && ack == h.Deadline {
		h.Mode = enforce
		h.Deadline = 0
		p[key{}] = h
	}
	return p, nil
}
