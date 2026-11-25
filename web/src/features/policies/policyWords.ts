/** The block of a standing: the overview's block calls `partly attached` `partial` (pre-flight P29). */
export function blockStanding(standing: string): string {
  return standing === 'partly attached' ? 'partial' : standing
}

/** Where a policy is read; its name is the API's, so it is encoded. */
export function policyPath(name: string): string {
  return `/policies/${encodeURIComponent(name)}`
}
