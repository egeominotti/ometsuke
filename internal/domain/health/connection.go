package health

import "time"

// ConnState is where the connection to the agent stands.
type ConnState string

// The states of the connection.
const (
	// ConnNone: no socket is known, so nothing is dialled until one is given.
	ConnNone ConnState = "none"
	// ConnConnecting: the first dial of a socket is under way.
	ConnConnecting ConnState = "connecting"
	// ConnConnected: the agent answered and its events are being read.
	ConnConnected ConnState = "connected"
	// ConnReconnecting: a dial failed or the stream ended; Ometsuke dials
	// again after a pause.
	ConnReconnecting ConnState = "reconnecting"
	// ConnReplay: this instance reads a recording and has no agent.
	ConnReplay ConnState = "replay"
)

// Connection is the state of the connection to the agent.
type Connection struct {
	State   ConnState
	Socket  string    // the agent's address, "unix://" and a path; empty for none and replay
	Since   time.Time // when the state was entered; zero for none and replay
	Problem string    // why the last dial or stream failed, while reconnecting
	Filter  string    // the event filter Tetragon is asked to apply; empty for none
}
