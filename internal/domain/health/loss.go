package health

import "time"

// Stage is one place an event passes on its way from the kernel to the
// ledger, and where it can be lost.
type Stage string

// The stages, in the order events pass them.
const (
	// StageRingBuffer: programs in the kernel write events into a buffer
	// Tetragon reads; when it is full an event is dropped.
	StageRingBuffer Stage = "ring-buffer"
	// StageAgentQueue: Tetragon reads the buffer into its own queue.
	StageAgentQueue Stage = "agent-queue"
	// StageProcessData: an event waits briefly for the details of its
	// process, then goes out without them. It loses nothing; it counts the
	// events sent incomplete.
	StageProcessData Stage = "process-data"
	// StageStream: each gRPC listener has a queue, and a slow one loses
	// events; Tetragon's rate limit drops some too.
	StageStream Stage = "stream"
	// StageLedger: Ometsuke writes the events to its database.
	StageLedger Stage = "ledger"
)

// MeteredStages are the stages Tetragon's metrics measure, in the order
// events pass them; the ledger is Ometsuke's own.
func MeteredStages() []Stage {
	return []Stage{StageRingBuffer, StageAgentQueue, StageProcessData, StageStream}
}

// Reading is what Tetragon's counters say of one stage: the events that
// passed it and those it lost, since the agent started. For
// StageProcessData, Passed counts the events sent without their process.
type Reading struct {
	Stage  Stage
	Passed uint64
	Lost   uint64
}

// Cache is the agent's process cache: its size and capacity now, and its
// evictions since the agent started.
type Cache struct {
	Size, Capacity, Evictions uint64
}

// Loss is what Tetragon's metrics say now: one reading per metered stage,
// in the order of MeteredStages, and the process cache.
type Loss struct {
	Readings []Reading
	Cache    Cache
}

// Reading returns the reading of stage, if the loss holds one.
func (l Loss) Reading(stage Stage) (Reading, bool) {
	for _, r := range l.Readings {
		if r.Stage == stage {
			return r, true
		}
	}
	return Reading{}, false
}

// LossEvent is one increase of a stage's lost counter, as the sampler saw it.
type LossEvent struct {
	At    time.Time // the sample that first showed the increase
	Stage Stage
	Lost  uint64 // how many more were lost since the sample before
}

// LossTotal is what one stage lost over a span, in all, and when it last
// lost any.
type LossTotal struct {
	Stage Stage
	Lost  uint64
	Last  time.Time
}

// MaxLossCount is the largest count the console can represent as a JSON
// number without losing integer precision.
const MaxLossCount = 1<<53 - 1

// AddLossCounts sums counts without wrapping or exceeding MaxLossCount.
func AddLossCounts(a, b uint64) uint64 {
	return min(MaxLossCount, min(a, MaxLossCount)+min(b, MaxLossCount))
}

// Delta returns what was lost between two readings of one stage; a counter
// that went down (the agent restarted) counts from zero.
func Delta(before, after uint64) uint64 {
	if after < before {
		return after
	}
	return after - before
}
