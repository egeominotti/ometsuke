import type { ConsoleClient } from '../api/client'
import type { components } from '../api/generated/schema'

type S = components['schemas']

const POLICIES: S['CatalogPolicy'][] = [
  {
    id: 'anomalous-egress',
    name: 'ometsuke-anomalous-egress',
    title: 'Anomalous egress',
    summary: 'Observes outbound TCP connections started by executables under /tmp, /var/tmp or /dev/shm.',
    mode: 'monitor',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-anomalous-egress\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n',
  },
  {
    id: 'container-escape',
    name: 'ometsuke-container-escape',
    title: 'Container escape vectors',
    summary: 'Observes file opens on container runtime sockets, kernel core_pattern and host cron tables.',
    mode: 'monitor',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-container-escape\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n',
  },
  {
    id: 'credential-theft',
    name: 'ometsuke-credential-theft',
    title: 'Credential file access',
    summary: 'Observes reads of /etc/shadow, /etc/gshadow, root SSH keys and Kubernetes service account tokens.',
    mode: 'monitor',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-credential-theft\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n',
  },
  {
    id: 'crypto-miner',
    name: 'ometsuke-crypto-miner',
    title: 'Crypto-mining stratum ports',
    summary: 'Observes outbound TCP connections to common mining pool ports (3333, 4444, 5555, 14433, 14444).',
    mode: 'monitor',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-crypto-miner\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n',
  },
  {
    id: 'reverse-shell',
    name: 'ometsuke-reverse-shell',
    title: 'Reverse shell connections',
    summary: 'Observes outbound TCP connections opened by shells, Python or network relay utilities.',
    mode: 'monitor',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-reverse-shell\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n',
  },
]

const GRAPHS: S['CatalogGraph'][] = [
  {
    id: 'anomalous-egress',
    name: 'anomalous-egress',
    title: 'Anomalous egress',
    summary: 'Detects temporary binaries or suspected crypto miners opening outbound TCP connections.',
    revision: 1,
    yaml: 'graph: anomalous-egress\nrevision: 1\nabout: Detects temporary binaries or suspected crypto miners opening outbound TCP connections.\n',
  },
  {
    id: 'container-escape',
    name: 'container-escape',
    title: 'Container escape',
    summary: 'Detects container processes accessing host escape vectors such as docker.sock or core_pattern.',
    revision: 1,
    yaml: 'graph: container-escape\nrevision: 1\nabout: Detects container processes accessing host escape vectors such as docker.sock or core_pattern.\n',
  },
  {
    id: 'credential-theft',
    name: 'credential-theft',
    title: 'Credential theft',
    summary: 'Detects reads of system shadow files, SSH keys, or Kubernetes service account tokens.',
    revision: 1,
    yaml: 'graph: credential-theft\nrevision: 1\nabout: Detects reads of system shadow files, SSH keys, or Kubernetes service account tokens.\n',
  },
  {
    id: 'reverse-shell',
    name: 'reverse-shell',
    title: 'Reverse shell',
    summary: 'Detects interactive shells or network relays opening outbound TCP connections from a workload.',
    revision: 1,
    yaml: 'graph: reverse-shell\nrevision: 1\nabout: Detects interactive shells or network relays opening outbound TCP connections from a workload.\n',
  },
]

export function fixtureCatalog(): ConsoleClient['catalog'] {
  return {
    policies: () => Promise.resolve(POLICIES.map((p) => ({ ...p }))),
    graphs: () => Promise.resolve(GRAPHS.map((g) => ({ ...g }))),
  }
}
