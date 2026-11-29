package catalog

var metaIntegrity = map[string]policyInfo{
	"fim-auditd-config-write":     {"Auditd and syslog config tampering", "integrity", "Observes writes to /etc/audit, /etc/audisp, /etc/rsyslog.conf and /etc/rsyslog.d."},
	"fim-ca-certificates-write":   {"Root CA trust store tampering", "integrity", "Observes writes to /etc/ssl/certs, /usr/local/share/ca-certificates and /etc/ca-certificates."},
	"fim-docker-config-write":     {"Container runtime config tampering", "integrity", "Observes writes to /etc/docker, /etc/containerd and /etc/crio daemon configuration directories."},
	"fim-k8s-manifests-write":     {"Kubernetes static pod and CNI writes", "integrity", "Observes writes to /etc/kubernetes/manifests, /var/lib/kubelet and /etc/cni/net.d."},
	"fim-kernel-coredump-read":    {"Crash dump and core file harvesting", "integrity", "Observes reads under /var/lib/systemd/coredump and /var/crash that may contain process secrets."},
	"fim-motd-issue-write":        {"MOTD script execution tampering", "integrity", "Observes writes to /etc/update-motd.d, /etc/motd and /etc/issue executed on SSH logins."},
	"fim-shared-libs-write":       {"Shared library directory writes", "integrity", "Observes writes under /usr/lib, /lib, /lib64 and /usr/local/lib to catch library trojanization."},
	"fim-system-binaries-write":   {"System binary directory writes", "integrity", "Observes writes under /usr/bin, /usr/sbin, /bin, /sbin and /usr/local/bin to detect binary trojanization."},
	"fim-tetragon-ometsuke-write": {"Security agent self-protection", "integrity", "Observes writes to /etc/tetragon, /var/lib/ometsuke and /etc/ometsuke configuration and state directories."},
	"fim-webserver-root-write":    {"Web root and proxy config tampering", "integrity", "Observes writes under /var/www, /usr/share/nginx/html, /etc/nginx and /etc/apache2 to spot webshells."},
}
