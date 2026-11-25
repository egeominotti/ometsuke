package healths

import (
	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// probeWords maps the probes of Tetragon's GetInfo (testdata/tetragon/
// info.json) to the mockup's words (Health:54-58), in the mockup's order.
// Each name is mapped only where the capture and Tetragon's feature
// detection at v1.8.0 (pkg/bpf/detect_linux.go) agree on what it means:
// signal is the bpf_send_signal helper, fmodret a fmod_ret program attached
// to security_task_prctl, override_return the bpf_override_return helper,
// lsm a BPF LSM program with bpf in /sys/kernel/security/lsm,
// kprobe_multi the multi-kprobe link, and large the million-instruction
// program limit. offNote, when set, replaces the note of a missing probe.
var probeWords = []struct {
	probe, name, note, offNote string
}{
	{"signal", "Kill a process", "signal helper", ""},
	{"fmodret", "Refuse a security hook", "fmod_ret on security_ functions", ""},
	{"override_return", "Refuse a system call", "override helper", ""},
	{"lsm", "LSM programs", "BPF LSM", "add bpf to lsm= at boot to enable"},
	{"kprobe_multi", "Many hooks at once", "kprobe multi", ""},
	{"large", "Large programs", "needed for most filters", ""},
}

// probeRows lists the probes the agent sent: those of probeWords first, in
// its order, then every other under its own name with no note, in the
// agent's order.
func probeRows(ps []health.Probe) []ProbeRow {
	byName := make(map[string]health.Probe, len(ps))
	for _, p := range ps {
		byName[p.Name] = p
	}
	rows := make([]ProbeRow, 0, len(ps))
	mapped := make(map[string]bool, len(probeWords))
	for _, w := range probeWords {
		p, ok := byName[w.probe]
		if !ok {
			continue
		}
		mapped[w.probe] = true
		row := probeRow(w.name, w.note, p.Enabled)
		if row.State == "missing" && w.offNote != "" {
			row.Note = w.offNote
		}
		rows = append(rows, row)
	}
	for _, p := range ps {
		if !mapped[p.Name] {
			rows = append(rows, probeRow(p.Name, "", p.Enabled))
		}
	}
	return rows
}

// probeRow is a probe's row: enabled is available, disabled missing, and
// unsaid unknown.
func probeRow(name, note string, enabled *bool) ProbeRow {
	switch {
	case enabled == nil:
		return ProbeRow{Name: name, Note: note, State: "unknown", Tone: words.Info}
	case *enabled:
		return ProbeRow{Name: name, Note: note, State: "available", Tone: words.Success}
	}
	return ProbeRow{Name: name, Note: note, State: "missing", Tone: words.Danger}
}
