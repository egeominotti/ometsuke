// Writes every generated source of the web workspace from its one source of truth.
import { generateApi } from './gen-api.ts'
import { generateIcons } from './gen-icons.ts'
import { generateSealFont } from './gen-seal-font.ts'
import { generateTokens } from './gen-tokens.ts'

generateTokens()
generateIcons()
await generateApi()
await generateSealFont()
