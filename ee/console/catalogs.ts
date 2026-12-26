import en from './locales/en/edition.json' with { type: 'json' }

// The texts of the Enterprise screens, a namespace beside the core's.
export const editionTexts = {
  en: { edition: en },
  ru: async () => {
    const { default: edition } = await import('./locales/ru/edition.json')
    return { edition }
  },
  es: async () => {
    const { default: edition } = await import('./locales/es/edition.json')
    return { edition }
  },
}
