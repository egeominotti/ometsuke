import type { ConsoleClient } from '../api/client'
import type { components } from '../api/generated/schema'

type S = components['schemas']

const INITIAL_NODES: S['FleetNode'][] = [
  {
    id: 'lab-vm-01',
    hostname: 'lab-vm-01.internal',
    cluster: 'prod-eu-1',
    labels: { role: 'worker', zone: 'eu-west-1a' },
    tetragon_version: 'v1.8.0',
    kernel_version: '6.12.118+deb13-amd64',
    capabilities: ['sigkill', 'lsm', 'multi-kprobe'],
    loss_count: 0,
    last_seen: '2026-11-25T14:02:18Z',
    status: 'online',
  },
  {
    id: 'worker-02',
    hostname: 'worker-02.internal',
    cluster: 'prod-eu-1',
    labels: { role: 'worker', zone: 'eu-west-1b' },
    tetragon_version: 'v1.8.0',
    kernel_version: '6.12.118+deb13-amd64',
    capabilities: ['sigkill', 'lsm'],
    loss_count: 14,
    last_seen: '2026-11-25T14:02:05Z',
    status: 'degraded',
  },
]

const INITIAL_POLICIES: S['FleetDesiredPolicy'][] = [
  {
    name: 'ometsuke-credential-theft',
    node_id: '',
    yaml: 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-credential-theft\nspec:\n  options:\n    - name: policy-mode\n      value: monitor\n',
    mode: 'monitor',
    revision: 1,
    sealed_by: 'operator',
    reason: 'Cluster baseline credential-file watch',
    updated: '2026-11-25T13:40:00Z',
  },
]

export function fixtureFleet(): ConsoleClient['fleet'] {
  const nodes = INITIAL_NODES.map((n) => ({ ...n, labels: { ...n.labels }, capabilities: [...n.capabilities] }))
  const policies = INITIAL_POLICIES.map((p) => ({ ...p }))
  return {
    listNodes: () => Promise.resolve(nodes.map((n) => ({ ...n }))),
    node: (id) => {
      const found = nodes.find((n) => n.id === id)
      return found ? Promise.resolve({ ...found }) : Promise.reject(new Error(`Node ${id} not found`))
    },
    policies: (id) => Promise.resolve(policies.filter((p) => p.node_id === '' || id === 'all' || p.node_id === id)),
    assignPolicy: (id, body) => {
      const target = id === 'all' ? '' : id
      const existing = policies.find((p) => p.name === body.name && p.node_id === target)
      const saved: S['FleetDesiredPolicy'] = {
        name: body.name,
        node_id: target,
        yaml: body.yaml,
        mode: body.mode,
        revision: (existing?.revision ?? 0) + 1,
        sealed_by: 'operator',
        reason: body.reason,
        updated: '2026-11-25T14:02:30Z',
      }
      if (existing) Object.assign(existing, saved)
      else policies.push(saved)
      return Promise.resolve({ ...saved })
    },
  }
}
