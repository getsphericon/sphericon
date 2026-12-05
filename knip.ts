import type { KnipConfig } from 'knip'

const config: KnipConfig = {
  ignore: [
    'src/generated/**',
    'packages/analytics/src/generated/**',
    'packages/node/src/generated/**',
    'internal/server/assets/**',
    'internal/kernel/emaildoc/assets/**',
    // The types of a component's CSS module: TypeScript pairs `X.module.d.css.ts` with the import of
    // `X.module.css` (allowArbitraryExtensions), which knip does not follow (CODING_STANDARDS.md).
    'src/components/*.module.d.css.ts',
    // Violating and clean examples for tools/contractcopy's own tests.
    'internal/contractcopy/testdata/**',
  ],
  // The editor engine's form and modal editors outlive their last page: src/resources stays as it
  // is until the engine is removed, once every form has moved to TanStack Form (ADR 0205).
  ignoreIssues: {
    'src/resources/defineResource.tsx': ['exports', 'types'],
  },
  // Go comes from mise (.mise.toml), not from a package: mise/scripts/check-vet.ts runs it.
  ignoreBinaries: ['go'],
  ignoreDependencies: [
    '@typespec/.*',
    'npm-check-updates',
    // Run by `mise run generate:routes` (tsr generate), which knip cannot see.
    '@tanstack/router-cli',
  ],
  workspaces: {
    '.': {
      // The scripts that node runs: mise tasks, the CI workflows and the hook of .claude/settings.json.
      // The TypeSpec decorators, which `typespec/lib/main.tsp` imports.
      entry: ['i18next.config.ts', 'mise/scripts/*.ts', 'typespec/lib/decorators.ts'],
    },
    'packages/emaildoc': {
      // esbuild reads the entry and the shims; `#editor-image-extension` has only types, and
      // build.ts resolves it to the editor's internal image chunk.
      entry: ['src/entry.ts', 'src/shims.ts'],
      ignoreUnresolved: ['#editor-image-extension'],
    },
  },
}

export default config
