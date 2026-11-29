package catalog

import (
	"fmt"
	"slices"

	domaincat "github.com/egeominotti/ometsuke/internal/domain/catalog"
)

var curatedPacks = []domaincat.PolicyPack{
	{
		ID:       "kernel-hardening-baseline",
		Title:    "Kernel Hardening Baseline",
		Category: "kernel-hardening",
		Summary:  "Monitors eBPF program loads, kernel module loads, kexec, io_uring, KASLR symbol leaks and runtime /proc/sys/kernel writes.",
		PolicyIDs: []string{
			"bpf-program-load",
			"kernel-module-load",
			"kh-kexec-load",
			"kh-io-uring-setup",
			"kh-kallsyms-leak",
			"kh-sysctl-kernel-write",
		},
	},
	{
		ID:       "container-escape-defense",
		Title:    "Container Escape Defense",
		Category: "escape",
		Summary:  "Monitors runtime socket opens, namespace manipulation (setns/unshare), cgroup release_agent, PID 1 procfs traversal and escape CLIs.",
		PolicyIDs: []string{
			"container-escape",
			"namespace-escape",
			"esc-cgroup-release-agent",
			"esc-proc-self-exe-open",
			"esc-nsenter-unshare-exec",
			"esc-docker-kubectl-exec",
		},
	},
	{
		ID:       "cloud-secrets-guard",
		Title:    "Cloud & Credentials Guard",
		Category: "credentials",
		Summary:  "Monitors /etc/shadow, cloud CLI credentials, IMDS metadata access, SSH private keys, /proc/*/environ reads and .env files.",
		PolicyIDs: []string{
			"credential-theft",
			"cloud-credentials-read",
			"cloud-metadata-access",
			"cred-ssh-private-keys",
			"cred-env-proc-read",
			"cred-dotenv-files",
		},
	},
	{
		ID:       "c2-reverse-shell-watch",
		Title:    "C2 & Reverse Shell Watch",
		Category: "network",
		Summary:  "Monitors egress from temporary directories, shell/relay reverse shells, Stratum miners, SSH lateral movement, Tor/SOCKS and rogue listeners.",
		PolicyIDs: []string{
			"anomalous-egress",
			"reverse-shell",
			"crypto-miner",
			"lateral-ssh-egress",
			"net-tor-socks-egress",
			"net-high-port-listen",
		},
	},
	{
		ID:       "fileless-ransomware-watch",
		Title:    "Fileless & Runtime Drift Watch",
		Category: "execution",
		Summary:  "Monitors memfd_create staging, /proc/fd execution, writable-dir binaries, package managers, crypto CLIs and masqueraded dotfiles.",
		PolicyIDs: []string{
			"fileless-memfd-exec",
			"writable-path-exec",
			"exec-proc-fd-exec",
			"package-manager-exec",
			"exec-crypto-encode-tools",
			"exec-hidden-dotfile",
		},
	},
	{
		ID:       "host-persistence-fim",
		Title:    "Host Persistence & FIM",
		Category: "persistence",
		Summary:  "Monitors LD_PRELOAD hijacking, systemd/cron/sudoers/PAM writes, SSH authorized_keys, account files, log tampering and Ometsuke self-protection.",
		PolicyIDs: []string{
			"ld-preload-tampering",
			"systemd-persistence",
			"pers-ssh-authorized-keys",
			"pers-passwd-shadow-write",
			"pers-log-tampering",
			"fim-tetragon-ometsuke-write",
		},
	},
	{
		ID:       "ai-agent-runtime-guard",
		Title:    "AI-Agent & LLM Runtime Guard",
		Category: "ai-agents",
		Summary:  "Monitors autonomous AI coding agents, MCP configs, cloud IMDS SSRF, host secrets, container sockets, model weight tampering and GPU hijacking in Ring 0.",
		PolicyIDs: []string{
			"ai-agent-credential-read",
			"ai-agent-shell-escape",
			"ai-agent-imds-ssrf",
			"ai-agent-docker-sock",
			"ai-agent-model-weight-tamper",
			"ai-agent-gpu-hijack",
			"ai-agent-mcp-config-tamper",
			"ai-agent-prompt-exfil-egress",
		},
	},
}

func validatePacks(pols []domaincat.PolicyTemplate) ([]domaincat.PolicyPack, error) {
	byID := make(map[string]struct{}, len(pols))
	for _, p := range pols {
		byID[p.ID] = struct{}{}
	}
	out := make([]domaincat.PolicyPack, 0, len(curatedPacks))
	for _, pack := range curatedPacks {
		for _, pid := range pack.PolicyIDs {
			if _, ok := byID[pid]; !ok {
				return nil, fmt.Errorf("catalog pack %q references unknown policy %q", pack.ID, pid)
			}
		}
		cp := pack
		cp.PolicyIDs = slices.Clone(pack.PolicyIDs)
		out = append(out, cp)
	}
	return out, nil
}
