/* Builds the binary once for the whole run, as `e2e/main_test.go` does for the Go tests: the
   console the tests open is the one `go build` embeds, never a dev server. The path reaches the
   workers through OMETSUKE_BIN, and the fake Tetragon's (tetragontest/faketetragon) through
   OMETSUKE_FAKE_TETRAGON; the returned function removes both when the run ends. */
import { execFileSync } from 'node:child_process'
import { mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { REPO } from './paths.ts'

export default function globalSetup(): () => void {
  const dir = mkdtempSync(join(tmpdir(), 'ometsuke-e2e-bin-'))
  const bin = join(dir, 'ometsuke')
  const fake = join(dir, 'faketetragon')
  execFileSync('go', ['build', '-o', bin, './cmd/ometsuke'], { cwd: REPO, stdio: 'inherit' })
  execFileSync('go', ['build', '-o', fake, './internal/adapter/tetragon/tetragontest/faketetragon'], { cwd: REPO, stdio: 'inherit' })
  process.env.OMETSUKE_BIN = bin
  process.env.OMETSUKE_FAKE_TETRAGON = fake
  return () => rmSync(dir, { recursive: true, force: true })
}
