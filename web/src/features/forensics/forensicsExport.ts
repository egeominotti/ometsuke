import type { components } from '@/api/generated/schema'

type HostForensicsSweep = components['schemas']['HostForensicsSweep']
type ForensicsIOCScanResult = components['schemas']['ForensicsIOCScanResult']

function safeFilenamePart(raw: string): string {
  const cleaned = (raw || 'host').replace(/[^a-zA-Z0-9._-]/g, '_')
  return cleaned || 'host'
}

function escapeStixString(raw: string): string {
  return raw.replace(/\\/g, '\\\\').replace(/'/g, "\\'")
}

function toBase64Utf8(raw: string): string {
  const bytes = new TextEncoder().encode(raw)
  let bin = ''
  for (const b of bytes) bin += String.fromCharCode(b)
  return btoa(bin)
}

function triggerDownload(filename: string, mime: string, content: string) {
  const blob = new Blob([content], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}

/** Exports a STIX 2.1 JSON threat-intelligence bundle for SIEM/SOAR/MISP ingestion. */
export function downloadStixBundle(sweep: HostForensicsSweep, ioc?: ForensicsIOCScanResult) {
  const now = sweep.captured_at
  const host = sweep.hostname || 'host'
  const safeHost = safeFilenamePart(host)
  const suffix = sweep.chain_hash_sha256.toLowerCase().replace(/[^0-9a-f]/g, '').slice(0, 12).padEnd(12, '0')
  const sensorId = `identity--00000000-0000-4000-8000-${suffix}`

  const objects: Record<string, unknown>[] = [
    {
      type: 'identity',
      spec_version: '2.1',
      id: sensorId,
      created: now,
      modified: now,
      name: `Ometsuke eBPF Sensor (${host})`,
      identity_class: 'system',
    },
    {
      type: 'note',
      spec_version: '2.1',
      id: `note--00000000-0000-4000-8001-${suffix}`,
      created: now,
      modified: now,
      created_by_ref: sensorId,
      abstract: `DFIR host sweep on ${host} (risk ${String(sweep.risk_score)}/100)`,
      content: `Kernel ${sweep.kernel_release} · taint=${String(sweep.taint.raw_mask)} · chain_sha256=${sweep.chain_hash_sha256}`,
      object_refs: [sensorId],
    },
  ]

  let seq = 10
  const nextVariant = () => (0x8000 | (seq++ & 0x0fff)).toString(16)
  for (const p of sweep.persistence.filter((x) => x.suspicious)) {
    objects.push({
      type: 'indicator',
      spec_version: '2.1',
      id: `indicator--00000000-0000-4000-${nextVariant()}-${suffix}`,
      created: now,
      modified: now,
      created_by_ref: sensorId,
      name: `${p.category}: ${p.path}`,
      description: `${p.reason} (${p.detail})`,
      indicator_types: ['malicious-activity'],
      pattern_type: 'stix',
      pattern: `[file:name = '${escapeStixString(p.path)}']`,
      valid_from: now,
      external_references: [{ source_name: 'mitre-attack', external_id: p.mitre }],
    })
  }
  for (const m of ioc?.matches ?? []) {
    objects.push({
      type: 'indicator',
      spec_version: '2.1',
      id: `indicator--00000000-0000-4000-${nextVariant()}-${suffix}`,
      created: m.observed_at,
      modified: m.observed_at,
      created_by_ref: sensorId,
      name: `${m.rule_id}: ${m.title}`,
      description: `${m.source} · ${m.subject} · ${m.evidence}`,
      indicator_types: ['anomalous-activity'],
      pattern_type: 'stix',
      pattern: `[artifact:payload_bin = '${toBase64Utf8(m.indicator)}']`,
      valid_from: m.observed_at,
      external_references: [{ source_name: 'mitre-attack', external_id: m.mitre }],
    })
  }

  const bundle = {
    type: 'bundle',
    id: `bundle--00000000-0000-4000-9000-${suffix}`,
    objects,
  }
  triggerDownload(`ometsuke-stix21-${safeHost}.json`, 'application/stix+json;charset=utf-8', JSON.stringify(bundle, null, 2))
}

/** Exports a SARIF 2.1.0 security report compatible with GitHub Security & CI pipelines. */
export function downloadSarifReport(sweep: HostForensicsSweep, ioc?: ForensicsIOCScanResult) {
  const host = sweep.hostname || 'host'
  const safeHost = safeFilenamePart(host)
  const toLevel = (sev: string) => (sev === 'critical' || sev === 'high' ? 'error' : sev === 'medium' ? 'warning' : 'note')

  const results: Record<string, unknown>[] = []
  for (const p of sweep.persistence.filter((x) => x.suspicious)) {
    results.push({
      ruleId: `DFIR-PERSIST-${p.mitre}`,
      level: toLevel(p.severity),
      message: { text: `${p.reason} (${p.detail})` },
      locations: [{ physicalLocation: { artifactLocation: { uri: p.path } } }],
    })
  }
  for (const s of sweep.suid_binaries.filter((x) => x.suspicious)) {
    results.push({
      ruleId: `DFIR-SUID-${s.mitre}`,
      level: toLevel(s.severity),
      message: { text: `${s.reason} (mode ${s.mode})` },
      locations: [{ physicalLocation: { artifactLocation: { uri: s.path } } }],
    })
  }
  for (const m of ioc?.matches ?? []) {
    results.push({
      ruleId: `${m.rule_id}-${m.mitre}`,
      level: toLevel(m.severity),
      message: { text: `[${m.source}] ${m.title}: ${m.subject} — ${m.evidence}` },
      locations: [{ physicalLocation: { artifactLocation: { uri: m.subject } } }],
    })
  }

  const sarif = {
    $schema: 'https://json.schemastore.org/sarif-2.1.0.json',
    version: '2.1.0',
    runs: [
      {
        tool: {
          driver: {
            name: 'Ometsuke DFIR',
            informationUri: 'https://github.com/egeominotti/ometsuke',
            properties: { hostname: host, kernel: sweep.kernel_release, chain_hash_sha256: sweep.chain_hash_sha256 },
          },
        },
        results,
      },
    ],
  }
  triggerDownload(`ometsuke-dfir-${safeHost}.sarif.json`, 'application/sarif+json;charset=utf-8', JSON.stringify(sarif, null, 2))
}
