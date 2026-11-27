// Package egress defines workload-scoped outbound TCP rules and recorded attempts.
package egress

import "time"

type Target struct {
	Key, Name, Kind, Generation, Cgroup, BootID string
	Inode                                       uint64
	Enforceable                                 bool
	Limitation                                  string
}

type Rule struct {
	Address   string
	Port      uint16
	ExpiresAt *time.Time
}

type Command struct {
	Action, Revision string
	Rules            []Rule
}

type Status struct {
	Mode, Revision string
	IPv4, IPv6     bool
	Deadline       *time.Time
}

type Attempt struct {
	Address           string
	Port              uint16
	At                time.Time
	Verdict, Revision string
	Count             uint64
}

type Preview struct {
	From, Until                              time.Time
	Allowed, Outside, Unknown, Lost, Evicted uint64
	Insufficient, Gaps                       bool
}

type Destination struct {
	Address     string
	Port        uint16
	First, Last time.Time
	Count       uint64
	Attempts    []Attempt
}
