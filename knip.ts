import type { KnipConfig } from 'knip'

const config: KnipConfig = {
  ignore: [
    'libs/email-editor/editor/src/generated/**',
    'src/generated/**',
    'ee/console/generated/**',
    'packages/analytics/src/generated/**',
    'internal/server/assets/**',
    // The types of a component's CSS module: TypeScript pairs `X.module.d.css.ts` with the import of
    // `X.module.css` (allowArbitraryExtensions), which knip does not follow (CODING_STANDARDS.md).
    'src/components/*.module.d.css.ts',
    'libs/email-editor/editor/*.module.d.css.ts',
    // Violating and clean examples for tools/contractcopy's own tests.
    'internal/contractcopy/testdata/**',
    // vacuum's custom functions (check:openapi): plain scripts that vacuum's own engine runs.
    'vacuum-functions/**',
  ],
  // Go, ast-grep, vacuum and mise itself come from mise (.mise.toml), not from a package: mise/scripts/check-vet.ts
  // runs go, mise/scripts/check-ast-paths.ts runs ast-grep, mise/scripts/check-openapi-urls.test.ts runs
  // vacuum, mise/scripts/check-diff.ts runs mise.
  ignoreBinaries: ['go', 'ast-grep', 'vacuum', 'mise'],
  ignoreDependencies: [
    '@typespec/.*',
    'npm-check-updates',
    // Run by `mise run generate:routes` (tsr generate), which knip cannot see.
    '@tanstack/router-cli',
    // Run by `mise run generate:sdkdoc` in packages/analytics, which knip cannot see.
    'typedoc',
  ],
  workspaces: {
    '.': {
      // The scripts that node runs: mise tasks, the CI workflows and the hook of .claude/settings.json.
      // The TypeSpec decorators, which `typespec/lib/main.tsp` imports, and the enum copy check that
      // `mise run check:copies` runs.
      entry: [
        'i18next.config.ts',
        // What a build of the Enterprise screens takes in place of src/edition/ (`#edition/`).
        'ee/console/{console.ts,catalogs.ts,routeTree.gen.ts,vite.config.ts,i18next.config.ts}',
        'ee/console/routes/**',
        'ee/console/*.test.{ts,tsx}',
        'mise/scripts/*.ts',
        'typespec/lib/decorators.ts',
        'typespec/lib/check-enum-copies.ts',
        'typespec/lib/check-surface-boundaries.ts',
      ],
    },
  },
}

export default config
