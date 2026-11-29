import type { components } from '@/api/generated/schema'

type S = components['schemas']

export const fixtureForensicsSweep: S['HostForensicsSweep'] = {
  captured_at: '2026-11-25T14:02:30Z',
  hostname: 'lab-vm-01',
  kernel_release: '6.12.118+deb13-amd64',
  live: true,
  risk_score: 85,
  overall_severity: 'critical',
  chain_hash_sha256: 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855',
  active_policies_count: 17,
  loaded_modules_count: 91,
  suspicious_modules: [],
  total_findings: 3,
  critical_findings: 2,
  high_findings: 1,
  taint: {
    raw_mask: 4096,
    tainted: true,
    flags: [
      {
        bit: 12,
        letter: 'O',
        name: 'out-of-tree-module',
        description: 'Out-of-tree kernel module loaded (potential LKM rootkit vector)',
        severity: 'high',
      },
    ],
  },
  hidden_pids: {
    proc_dir_count: 118,
    cross_view_checked: 118,
    hidden_pids: [],
    suspicious: false,
    detail: 'Cross-view verified 118 PIDs across /proc directory listing and direct probes; no hidden processes detected.',
  },
  persistence: [
    {
      category: 'ld-preload',
      path: '/etc/ld.so.preload',
      detail: '/tmp/libinject.so',
      suspicious: true,
      reason: 'Non-empty /etc/ld.so.preload injects shared libraries into every dynamically linked process',
      mitre: 'T1574.006',
      severity: 'critical',
    },
    {
      category: 'systemd',
      path: '/etc/systemd/system/ometsuke.service',
      detail: 'ExecStart=/usr/local/bin/ometsuke -tetragon /var/run/tetragon/tetragon.sock',
      suspicious: false,
      reason: '',
      mitre: 'T1543.002',
      severity: 'info',
    },
    {
      category: 'ssh-keys',
      path: '/root/.ssh/authorized_keys',
      detail: '1 authorized key(s) (ssh-ed25519)',
      suspicious: false,
      reason: '',
      mitre: 'T1098.004',
      severity: 'info',
    },
  ],
  suid_binaries: [
    {
      path: '/tmp/rootme',
      mode: '4755',
      size_bytes: 14820,
      suspicious: true,
      reason: 'SUID/SGID binary located in world-writable temporary directory',
      mitre: 'T1548.001',
      severity: 'critical',
    },
    {
      path: '/usr/bin/sudo',
      mode: '4755',
      size_bytes: 281624,
      suspicious: false,
      reason: '',
      mitre: 'T1548.001',
      severity: 'info',
    },
  ],
}
