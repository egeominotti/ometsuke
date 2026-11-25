import type { PoliciesApi, PolicyMode, PolicyRow } from '../api/pending/policies'

const row = (name: string, mode: PolicyMode, note: string): PolicyRow => ({ name, to: `/policies/${name}`, mode, note })

/** The policies of the Overview mockup (Main:32, 180-184). */
export const fixturePolicies: PoliciesApi = {
  overview: () =>
    Promise.resolve({
      clause: [' through 5 policies'],
      rows: [
        row('tmp-binary-connect', 'enforcing', '2 processes killed today'),
        row('shadow-write-guard', 'watching', 'would have blocked 3 writes'),
        row('container-exec-watch', 'watching', '1,284 entries, no actions'),
        row('etc-file-integrity', 'partial', '4 of 5 hooks attached'),
        row('dns-allowlist', 'not loaded', 'function not found in this kernel'),
      ],
    }),
}
