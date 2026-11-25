/* The shape of an entry as the contract states it (api/openapi.yaml, Entry and Process): every
   required field present with its type. The stream's data is checked against it before a screen
   reads it, so a malformed line is skipped instead of breaking a page. The values themselves (an
   unknown kind, a newer severity) pass through: the words of the interface handle them. */
import type { components } from '../generated/schema'

type Entry = components['schemas']['Entry']

type Check = (value: unknown) => boolean

const isString: Check = (v) => typeof v === 'string'
const isNumber: Check = (v) => typeof v === 'number' && Number.isFinite(v)
const isBoolean: Check = (v) => typeof v === 'boolean'
const orNull = (check: Check): Check => (v) => v === null || check(v)
const listOf = (check: Check): Check => (v) => Array.isArray(v) && v.every(check)

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/** An object with each named field present, as an own property, and of its type. */
const shaped =
  (fields: Record<string, Check>): Check =>
  (value) =>
    isRecord(value) && Object.entries(fields).every(([key, check]) => Object.hasOwn(value, key) && check(value[key]))

const isProcess = shaped({
  exec_id: isString,
  parent_exec_id: isString,
  pid: isNumber,
  uid: isNumber,
  auid: orNull(isNumber),
  binary: isString,
  args: isString,
  cwd: isString,
  container_id: isString,
  in_init_tree: isBoolean,
  started: orNull(isString),
  exited: orNull(isString),
  exit_signal: isString,
  exit_status: orNull(isNumber),
  replaced_by: orNull(isString),
})

const isEntryShape = shaped({
  id: isString,
  at: isString,
  node: isString,
  kind: isString,
  severity: isString,
  process: isProcess,
  hook: isString,
  args: listOf(isString),
  policy: isString,
  tags: listOf(isString),
  action: isString,
  gaps: listOf(isString),
  exit_signal: isString,
  exit_status: orNull(isNumber),
})

/** Whether a parsed value has the contract's shape of an entry. */
export function isEntry(value: unknown): value is Entry {
  return isEntryShape(value)
}
