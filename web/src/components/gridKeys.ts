const MOVES: Readonly<Record<string, (index: number, last: number) => number>> = {
  ArrowDown: (i, last) => Math.min(i + 1, last),
  ArrowUp: (i) => Math.max(i - 1, 0),
  Home: () => 0,
  End: (_, last) => last,
}

/**
 * The one table of the keys that move the selection of a grid or a tree grid by rows: where `key`
 * takes the selection from row `index` of `last + 1`, or undefined for any other key (an own
 * property only: a key named `constructor` moves nothing).
 */
export function gridMove(key: string): ((index: number, last: number) => number) | undefined {
  return Object.hasOwn(MOVES, key) ? MOVES[key] : undefined
}
