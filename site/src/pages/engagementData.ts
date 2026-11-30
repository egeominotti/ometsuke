export interface EngagementTier {
  id: string
  name: string
  badge: string
  tone: 'info' | 'accent' | 'live'
  featured?: boolean
  priceLabel: string
  subtitle: string
  bullets: string[]
  ctaLabel: string
  ctaHref: string
}

export const ENGAGEMENT_TIERS: EngagementTier[] = [
  {
    id: 'oss',
    name: 'Open-Source Core',
    badge: 'Apache-2.0 · Free Forever',
    tone: 'info',
    priceLabel: '$0 · Self-Hosted',
    subtitle: 'Full Ring 0 platform with zero crippled safety features, zero telemetry phone-home, and full source access.',
    bullets: [
      'All 116 monitor-first TracingPolicies, 7 starter packs & 18 CEL graphs',
      'Hybrid Post-Quantum TLS 1.3 fleet hub + outbound Reverse Live RPC',
      'Four-Eyes cryptographic seals, 28 MCP tools & all 6 TLA+ specs',
      'Single static Go binary + Docker Compose 9-stage local enterprise lab',
    ],
    ctaLabel: 'Deploy in 60 seconds ↓',
    ctaHref: '#quickstart',
  },
  {
    id: 'pilot',
    name: '14-Day Guided Pilot',
    badge: 'Fastest Path to Proof',
    tone: 'accent',
    featured: true,
    priceLabel: 'Scoped PoC · 2 Weeks',
    subtitle: 'Hands-on architecture review and live staging rollout on your real Linux, Kubernetes, or AI-agent hosts.',
    bullets: [
      'Live deployment with zero inbound ports on your staging cluster',
      'Custom policy & Blast Radius calibration for your critical workloads',
      'NIS2 / DORA / EU AI Act Art. 14 evidence mapping & WORM setup',
      'Executive CISO & Platform readout with measurable risk findings',
    ],
    ctaLabel: 'Configure your pilot ↓',
    ctaHref: '#enterprise-pilot',
  },
  {
    id: 'enterprise',
    name: 'Enterprise & Sovereign',
    badge: 'Annual SLA · Air-Gap',
    tone: 'live',
    priceLabel: 'Custom Fleet SLA',
    subtitle: 'Long-term engineering partnership for regulated enterprises, defense-grade air-gapped Linux, and large fleets.',
    bullets: [
      'Direct engineering SLA, security advisories & Tetragon kernel guidance',
      'Signed air-gap offline bundles, Helm validation & GitOps hardening',
      'Multi-tenant OIDC cluster RBAC, Four-Eyes HSM/WebCrypto & S3 WORM',
      'Custom TracingPolicy engineering & external auditor walkthroughs',
    ],
    ctaLabel: 'Request architecture brief ↓',
    ctaHref: '#enterprise-pilot',
  },
]

export const FLEET_SIZES = [
  { id: 'small', label: '1–25 hosts', tier: 'Open-Source Core or 14-Day Guided Pilot', timeline: '3–5 business days' },
  { id: 'mid', label: '25–250 hosts', tier: '14-Day Guided Enterprise Pilot', timeline: '2 weeks (staged canary)' },
  { id: 'large', label: '250–2,000 hosts', tier: 'Enterprise Production + Pilot Track', timeline: '2–4 weeks (multi-cluster)' },
  { id: 'global', label: '2,000+ / Sovereign', tier: 'Enterprise Sovereign & Air-Gap SLA', timeline: 'Custom multi-region plan' },
] as const

export const DEPLOY_TARGETS = [
  { id: 'linux', label: 'Bare-metal Linux / VMs', flag: '-tetragon unix:///var/run/tetragon/tetragon.sock' },
  { id: 'k8s', label: 'Kubernetes + GitOps', flag: 'Helm + ArgoCD / Flux monitor-first bundle' },
  { id: 'ai-gpu', label: 'AI Coding & GPU Clusters', flag: 'Pack: ai-agent-runtime-guard (8 policies)' },
] as const

export const PILOT_PRIORITIES = [
  { id: 'ai-guard', label: 'AI-Agent Ring 0 Guard', flag: 'pack=ai-agent-runtime-guard + graph=ai-agent-hijack' },
  { id: 'compliance', label: 'NIS2 / DORA / EU AI Act', flag: 'GET /api/v1/compliance/export (Ed25519 signed)' },
  { id: 'four-eyes', label: 'Four-Eyes Seals + WORM', flag: '-require-four-eyes -worm-s3-retention-days=365' },
  { id: 'pq-fleet', label: 'Post-Quantum Fleet (0 ports)', flag: 'TLS 1.3 X25519MLKEM768 + ML-DSA-65 Reverse RPC' },
  { id: 'airgap', label: 'Air-Gap / Sovereign Deploy', flag: './scripts/build-airgap-bundle.sh + -deadman-timeout=60s' },
] as const
