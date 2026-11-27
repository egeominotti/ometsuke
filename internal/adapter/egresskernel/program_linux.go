package egresskernel

import (
	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/asm"
	"golang.org/x/sys/unix"
)

// Context offsets are the stable Linux UAPI struct bpf_sock_addr. The stack
// layouts match key, value and sample. As16 canonicalizes IPv4 and mapped
// IPv6 identically, also when the kernel chooses the AF_INET6 connect hook.
const (
	socketIPv4     = 4
	socketIPv6     = 8
	socketPort     = 24
	socketProtocol = 36
	stackKey       = -32
	stackEvent     = -128
	zeroIndex      = -4
)

func stackPtr(r asm.Register, off int32) asm.Instructions {
	return asm.Instructions{asm.Mov.Reg(r, asm.RFP), asm.Add.Imm(r, off)}
}

func tableLookup(table asm.Register) asm.Instructions {
	i := asm.Instructions{asm.Mov.Reg(asm.R1, table)}
	i = append(i, stackPtr(asm.R2, stackKey)...)
	return append(i, asm.FnMapLookupElem.Call())
}

func hookProgram(family int, maps [4]*ebpf.Map) (*ebpf.Program, error) {
	return ebpf.NewProgram(&ebpf.ProgramSpec{
		Name: "ome_connect", Type: ebpf.CGroupSockAddr, AttachType: hooks[family],
		Instructions: hookInstructions(family, maps), License: "GPL",
	})
}

func hookInstructions(family int, maps [4]*ebpf.Map) asm.Instructions {
	const ctx = asm.R6
	const table = asm.R7
	const now = asm.R8
	const header = asm.R9
	i := asm.Instructions{
		asm.Mov.Reg(ctx, asm.R1),
		asm.LoadMem(asm.R0, ctx, socketProtocol, asm.Word),
		asm.JNE.Imm(asm.R0, unix.IPPROTO_TCP, "allow"),
		asm.StoreImm(asm.RFP, zeroIndex, 0, asm.Word),
		asm.Mov.Imm(asm.R0, 0), asm.StoreMem(asm.RFP, stackKey, asm.R0, asm.DWord),
		asm.StoreMem(asm.RFP, stackKey+8, asm.R0, asm.DWord),
		asm.StoreMem(asm.RFP, stackKey+16, asm.R0, asm.DWord),
		asm.FnKtimeGetBootNs.Call(),
		asm.Mov.Reg(now, asm.R0),
		asm.LoadMapPtr(asm.R1, maps[0].FD()),
	}
	i = append(i, stackPtr(asm.R2, zeroIndex)...)
	i = append(i, asm.FnMapLookupElem.Call(), asm.JEq.Imm(asm.R0, 0, "allow"), asm.Mov.Reg(table, asm.R0))
	// Look up the header of the selected lane.
	i = append(i, tableLookup(table)...)
	i = append(i,
		asm.JEq.Imm(asm.R0, 0, "allow"), asm.Mov.Reg(header, asm.R0),
		asm.LoadMem(asm.R0, header, 8, asm.Word), asm.JNE.Imm(asm.R0, int32(trial), "destination"),
		asm.LoadMem(asm.R0, header, 0, asm.DWord), asm.JLT.Reg(now, asm.R0, "destination"),
		asm.LoadMapPtr(asm.R1, maps[3].FD()),
	)
	i = append(i, stackPtr(asm.R2, zeroIndex)...)
	i = append(i, asm.FnMapLookupElem.Call(), asm.JEq.Imm(asm.R0, 0, "rollback"),
		asm.LoadMem(asm.R1, asm.R0, 0, asm.DWord), asm.LoadMem(asm.R0, header, 0, asm.DWord),
		asm.JEq.Reg(asm.R1, asm.R0, "destination"),
		asm.StoreImm(asm.RFP, stackKey, 1, asm.Word).WithSymbol("rollback"),
	)
	i = append(i, tableLookup(table)...)
	i = append(i, asm.JEq.Imm(asm.R0, 0, "allow"), asm.Mov.Reg(header, asm.R0),
		asm.LoadMem(asm.R0, ctx, socketPort, asm.Word).WithSymbol("destination"),
		asm.HostTo(asm.BE, asm.R0, asm.Half),
		asm.StoreMem(asm.RFP, stackKey+4, asm.R0, asm.Word),
		asm.StoreMem(asm.RFP, stackEvent+24, asm.R0, asm.Word),
		asm.StoreMem(asm.RFP, stackEvent, now, asm.DWord),
	)
	// The two hooks provide different address fields but build the same key.
	if family == 0 {
		i = append(i, asm.StoreImm(asm.RFP, stackKey+18, -1, asm.Half),
			asm.LoadMem(asm.R0, ctx, socketIPv4, asm.Word), asm.StoreMem(asm.RFP, stackKey+20, asm.R0, asm.Word))
	} else {
		for off := int16(0); off < 16; off += 4 {
			i = append(i, asm.LoadMem(asm.R0, ctx, socketIPv6+off, asm.Word), asm.StoreMem(asm.RFP, stackKey+8+off, asm.R0, asm.Word))
		}
	}
	for off := int16(0); off < 16; off += 8 {
		i = append(i, asm.LoadMem(asm.R0, asm.RFP, stackKey+8+off, asm.DWord), asm.StoreMem(asm.RFP, stackEvent+8+off, asm.R0, asm.DWord))
	}
	for off := int16(0); off < 64; off += 8 {
		i = append(i, asm.LoadMem(asm.R0, header, 16+off, asm.DWord), asm.StoreMem(asm.RFP, stackEvent+32+off, asm.R0, asm.DWord))
	}
	// Code 0 is learning, 1 is allowed, 2 is outside in observe mode, and
	// 3 is refused. Telemetry failure leaves the return value intact.
	i = append(i, asm.Mov.Imm(ctx, 1), // Preserve the decision across telemetry helpers.
		asm.Mov.Imm(asm.R3, 0), asm.LoadMem(asm.R0, header, 16, asm.Byte), asm.JEq.Imm(asm.R0, 0, "emit"),
		asm.LoadMem(asm.R0, asm.RFP, stackKey+4, asm.Word), asm.JEq.Imm(asm.R0, 0, "outside"))
	i = append(i, tableLookup(table)...)
	i = append(i, asm.JEq.Imm(asm.R0, 0, "outside"), asm.LoadMem(asm.R0, asm.R0, 0, asm.DWord),
		asm.Mov.Imm(asm.R3, 1), asm.JEq.Imm(asm.R0, 0, "emit"), asm.JLT.Reg(now, asm.R0, "emit"),
		asm.Mov.Imm(asm.R3, 2).WithSymbol("outside"), asm.LoadMem(asm.R0, header, 8, asm.Word),
		asm.JEq.Imm(asm.R0, int32(observe), "emit"), asm.Mov.Imm(asm.R3, 3), asm.Mov.Imm(ctx, 0),
		asm.StoreMem(asm.RFP, stackEvent+28, asm.R3, asm.Word).WithSymbol("emit"),
		asm.LoadMapPtr(asm.R1, maps[1].FD()),
	)
	i = append(i, stackPtr(asm.R2, stackEvent)...)
	i = append(i, asm.Mov.Imm(asm.R3, 96), asm.Mov.Imm(asm.R4, 0), asm.FnRingbufOutput.Call(),
		asm.JEq.Imm(asm.R0, 0, "return"), asm.LoadMapPtr(asm.R1, maps[2].FD()))
	i = append(i, stackPtr(asm.R2, zeroIndex)...)
	i = append(i, asm.FnMapLookupElem.Call(), asm.JEq.Imm(asm.R0, 0, "return"),
		asm.Mov.Imm(asm.R1, 1), asm.StoreXAdd(asm.R0, asm.R1, asm.DWord),
		asm.Mov.Reg(asm.R0, ctx).WithSymbol("return"), asm.Return(),
		asm.Mov.Imm(asm.R0, 1).WithSymbol("allow"), asm.Return())
	return i
}

var hooks = [...]ebpf.AttachType{ebpf.AttachCGroupInet4Connect, ebpf.AttachCGroupInet6Connect}
