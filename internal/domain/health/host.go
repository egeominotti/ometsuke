package health

// Host is the kernel Ometsuke runs on, which is the agent's: Ometsuke runs
// next to Tetragon. Known is false where the kernel cannot be read, as on
// macOS, and then nothing else is set.
type Host struct {
	Release string // the kernel release, as uname says it: "6.12.118+deb13-amd64"
	Arch    string // the machine, as uname says it: "x86_64", "aarch64"
	BTF     bool   // /sys/kernel/btf/vmlinux exists
	Known   bool
}
