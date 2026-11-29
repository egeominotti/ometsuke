package catalog

var metaAIAgents = map[string]policyInfo{
	"ai-agent-credential-read": {
		title:    "AI Agent Credential & API Key Read",
		category: "ai-agents",
		summary:  "Monitors Ring 0 file opens on ~/.aws, ~/.ssh, ~/.kube, .env, and LLM API key paths to catch prompt-injected credential theft.",
	},
	"ai-agent-shell-escape": {
		title:    "AI Agent Tunnel & Reverse-Shell Exec",
		category: "ai-agents",
		summary:  "Monitors execution of nc, ncat, socat, chisel, ngrok, and cloudflared spawned by compromised AI coding or automation agents.",
	},
	"ai-agent-imds-ssrf": {
		title:    "AI Agent Cloud Metadata (IMDS) SSRF",
		category: "ai-agents",
		summary:  "Monitors Ring 0 tcp_connect attempts to AWS/GCP/Azure/Alibaba metadata endpoints (169.254.169.254) from AI agent sandboxes.",
	},
	"ai-agent-docker-sock": {
		title:    "AI Agent Container Runtime Socket Access",
		category: "ai-agents",
		summary:  "Monitors opens on docker.sock, containerd.sock, crio.sock, and podman.sock to stop sandboxed AI agents from escaping to the host.",
	},
	"ai-agent-model-weight-tamper": {
		title:    "AI Model Weight & Checkpoint Write",
		category: "ai-agents",
		summary:  "Monitors Ring 0 file writes to .safetensors, .gguf, .onnx, .ckpt, and .pt weights to detect silent model poisoning.",
	},
	"ai-agent-gpu-hijack": {
		title:    "AI Cluster GPU Device Hijack",
		category: "ai-agents",
		summary:  "Monitors /dev/nvidia*, /dev/kfd, and /dev/dri/renderD opens by binaries running from temporary directories (/tmp, /dev/shm).",
	},
	"ai-agent-mcp-config-tamper": {
		title:    "AI MCP Client Configuration Tampering",
		category: "ai-agents",
		summary:  "Monitors Ring 0 file writes to mcp.json, claude_desktop_config.json, .cursor/mcp.json, and .codex/config.toml for tool persistence.",
	},
	"ai-agent-prompt-exfil-egress": {
		title:    "AI Agent Non-Standard Port Egress",
		category: "ai-agents",
		summary:  "Monitors outbound TCP connections on non-HTTP/DNS ports from curl, wget, python3, and node runtimes used for exfiltration.",
	},
}
