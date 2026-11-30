import { join } from 'node:path'
import { generateReference } from './gen-api.ts'
import { generateCatalog } from './gen-catalog.ts'
import { generateDocs } from './gen-docs.ts'
import { generateSecurityTxt } from './gen-security-txt.ts'
import { generateSeoAssets } from './gen-seo.ts'
import { generateThemeAndBrand } from './gen-theme.ts'

const publicDir = join(import.meta.dirname, '../public')
const brandDir = join(import.meta.dirname, '../../brand')

generateThemeAndBrand()
generateSeoAssets(brandDir, publicDir)
generateSecurityTxt(publicDir)
const catalog = generateCatalog()
const ref = generateReference()
const docs = await generateDocs()

console.log(
  `Generated Ometsuke docs site: ${docs.docs} docs, ${catalog.policies} policies, ${catalog.packs} packs, ${catalog.graphs} graphs, ${ref.endpoints} HTTP endpoints, ${ref.mcpTools} MCP tools (${docs.searchEntries} doc search entries).`,
)
