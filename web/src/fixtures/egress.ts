import { ProblemError, type ConsoleClient } from '../api/client'
import type { components } from '../api/generated/schema'
import { fixturePreview } from './egress-preview'

type S = components['schemas']
const time = (clock: string) => '2026-11-25T' + clock + 'Z'
const targets = ['backup.service', 'archive.service'].map((name, i) => ({
  name, kind: 'systemd', key: 'systemd:' + name, generation: 'fixture-generation-0' + String(i + 1),
  cgroup: '/sys/fs/cgroup/system.slice/' + name, inode: String(23042 + i), boot_id: 'fixture-boot-01', enforceable: true, limitation: '',
}))

function destination(address: string, port: number, first: string, last: string, count: number, verdict: string): S['EgressDestination'] {
  return { address, port, first: time(first), last: time(last), count, attempts: [first, last].map((at) => ({
    address, port, at: time(at), count: count / 2, revision: 'policy-4', verdict,
  })) }
}

export function fixtureEgress(): ConsoleClient['egress'] {
  const empty: S['EgressView'] = {
    data_source: 'simulated', targets, actions: [], read_only: false, revision: 'initial', policy_revision: '', rules: [],
    status: { mode: 'inactive', revision: '', ipv4: false, ipv6: false }, coverage: 'inactive',
    preview: { from: time('13:02:30'), until: time('14:02:30'), allowed: 0, outside: 0, unknown: 0, lost: 0, evicted: 0, insufficient: true, gaps: false },
    destinations: [],
  }
  const backup: S['EgressView'] = {
    ...empty, target: targets[0], actions: ['save', 'trial'], revision: 'review-4', policy_revision: 'policy-4', observed_since: time('12:48:00'),
    coverage: 'complete', status: { mode: 'observe', revision: 'policy-4', ipv4: true, ipv6: true },
    rules: [{ address: '192.0.2.12', port: 5432 }, { address: '2001:db8::18', port: 443, expires_at: '2026-11-26T08:00:00Z' }],
    destinations: [destination('192.0.2.12', 5432, '13:12:00', '13:55:00', 8, 'allowed'),
      destination('198.51.100.24', 443, '13:41:00', '13:42:00', 2, 'outside')],
  }
  const views: S['EgressView'][] = [backup, { ...structuredClone(empty), target: targets[1], actions: ['observe', 'save'] }]
  let version = 4
  return {
    read({ target, generation, from, until }) {
      const view = fixturePreview(views.find((v) => v.target?.key === target) ?? empty, from, until)
      if (generation && generation !== view.target?.generation) {
        view.read_only = true
        view.coverage = 'historical'
        view.actions = []
      }
      return Promise.resolve(view)
    },
    update(request) {
      const view = views.find((v) => v.target?.key === request.key && v.target.generation === request.generation)
      if (!view || view.revision !== request.revision) return Promise.reject(new ProblemError({ status: 409, title: 'Workload review changed.' }))
      view.revision = 'review-' + String(++version)
      if (request.action === 'save') {
        view.rules = structuredClone(request.rules ?? [])
        view.policy_revision = 'policy-' + String(version)
        view.actions = ['save', 'observe']
      } else {
        const mode = { observe: 'observe', trial: 'trial', confirm: 'enforced', restore: 'observe' }[request.action]
        view.coverage = 'complete'
        if (mode === 'trial') view.actions = ['confirm', 'restore']
        else if (mode === 'enforced') view.actions = ['save', 'restore']
        else view.actions = view.rules.length ? ['save', 'trial'] : ['save']
        view.status = { mode, ipv4: true, ipv6: true, revision: view.policy_revision, ...(mode === 'trial' && { deadline: time('14:03:30') }) }
      }
      return Promise.resolve(fixturePreview(view))
    },
  }
}
