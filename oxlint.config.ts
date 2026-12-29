import { defineConfig } from 'oxlint'

export default defineConfig({
  plugins: [
    'eslint',
    'typescript',
    'unicorn',
    'oxc',
    'react',
    'react-perf',
    'import',
    'jsdoc',
    'jsx-a11y',
    'node',
    'promise',
    'vitest',
    'jest',
    'nextjs',
    'vue',
  ],
  // ESLint plugins oxlint has no native rules for, through its ESLint-compatible plugin API: TanStack's
  // own for Query (keys, property order, queryOptions) and Router (the order inference depends on),
  // and eslint-plugin-regexp for the patterns that backtrack without bound (ReDoS).
  jsPlugins: [
    '@tanstack/eslint-plugin-query',
    '@tanstack/eslint-plugin-router',
    'eslint-plugin-regexp',
  ],
  categories: {
    correctness: 'error',
    suspicious: 'error',
  },
  options: {
    typeAware: true,
    // A line that opts out of a rule (CODING_STANDARDS.md) and no longer needs to fails.
    reportUnusedDisableDirectives: 'error',
  },
  env: {
    browser: true,
    es2026: true,
  },
  // Mantine's Anchor renders an <a>: jsx-no-target-blank checks it too.
  settings: { react: { linkComponents: ['Anchor'] } },
  rules: {
    // A data grid's column renders its cells with a function in its definition (`cell`, `header`,
    // `footer`), as TanStack Table documents; React Compiler keeps the columns, and with them each
    // function, the same between renders.
    'react/no-unstable-nested-components': ['error', { allowAsProps: true }],
    'typescript/no-explicit-any': 'error',
    'typescript/no-restricted-types': 'error',
    'typescript/no-misused-promises': 'error',
    // What calls or reads a member of an any, which a library's types let through no-explicit-any,
    // is unchecked. An any given a type where it comes in is not: no-unsafe-assignment and its like,
    // which refuse that too, stay off.
    'typescript/no-unsafe-call': 'error',
    'typescript/no-unsafe-member-access': 'error',
    'typescript/no-unsafe-function-type': 'error',
    'typescript/no-mixed-enums': 'error',
    'typescript/restrict-plus-operands': 'error',
    'typescript/ban-ts-comment': 'error',
    'typescript/use-unknown-in-catch-callback-variable': 'error',
    'typescript/prefer-promise-reject-errors': 'error',
    // A promise returned from a try without await skips its catch.
    'typescript/return-await': 'error',
    // Test files of the analytics package name the type of a module they import dynamically.
    'typescript/consistent-type-imports': ['error', { disallowTypeAnnotations: false }],
    'eslint/array-callback-return': 'error',
    'eslint/no-self-compare': 'error',
    'eslint/no-constructor-return': 'error',
    'eslint/no-fallthrough': 'error',
    'eslint/default-case-last': 'error',
    'eslint/no-loop-func': 'error',
    'eslint/no-new-func': 'error',
    'eslint/guard-for-in': 'error',
    'eslint/no-var': 'error',
    'eslint/prefer-const': 'error',
    'import/no-mutable-exports': 'error',
    'oxc/no-accumulating-spread': 'error',
    'unicorn/no-abusive-eslint-disable': 'error',
    'unicorn/prefer-node-protocol': 'error',
    'unicorn/prefer-array-some': 'error',
    'unicorn/prefer-array-find': 'error',
    'unicorn/prefer-array-flat-map': 'error',
    'unicorn/prefer-at': 'error',
    'unicorn/prefer-string-replace-all': 'error',
    'unicorn/throw-new-error': 'error',
    'jsx-a11y/anchor-ambiguous-text': 'error',
    'vitest/no-identical-title': 'error',
    'vitest/no-test-return-statement': 'error',
    'typescript/no-deprecated': 'error',
    'typescript/only-throw-error': [
      'error',
      {
        allow: [
          {
            from: 'package',
            package: '@tanstack/router-core',
            name: ['Redirect', 'NotFoundError'],
          },
        ],
      },
    ],
    'typescript/require-await': 'error',
    'typescript/prefer-nullish-coalescing': [
      'error',
      { ignorePrimitives: { string: true, boolean: true, number: true } },
    ],
    'typescript/prefer-optional-chain': 'error',
    'typescript/no-unnecessary-condition': 'error',
    'typescript/strict-void-return': 'error',
    'typescript/no-invalid-void-type': 'error',
    'typescript/no-import-type-side-effects': 'error',
    'typescript/consistent-type-definitions': 'error',
    'import/consistent-type-specifier-style': 'error',
    'import/no-cycle': 'error',
    'react/only-export-components': 'error',
    'unicorn/no-array-reduce': 'error',
    'unicorn/no-array-for-each': 'error',
    'eslint/complexity': 'error',
    'eslint/no-empty-function': 'error',
    'react/jsx-filename-extension': ['error', { extensions: ['.tsx'] }],
    'eslint/eqeqeq': 'error',
    'eslint/no-eq-null': 'error',
    'eslint/curly': 'error',
    'eslint/no-nested-ternary': 'error',
    'eslint/no-else-return': 'error',
    'eslint/no-lonely-if': 'error',
    'eslint/no-unneeded-ternary': 'error',
    'eslint/no-param-reassign': 'error',
    'eslint/no-shadow': 'error',
    'eslint/no-console': 'error',
    'eslint/no-alert': 'error',
    'eslint/no-implicit-coercion': 'error',
    'eslint/max-depth': 'error',
    'eslint/no-sequences': 'error',
    'react/self-closing-comp': 'error',
    'react/jsx-boolean-value': 'error',
    'typescript/switch-exhaustiveness-check': 'error',
    'typescript/no-floating-promises': 'error',
    'typescript/no-unnecessary-type-assertion': 'error',
    'typescript/consistent-type-assertions': 'error',
    'import/no-duplicates': 'error',
    'jsx-a11y/no-autofocus': 'error',
    'eslint/object-shorthand': 'error',
    'eslint/no-promise-executor-return': 'error',
    'eslint/no-use-before-define': ['error', { functions: false }],
    'react/display-name': 'error',
    'react/button-has-type': 'error',
    'react/jsx-no-useless-fragment': 'error',
    'react/no-object-type-as-default-prop': 'error',
    'unicorn/explicit-length-check': 'error',
    'unicorn/prefer-set-has': 'error',
    'unicorn/prefer-query-selector': 'error',
    'unicorn/prefer-dom-node-append': 'error',
    'unicorn/no-array-callback-reference': 'error',
    'unicorn/no-unnecessary-array-splice-count': 'error',
    'typescript/promise-function-async': 'error',
    'import/unambiguous': 'error',
    'unicorn/no-await-expression-member': 'error',
    'unicorn/prefer-spread': 'error',
    'typescript/prefer-readonly': 'error',
    'typescript/no-non-null-assertion': 'error',
    'eslint/no-await-in-loop': 'error',
    'eslint/max-params': 'error',
    'eslint/no-multi-assign': 'error',
    // The only disabled rule: tsconfig uses jsx "react-jsx" (automatic runtime), where
    // importing React in scope is unnecessary; oxlint has no option to detect this.
    'react/react-in-jsx-scope': 'off',
    'eslint/no-underscore-dangle': ['error', { allow: ['_spq'] }],
    'import/no-unassigned-import': ['error', { allow: ['**/*.css', '**/i18n.ts'] }],
    'react/forbid-dom-props': ['error', { forbid: ['style', 'className'] }],
    // A component is styled through Mantine props. A third-party component that takes none gets a
    // class from a CSS module next to the one component that renders it (CODING_STANDARDS.md):
    // the message editor's BlockNote view, and the Telegram text editor's Tiptap view.
    'react/forbid-component-props': [
      'error',
      {
        forbid: [
          'style',
          // A look is the theme's (src/theme.tsx), never one screen's.
          'styles',
          {
            propName: 'className',
            allowedFor: ['BlockNoteView', 'RichTextEditor'],
          },
        ],
      },
    ],
    'react/forbid-elements': ['error', { forbid: ['style'] }],
    'react/no-danger': 'error',
    'react/no-clone-element': 'error',
    'react/no-react-children': 'error',
    'react/no-deriving-state-in-effects': 'error',
    'react/prefer-function-component': 'error',
    'react/jsx-no-target-blank': 'error',
    'react/checked-requires-onchange-or-readonly': 'error',
    // Children keep their braces: a literal in braces is how text passes jsx-no-literals.
    'react/jsx-curly-brace-presence': [
      'error',
      { props: 'never', children: 'ignore', propElementValues: 'always' },
    ],
    'react/jsx-fragments': 'error',
    'react/jsx-pascal-case': 'error',
    // React Compiler (vite.config.ts) skips what these flag: they keep every component compiled.
    'react/todo': 'error',
    'react/syntax': 'error',
    'react/unsupported-syntax': 'error',
    'react/invariant': 'error',
    'react/rule-suppression': 'error',
    '@tanstack/query/exhaustive-deps': 'error',
    '@tanstack/query/stable-query-client': 'error',
    '@tanstack/query/no-rest-destructuring': 'error',
    '@tanstack/query/no-unstable-deps': 'error',
    '@tanstack/query/infinite-query-property-order': 'error',
    '@tanstack/query/no-void-query-fn': 'error',
    '@tanstack/query/mutation-property-order': 'error',
    '@tanstack/query/prefer-query-options': 'error',
    '@tanstack/router/create-route-property-order': 'error',
    '@tanstack/router/route-param-names': 'error',
    'regexp/no-super-linear-backtracking': 'error',
    'regexp/no-super-linear-move': 'error',
    'vitest/no-duplicate-hooks': 'error',
    'react/no-array-index-key': 'error',
    'eslint/no-restricted-imports': [
      'error',
      {
        paths: [
          {
            name: '@mantine/notifications',
            importNames: ['notifications', 'notificationsStore'],
            message:
              "Toasts live in the NotificationsProvider's own store: call `useNotify()` (src/hooks/useNotify.ts).",
          },
          {
            name: '@mantine/data-grid',
            importNames: ['useDataGrid'],
            message:
              'A table is `DataTable` (src/components/DataTable.tsx), which declares what a click on its rows does.',
          },
          {
            name: '@mantine/core',
            importNames: ['PasswordInput'],
            message:
              'A password input is `PasswordField` (src/components/PasswordField.tsx): it marks a refused password aria-invalid.',
          },
        ],
        patterns: [
          {
            // A component's own CSS module is the one exception (CODING_STANDARDS.md).
            group: [
              './*.css',
              '../*.css',
              '**/*.module.*',
              '!./*.module.css',
              '**/*.scss',
              '**/*.sass',
              '**/*.less',
            ],
            message: 'No custom CSS: style through Mantine props, theme and components.',
          },
          {
            group: ['styled-components', '@emotion/*', '@mantine/emotion'],
            message: 'No custom CSS: style through Mantine props, theme and components.',
          },
        ],
      },
    ],
  },
  overrides: [
    {
      files: ['src/**', 'libs/email-editor/editor/**'],
      rules: { 'typescript/consistent-type-assertions': ['error', { assertionStyle: 'never' }] },
    },
    {
      files: ['libs/**', 'src/**', 'packages/**', 'demo/**'],
      rules: { 'react-hooks/rules-of-hooks': 'error' },
    },
    // Application code has named exports and reads its settings through the config module; the tool
    // configs at the repo root (vite, knip, oxlint, ...) must default-export and read process.env.
    {
      files: ['libs/**', 'src/**', 'packages/*/src/**', 'demo/*/src/**'],
      rules: { 'import/no-default-export': 'error', 'node/no-process-env': 'error' },
    },
    // Text shown to a person comes from the catalog; the punctuation joining translated pieces is not text.
    {
      files: ['libs/**', 'src/**'],
      rules: { 'react/jsx-no-literals': ['error', { allowedStrings: [':', '(', ')'] }] },
    },
    // These assert on the OpenAPI document the emitter returns, whose types leave its members any: a
    // wrong member fails the assertion.
    {
      files: ['typespec/lib/*.test.ts'],
      rules: { 'typescript/no-unsafe-member-access': 'off' },
    },
    // A declaration of a package's types replaces them only from a file with no import or export.
    {
      files: ['types/dagre.d.ts'],
      rules: { 'import/unambiguous': 'off' },
    },
    // The files that wrap a restricted import: Mantine's PasswordInput and the data grid's store.
    {
      files: ['src/components/PasswordField.tsx', 'src/components/DataTable.tsx'],
      rules: { 'eslint/no-restricted-imports': 'off' },
    },
  ],
  ignorePatterns: [
    'dist',
    'libs/email-editor/editor/src/generated',
    'src/generated',
    'src/edition/routeTree.gen.ts',
    'internal/contractcopy/testdata',
    'types/resources.d.ts',
    'packages/*/src/generated',
    'packages/*/dist',
    'internal/server/assets',
    'gen',
    'ent',
    '.agents',
    '.claude',
    '.worktrees',
    '.cache',
    // vacuum's custom functions: plain scripts that vacuum's JavaScript engine runs, not modules.
    'vacuum-functions',
    '.vitest',
    'tmp',
  ],
})
