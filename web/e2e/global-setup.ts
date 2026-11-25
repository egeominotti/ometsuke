/* Builds the binary once for the whole run, as `e2e/main_test.go` does for the Go tests: the
   console the tests open is the one `go build` embeds, never a dev server. The path reaches the
   workers through OMETSUKE_BIN; the returned function removes the build when the run ends. */
import { execFileSync } from 'node:child_process'
import { mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { REPO } from './paths.ts'

export default function globalSetup(): () => void {
  const dir = mkdtempSync(join(tmpdir(), 'ometsuke-e2e-bin-'))
  const bin = join(dir, 'ometsuke')
  execFileSync('go', ['build', '-o', bin, './cmd/ometsuke'], { cwd: REPO, stdio: 'inherit' })
  process.env.OMETSUKE_BIN = bin
  return () => rmSync(dir, { recursive: true, force: true })
}
