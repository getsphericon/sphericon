import { defineConfig } from 'oxfmt'

export default defineConfig({
  printWidth: 100,
  singleQuote: true,
  jsxSingleQuote: false,
  semi: false,
  trailingComma: 'all',
  sortImports: {},
  sortPackageJson: true,
  ignorePatterns: [
    'dist',
    'CHANGELOG.md',
    'docs/configuration.md',
    'libs/email-editor/editor/src/generated',
    'src/generated',
    'src/edition/routeTree.gen.ts',
    'internal/contractcopy/testdata',
    'types/resources.d.ts',
    'packages/*/src/generated',
    'packages/*/dist',
    // Written by TypeDoc (mise run generate:sdkdoc).
    'packages/analytics/api.typedoc.json',
    'internal/server/assets',
    // Written by the golden test of the render (go test -update), byte for byte.
    'libs/email-editor/emailblocksrender/testdata/golden.html',
    // Written by the recorder of the recorded Telegram tests (mise run record:telegram).
    'internal/infra/messaging/telegram/testdata/recorded',
    // Matomo's lists, kept as published (their README.md names the commit).
    'internal/domain/contacts/stateless/visitsource/lists/*.yml',
    'charts/*/templates',
    'gen',
    'ent',
    'pnpm-lock.yaml',
    '.mise/locks',
    '.agents',
    '.claude',
    '.worktrees',
    '.cache',
    '.vitest',
    'tmp',
  ],
})
