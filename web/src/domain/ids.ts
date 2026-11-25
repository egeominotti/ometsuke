/** An ellipsis and the last 8 characters; an ID of 8 characters or fewer comes back whole. */
export function shortExecId(id: string): string {
  return id.length <= 8 ? id : `…${id.slice(-8)}`
}

/** The first 12 characters of a container ID. */
export function shortContainerId(id: string): string {
  return id.slice(0, 12)
}

/** The binary, a space and the arguments; the binary alone when there are none. */
export function commandLine(p: { binary: string; args: string }): string {
  return p.args === '' ? p.binary : `${p.binary} ${p.args}`
}

/** `6,180`, with the digits grouped the same way on every machine. */
export function count(n: number): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}
