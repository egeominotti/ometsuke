// Package hostinfo reads the kernel Ometsuke runs on, which is the kernel
// Tetragon's programs run in: its release, its machine and whether it
// carries BTF type information, which Tetragon needs.
package hostinfo

// Probe is the port.HostProbe of this system.
type Probe struct{}
