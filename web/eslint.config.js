import { fileURLToPath } from 'node:url'
import js from '@eslint/js'
import boundaries from 'eslint-plugin-boundaries'
import jsxA11y from 'eslint-plugin-jsx-a11y'
import reactHooks from 'eslint-plugin-react-hooks'
import globals from 'globals'
import tseslint from 'typescript-eslint'

// One element per folder of src; two files are classified on their own.
const elements = ['domain', 'theme', 'api', 'components', 'features', 'app', 'fixtures', 'test'].map((type) => ({
  type,
  pattern: `src/${type}`,
}))
const files = [
  { pattern: 'src/app/main.tsx', category: 'main' },
  { pattern: 'src/api/generated/schema.d.ts', category: 'api-schema' },
  { pattern: '**/*.test.{ts,tsx}', category: 'test' },
]

// Imports point inward: each element lists what it may import.
const inward = {
  domain: [],
  theme: [],
  api: ['domain'],
  components: ['domain', 'theme'],
  features: ['api', 'components', 'domain'],
  app: ['api', 'components', 'domain', 'features', 'theme'],
  fixtures: ['api', 'domain'],
  // The helpers of the tests (src/test) may use any part; they are not shipped.
  test: ['domain', 'theme', 'api', 'components', 'features', 'app', 'fixtures'],
}

const policies = [
  ...Object.entries(inward).map(([from, to]) => ({
    from: { element: { type: from } },
    allow: { to: { element: { type: [from, ...to] } } },
  })),
  // The domain may name the generated wire types, as types only.
  {
    from: { element: { type: 'domain' } },
    allow: { to: { file: { categories: 'api-schema' } }, dependency: { kind: 'type' } },
  },
  // Only the entry point imports the fixtures, and tests, which are not shipped.
  { from: { file: { categories: 'main' } }, allow: { to: { element: { type: 'fixtures' } } } },
  { from: { file: { categories: 'test' } }, allow: { to: { element: { type: ['fixtures', 'test'] } } } },
]

export default tseslint.config(
  {
    ignores: ['**/generated/**', '**/dist/**', 'dist-fixtures', 'test-results', 'playwright-report', 'node_modules'],
  },
  js.configs.recommended,
  tseslint.configs.recommendedTypeChecked,
  reactHooks.configs.flat.recommended,
  jsxA11y.flatConfigs.recommended,
  {
    languageOptions: {
      globals: { ...globals.browser, ...globals.node },
      parserOptions: { projectService: true, tsconfigRootDir: import.meta.dirname },
    },
    rules: {
      'max-lines': ['error', { max: 300, skipBlankLines: false, skipComments: false }],
      'no-restricted-syntax': [
        'error',
        {
          selector: "JSXAttribute[name.name='dangerouslySetInnerHTML']",
          message: 'Event text is data: render it as text',
        },
      ],
    },
  },
  {
    files: ['**/*.js'],
    extends: [tseslint.configs.disableTypeChecked],
  },
  {
    files: ['src/**/*.{ts,tsx}'],
    plugins: { boundaries },
    settings: {
      'boundaries/elements': elements,
      'boundaries/files': files,
      'import/resolver': { [fileURLToPath(new URL('eslint-resolver.js', import.meta.url))]: {} },
    },
    rules: {
      'boundaries/dependencies': ['error', { default: 'disallow', policies }],
    },
  },
)
