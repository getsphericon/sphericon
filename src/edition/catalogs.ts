// The namespaces an Edition adds to the core's texts, by language: English in the bundle, the others
// fetched when a page first needs them (src/i18n.ts). The core has none of its own to add.
export const editionTexts = {
  en: {},
  ru: async () => Promise.resolve({}),
  es: async () => Promise.resolve({}),
}
