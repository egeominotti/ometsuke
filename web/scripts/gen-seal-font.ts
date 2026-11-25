import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import subsetFont from 'subset-font'

// The seven characters of the seals: 見 watch, 判 judgment, 令 order, 録 record, 機 machine,
// 可 approve, 否 refuse.
const SEAL_TEXT = '見判令録機可否'
const source = join(
  import.meta.dirname,
  '../node_modules/@fontsource/noto-sans-jp/files/noto-sans-jp-japanese-500-normal.woff2',
)
const out = join(import.meta.dirname, '../src/theme/generated')

export async function generateSealFont(): Promise<void> {
  const subset = await subsetFont(readFileSync(source), SEAL_TEXT, { targetFormat: 'woff2' })
  mkdirSync(out, { recursive: true })
  writeFileSync(join(out, 'seal-glyphs.woff2'), subset)
}
