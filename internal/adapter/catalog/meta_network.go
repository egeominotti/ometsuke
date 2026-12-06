package catalog

var metaNetwork = map[string]policyInfo{
	"anomalous-egress":           {"Anomalous egress", "network", "Observes outbound TCP connections started by executables under /tmp, /var/tmp or /dev/shm."},
	"cloud-metadata-access":      {"Cloud metadata service (IMDS)", "network", "Observes outbound TCP connections to cloud metadata endpoints (169.254.169.254, 169.254.170.2, 100.100.100.200)."},
	"crypto-miner":               {"Crypto-mining stratum ports", "network", "Observes outbound TCP connections to common mining pool ports (3333, 4444, 5555, 14433, 14444)."},
	"lateral-ssh-egress":         {"Outbound SSH lateral movement", "network", "Observes outbound TCP connections to SSH ports (22, 2222) to highlight lateral movement from workloads."},
	"net-curl-wget-egress":       {"HTTP downloader outbound connections", "network", "Observes outbound TCP connections from curl, wget and aria2c to catch payload staging and exfiltration."},
	"net-db-exfil-egress":        {"Shell and script connections to databases", "network", "Observes outbound TCP connections to MySQL, PostgreSQL, Redis and MongoDB ports from interactive shells or Python."},
	"net-dns-over-tcp-egress":    {"Shell DNS-over-TCP tunneling", "network", "Observes outbound TCP connections to DNS and DoT ports (53, 853) initiated by shells or executables under /tmp, /var/tmp or /dev/shm."},
	"net-docker-api-egress":      {"Remote Docker API connections", "network", "Observes outbound TCP connections to Docker daemon API ports (2375, 2376) used in lateral container takeover."},
	"net-ftp-tftp-telnet-egress": {"Cleartext legacy protocol egress", "network", "Observes outbound TCP connections to FTP and Telnet ports (21, 23) used for unencrypted staging or legacy pivoting."},
	"net-high-port-listen":       {"New listening socket creation", "network", "Observes security_socket_listen calls to detect unauthorized bind shells and rogue local listeners."},
	"net-irc-c2-egress":          {"IRC botnet C2 ports", "network", "Observes outbound TCP connections to standard IRC and IRC-TLS ports (6667, 6668, 6669, 6697)."},
	"net-k8s-api-egress":         {"Kubernetes API and etcd egress", "network", "Observes outbound TCP connections to kube-apiserver, kubelet and etcd ports (6443, 10250, 2379, 2380)."},
	"net-proxy-tunnel-tools":     {"Reverse proxy and tunnel binaries", "network", "Observes outbound TCP connections from ssh, autossh, chisel, ngrok and frpc tunneling utilities."},
	"net-smb-rdp-lateral":        {"SMB, RDP and WinRM lateral ports", "network", "Observes outbound TCP connections to Windows lateral-movement ports (445, 3389, 5985, 5986)."},
	"net-smtp-spam-egress":       {"Outbound SMTP relay connections", "network", "Observes outbound TCP connections to SMTP ports (25, 465, 587) to catch compromised mailers or exfiltration."},
	"net-tor-socks-egress":       {"Tor and SOCKS proxy egress", "network", "Observes outbound TCP connections to Tor and SOCKS proxy ports (1080, 9050, 9051, 9150)."},
	"raw-socket-creation":        {"Raw socket creation", "network", "Observes SOCK_RAW socket creation used for packet sniffing, ARP/ICMP spoofing and covert channels."},
	"reverse-shell":              {"Reverse shell connections", "network", "Observes outbound TCP connections opened by shells, Python or network relay utilities."},
}
