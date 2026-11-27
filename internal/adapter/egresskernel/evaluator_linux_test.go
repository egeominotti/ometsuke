package egresskernel

import (
	"encoding/binary"
	"net/netip"
	"os"
	"testing"
	"time"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/asm"
	"golang.org/x/sys/unix"
)

// Run the connect decision instructions on synthetic socket-address bytes
// using BPF_PROG_TEST_RUN. No link, workload, or network endpoint is involved.
func TestLabUnattachedDecisionBytecode(t *testing.T) {
	if os.Getenv("OMETSUKE_LAB_EGRESS_OBSERVE") != "1" {
		t.Skip("requires BPF capability")
	}
	var maps [4]*ebpf.Map
	for i, spec := range specs() {
		m, err := ebpf.NewMap(spec)
		if err != nil {
			t.Fatal(err)
		}
		defer m.Close()
		maps[i] = m
	}
	now, err := clockNow()
	if err != nil {
		t.Fatal(err)
	}
	oldIP := netip.MustParseAddr("192.0.2.1")
	newIP := netip.MustParseAddr("192.0.2.2")
	oldPair := key{Lane: 1, Port: 443, Addr: oldIP.As16()}
	newPair := key{Port: 443, Addr: newIP.As16()}
	p := image{
		key{}:        {Mode: trial, Deadline: now.boot + uint64(time.Hour), Revision: label("new")},
		key{Lane: 1}: {Mode: enforce, Revision: label("approved")}, oldPair: {}, newPair: {},
	}
	if err := p.publish(maps[0]); err != nil {
		t.Fatal(err)
	}
	testSocket := syntheticHook(t, maps)
	expect := func(ip netip.Addr, port uint16, want uint32) {
		t.Helper()
		data := make([]byte, 64)
		// Socket-filter test runs place skb->data after the Ethernet header.
		socket := data[14:]
		addr := ip.As4()
		copy(socket[4:8], addr[:])
		binary.BigEndian.PutUint16(socket[24:26], port)
		binary.NativeEndian.PutUint32(socket[36:40], unix.IPPROTO_TCP)
		got, _, err := testSocket.Test(data)
		if err != nil || got != want {
			t.Fatalf("%v:%v: got %d, %v; want %d", ip, port, got, err, want)
		}
	}
	expect(newIP, 443, 1)
	expect(oldIP, 443, 0)
	expect(newIP, 80, 0)
	expired := now.boot - 1
	p[key{}] = value{Mode: trial, Deadline: expired, Revision: label("new")}
	if err := p.publish(maps[0]); err != nil {
		t.Fatal(err)
	}
	expect(newIP, 443, 0)
	expect(oldIP, 443, 1)
	// A previously acknowledged trial remains current after its old deadline.
	if err := maps[3].Put(uint32(0), expired); err != nil {
		t.Fatal(err)
	}
	expect(newIP, 443, 1)
	expect(oldIP, 443, 0)
	p[newPair] = value{Deadline: expired}
	if err := p.publish(maps[0]); err != nil {
		t.Fatal(err)
	}
	expect(newIP, 443, 0)
	// Exhaust the telemetry ring without consuming it. Reporting failure
	// must neither allow an outside tuple nor refuse an allowed tuple.
	if err := maps[3].Put(uint32(0), uint64(0)); err != nil {
		t.Fatal(err)
	}
	for range 2700 {
		expect(oldIP, 443, 1)
	}
	expect(newIP, 443, 0)
	var lost uint64
	if err := maps[2].Lookup(uint32(0), &lost); err != nil || lost == 0 {
		t.Fatalf("missing loss: %d %v", lost, err)
	}
}

func syntheticHook(t *testing.T, maps [4]*ebpf.Map) *ebpf.Program {
	t.Helper()
	// Replace only the initial acquisition of the hook's context pointer.
	// Copy synthetic packet bytes to a separate part of the stack and run
	// the original protocol, selector, rule, reporting and return paths.
	body := hookInstructions(0, maps)
	i := asm.Instructions{asm.Mov.Imm(asm.R2, 0)}
	i = append(i, stackPtr(asm.R3, -192)...)
	i = append(i, asm.Mov.Imm(asm.R4, 40), asm.FnSkbLoadBytes.Call(), asm.JNE.Imm(asm.R0, 0, "allow"))
	i = append(i, stackPtr(asm.R6, -192)...)
	i = append(i, body[1:]...)
	p, err := ebpf.NewProgram(&ebpf.ProgramSpec{Name: "ome_test_eval", Type: ebpf.SocketFilter, License: "GPL", Instructions: i})
	if err != nil {
		t.Fatalf("synthetic program: %+v", err)
	}
	t.Cleanup(func() { p.Close() })
	return p
}
