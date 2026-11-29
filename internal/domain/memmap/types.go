// Package memmap implements read-only per-process virtual memory forensics
// and anomaly detection (RWX pages, fileless memfd, anonymous executable maps,
// deleted executable mappings, executable heap/stack and temp library loads).
package memmap

import "time"

// RegionKind classifies one virtual memory area (VMA) from /proc/<pid>/maps.
type RegionKind string

const (
	KindBinary  RegionKind = "binary"
	KindLibrary RegionKind = "library"
	KindHeap    RegionKind = "heap"
	KindStack   RegionKind = "stack"
	KindAnon    RegionKind = "anon"
	KindMemfd   RegionKind = "memfd"
	KindVDSO    RegionKind = "vdso"
	KindFile    RegionKind = "file"
)

// Region describes a single virtual memory mapping for a Linux process.
type Region struct {
	Start      string // hex start address, e.g. 7f8a12000000
	End        string // hex end address
	SizeKB     int64  // mapping size in KiB
	Perms      string // 4-char Linux perms, e.g. r-xp, rw-p, rwxp
	Readable   bool
	Writable   bool
	Executable bool
	Private    bool
	Offset     string
	Inode      uint64
	Pathname   string
	Kind       RegionKind
	Flags      []string // anomaly flags: rwx, anon-exec, memfd-exec, deleted-exec, heap-exec, stack-exec, tmp-lib
	Severity   string   // critical, high, medium, low, info
}

// Finding is a high-signal memory forensics finding with MITRE ATT&CK attribution.
type Finding struct {
	Code        string
	Severity    string
	Title       string
	Detail      string
	MITRE       string
	RegionStart string
	Pathname    string
}

// Totals summarizes memory composition and security flags for one process.
type Totals struct {
	VmSizeKB       int64
	RssKB          int64
	PssKB          int64
	SharedCleanKB  int64
	SharedDirtyKB  int64
	PrivateCleanKB int64
	PrivateDirtyKB int64
	AnonKB         int64
	FileBackedKB   int64
	SwapKB         int64
	LockedKB       int64
	Threads        int
	SeccompMode    int // 0=disabled, 1=strict, 2=filter
	NoNewPrivs     bool
	CapEff         string // hex capability bitmask from /proc/<pid>/status
	CapPrm         string
}

// MemoryEventRef correlates a recent Tetragon eBPF memory-related event with a process.
type MemoryEventRef struct {
	ID       string
	At       time.Time
	Hook     string
	Policy   string
	Severity string
	Detail   string
}

// ProcessSummary is one row in the host-wide process memory forensics scan.
type ProcessSummary struct {
	PID              uint32
	PPID             uint32
	Name             string
	Binary           string
	ContainerID      string
	Container        string
	MapsReadable     bool
	RssKB            int64
	PssKB            int64
	VmSizeKB         int64
	RegionCount      int
	RWXCount         int
	AnonExecCount    int
	MemfdExecCount   int
	DeletedExecCount int
	AnomalyScore     int
	TopSeverity      string
	SeccompMode      int
	NoNewPrivs       bool
	MemoryHooks      []string
}

// HostOverview is the live host-wide scan of all Ring 3 processes.
type HostOverview struct {
	CapturedAt       time.Time
	Hostname         string
	Live             bool
	MapsAccessCount  int
	ScannedProcesses int
	TotalRssKB       int64
	TotalRWXRegions  int
	TotalAnonExec    int
	TotalMemfdExec   int
	TotalDeletedExec int
	FlaggedProcesses int
	Processes        []ProcessSummary
}

// OpenFD describes one open file descriptor read from /proc/<pid>/fd.
type OpenFD struct {
	FD         int
	Target     string
	Kind       string // socket, memfd, deleted, sensitive, pty, pipe, file
	Suspicious bool
	Reason     string
}

// NamespaceInfo describes one Linux namespace and whether it matches host PID 1.
type NamespaceInfo struct {
	Name       string
	Inode      string
	HostShared bool
}

// ProcessReport is the deep VMA forensics dossier for a single PID.
type ProcessReport struct {
	CapturedAt   time.Time
	Hostname     string
	Live         bool
	MapsReadable bool
	PID          uint32
	PPID         uint32
	Name         string
	Binary       string
	ExeSHA256    string
	ExeDeleted   bool
	ContainerID  string
	Container    string
	AnomalyScore int
	TopSeverity  string
	Totals       Totals
	Findings     []Finding
	Regions      []Region
	OpenFDs      []OpenFD
	Namespaces   []NamespaceInfo
	MemoryEvents []MemoryEventRef
}

// RawProcess holds the raw parsed Linux /proc snapshot for one user-space process.
type RawProcess struct {
	PID          uint32
	PPID         uint32
	Name         string
	Binary       string
	ExeSHA256    string
	ExeDeleted   bool
	ContainerID  string
	MapsReadable bool
	Totals       Totals
	Regions      []Region
	OpenFDs      []OpenFD
	Namespaces   []NamespaceInfo
}
