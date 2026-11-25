package agent

// The words of contract section 2 for an area that needs the agent. The
// console holds the same sentences (web/src/api/http/agent.ts), which
// words_test.go checks against these.
const (
	NotConnectedTitle  = "Not connected to Tetragon"
	NotConnectedDetail = "Start Ometsuke with -tetragon unix:///var/run/tetragon/tetragon.sock, or connect from the first run screen. Nothing is enforced from here until then."
	ReplayingTitle     = "This instance replays a recording"
	ReplayingDetail    = "A recording has no kernel behind it, so there is nothing to list, load, switch or measure. Start Ometsuke with -tetragon instead of -replay."
)

// The refusals of Connect.
const (
	replayingConflict = "This instance replays a recording."
	flagConflict      = "The socket is set by -tetragon; start Ometsuke without it to connect from here."
	notASocket        = "Not a Tetragon socket"
	socketShape       = "Give unix:// followed by an absolute path, such as unix:///var/run/tetragon/tetragon.sock."
	unavailableTitle  = "Tetragon did not answer"
	streamEnded       = "the event stream ended"
	streamBroke       = "the event stream broke"
	dialFailed        = "Tetragon did not answer"
	stopping          = "Ometsuke is stopping"
)
