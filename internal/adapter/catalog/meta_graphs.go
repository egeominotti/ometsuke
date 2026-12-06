package catalog

type graphInfo struct {
	title            string
	requiredPolicies []string
	mitreTechniques  []string
}

var graphMeta = map[string]graphInfo{
	"ai-agent-hijack":         {title: "AI Agent prompt-injection & hijack", requiredPolicies: []string{"ai-agent-credential-read", "ai-agent-mcp-config-tamper", "ai-agent-shell-escape", "ai-agent-imds-ssrf", "ai-agent-prompt-exfil-egress"}, mitreTechniques: []string{"T1059", "T1552.001", "T1071"}},
	"anomalous-egress":        {title: "Anomalous egress", requiredPolicies: []string{"anomalous-egress", "crypto-miner"}, mitreTechniques: []string{"T1071", "T1496"}},
	"bpf-rootkit-watch":       {title: "eBPF rootkit watch", requiredPolicies: []string{"bpf-program-load", "kh-bpf-link-create"}, mitreTechniques: []string{"T1014", "T1547"}},
	"cloud-imds-ssrf":         {title: "Cloud metadata (IMDS) SSRF", requiredPolicies: []string{"cloud-metadata-access"}, mitreTechniques: []string{"T1552.005"}},
	"container-escape":        {title: "Container escape", requiredPolicies: []string{"container-escape", "namespace-escape"}, mitreTechniques: []string{"T1611"}},
	"credential-theft":        {title: "Credential theft", requiredPolicies: []string{"credential-theft", "cloud-credentials-read"}, mitreTechniques: []string{"T1552.001", "T1003.008"}},
	"crypto-miner-egress":     {title: "Crypto-mining stratum egress", requiredPolicies: []string{"crypto-miner", "writable-path-exec"}, mitreTechniques: []string{"T1496"}},
	"fileless-memfd-chain":    {title: "Fileless memfd staging & C2", requiredPolicies: []string{"fileless-memfd-exec", "anomalous-egress"}, mitreTechniques: []string{"T1620", "T1059"}},
	"io-uring-evasion":        {title: "io_uring syscall evasion", requiredPolicies: []string{"kh-io-uring-setup"}, mitreTechniques: []string{"T1014", "T1562"}},
	"kernel-module-tampering": {title: "Kernel module (LKM) tampering", requiredPolicies: []string{"kernel-module-load", "kh-kernel-module-unload"}, mitreTechniques: []string{"T1547.006", "T1014"}},
	"ld-preload-hijack":       {title: "LD_PRELOAD dynamic linker hijack", requiredPolicies: []string{"ld-preload-tampering"}, mitreTechniques: []string{"T1574.006"}},
	"log-evasion-tamper":      {title: "Audit & system log evasion", requiredPolicies: []string{"pers-log-tampering", "pers-log-unlink"}, mitreTechniques: []string{"T1070.002"}},
	"overlay-dropper-egress":  {title: "Overlay-added dropper with egress", requiredPolicies: []string{"anomalous-egress"}, mitreTechniques: []string{"T1105", "T1059"}},
	"reverse-shell":           {title: "Reverse shell", requiredPolicies: []string{"reverse-shell"}, mitreTechniques: []string{"T1059.004"}},
	"runtime-package-drift":   {title: "Immutable container package drift", requiredPolicies: []string{"package-manager-exec"}, mitreTechniques: []string{"T1105", "T1505"}},
	"ssh-lateral-movement":    {title: "SSH lateral movement & key theft", requiredPolicies: []string{"lateral-ssh-egress", "cred-ssh-private-keys"}, mitreTechniques: []string{"T1021.004", "T1552.004"}},
	"sysctl-hardening-tamper": {title: "Runtime kernel sysctl tampering", requiredPolicies: []string{"kh-sysctl-kernel-write", "kh-lsm-securityfs-write"}, mitreTechniques: []string{"T1562.001"}},
}
