package catalog

var metaExecution = map[string]policyInfo{
	"exec-archive-exfil-tools": {"Archive and data transfer tools", "execution", "Observes execution of tar, zip, gzip, 7z, rsync, scp, sftp and rclone for data staging detection."},
	"exec-compiler-toolchain":  {"On-host compiler and linker tools", "execution", "Observes execution of gcc, g++, clang, cc, as, ld, make and go to spot on-host exploit compilation."},
	"exec-crypto-encode-tools": {"Encryption and payload decoding tools", "execution", "Observes execution of openssl, gpg, base64, xxd and age used for payload decoding or ransomware encryption."},
	"exec-debug-inject-tools":  {"Debuggers and kernel tracing CLIs", "execution", "Observes execution of gdb, strace, ltrace, lldb, bpftool and perf inside production workloads."},
	"exec-disk-forensic-tools": {"Disk wiping and partitioning tools", "execution", "Observes execution of dd, fdisk, parted, mkfs.ext4, shred and wipe to detect destructive tampering."},
	"exec-firewall-tools":      {"Host firewall modification tools", "execution", "Observes execution of iptables, ip6tables, nft, ufw, firewall-cmd and ebtables."},
	"exec-hidden-dotfile":      {"Masqueraded hidden dotfile binaries", "execution", "Observes execution of hidden executables masquerading as system workers (/.kworker, /.cache, /.update, /.systemd, /.agent)."},
	"exec-net-recon-tools":     {"Network discovery and sniffing tools", "execution", "Observes execution of nmap, masscan, tcpdump, tshark, arp and ss reconnaissance utilities."},
	"exec-proc-fd-exec":        {"Fileless /proc/fd and memfd execution", "execution", "Observes execution of paths under /proc/self/fd, /proc/thread-self/fd or /memfd: descriptors."},
	"exec-script-interpreters": {"Scripting interpreter invocations", "execution", "Observes execution of python3, perl, ruby, php, node, lua and awk in minimal container images."},
	"exec-volatile-mounts":     {"Volatile runtime mount execution", "execution", "Observes execution of binaries staged inside /run, /var/run or /dev/mqueue volatile mounts."},
	"fileless-memfd-exec":      {"Fileless memfd staging", "execution", "Observes sys_memfd_create calls commonly used to stage and execute in-memory ELF payloads without touching disk."},
	"package-manager-exec":     {"Runtime package & download tools", "execution", "Observes execution of apt, dpkg, apk, yum, dnf, pip3 and curl to detect drift in immutable containers."},
	"writable-path-exec":       {"Writable directory execution", "execution", "Observes executions of binaries placed under world-writable directories (/tmp, /var/tmp, /dev/shm)."},
}
