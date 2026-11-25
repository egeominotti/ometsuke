import { join } from 'node:path'

/** The repository's root, where `go build` runs. */
export const REPO = join(import.meta.dirname, '../..')

/** The recorded Tetragon events the tests replay (`testdata/recordings/README.md`). */
export const RECORDINGS = join(REPO, 'testdata/recordings')

/** The designed story: an attack in the container checkout-api, 11 events. */
export const CHECKOUT = join(RECORDINGS, 'checkout-attack.jsonl')

/** Real events of Tetragon v1.8.0 on the lab VM: the container lab-scenario, 53 events. */
export const LAB = join(RECORDINGS, 'lab-docker-exec.jsonl')

/** The lab's scrape of Tetragon v1.8.0's metrics, which the fake Tetragon serves. */
export const METRICS_CAPTURE = join(REPO, 'internal/adapter/metrics/testdata/metrics-v1.8.0.txt')
