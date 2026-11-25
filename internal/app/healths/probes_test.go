package healths

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

func TestProbesInTheMockupsWordsThenTheRest(t *testing.T) {
	yes, no := true, false
	got := probeRows([]health.Probe{
		{Name: "override_return", Enabled: &no},
		{Name: "buildid", Enabled: &yes},
		{Name: "kprobe_multi", Enabled: &yes},
		{Name: "fmodret", Enabled: &yes},
		{Name: "signal", Enabled: &yes},
		{Name: "large", Enabled: &yes},
		{Name: "lsm", Enabled: &no},
		{Name: "something_new"},
	})
	want := []ProbeRow{
		{Name: "Kill a process", Note: "signal helper", State: "available", Tone: words.Success},
		{Name: "Refuse a security hook", Note: "fmod_ret on security_ functions", State: "available", Tone: words.Success},
		{Name: "Refuse a system call", Note: "override helper", State: "missing", Tone: words.Danger},
		{Name: "LSM programs", Note: "add bpf to lsm= at boot to enable", State: "missing", Tone: words.Danger},
		{Name: "Many hooks at once", Note: "kprobe multi", State: "available", Tone: words.Success},
		{Name: "Large programs", Note: "needed for most filters", State: "available", Tone: words.Success},
		{Name: "buildid", State: "available", Tone: words.Success},
		{Name: "something_new", State: "unknown", Tone: words.Info},
	}
	if len(got) != len(want) {
		t.Fatalf("probeRows = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestAnLSMThatIsOnNamesItsProgramType(t *testing.T) {
	yes := true
	got := probeRows([]health.Probe{{Name: "lsm", Enabled: &yes}})
	if len(got) != 1 || got[0] != (ProbeRow{Name: "LSM programs", Note: "BPF LSM", State: "available", Tone: words.Success}) {
		t.Errorf("probeRows = %+v", got)
	}
}

func TestAProbeTheAgentDidNotSendIsNotListed(t *testing.T) {
	if got := probeRows(nil); len(got) != 0 {
		t.Errorf("probeRows(nil) = %+v", got)
	}
}
