import { defineConfig } from 'i18next-cli'

// The texts of the Enterprise screens. The core's, which they read as the `translation` namespace, are
// kept by i18next.config.ts at the root.
export default defineConfig({
  locales: ['en', 'ru', 'es'],
  extract: {
    input: ['ee/console/**/*.{ts,tsx}'],
    output: 'ee/console/locales/{{language}}/{{namespace}}.json',
    defaultNS: 'edition',
    ignoreNamespaces: ['translation'],
    keySeparator: '.',
    // Keys looked up by a value from the API, as in the root's config.
    preservePatterns: [
      'edition:workspace.abuse.metrics.*',
      'edition:workspace.actors.*',
      'edition:workspaces.reasons.*',
      'edition:workspaces.review.*',
    ],
  },
})
