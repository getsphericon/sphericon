// The pure part of check-translations.ts: what is wrong with a set of catalogs, each written in
// every language (ADR 0381).

export const LANGUAGES = ['en', 'ru', 'es'] as const
export type Language = (typeof LANGUAGES)[number]

// A catalog as a flat object of key to text.
export type Catalog = Record<string, string>

// contractcopy-ignore-next-line -- CLDR plural categories, which only look like values of the contract
const PLURAL_CATEGORIES = new Set(['zero', 'one', 'two', 'few', 'many', 'other'])

// The server's catalog writes a plural text as an object of its forms, the frontend's as keys that
// end in the form's name: both flatten to the frontend's.
function isPluralObject(value: object): boolean {
  const forms = Object.keys(value)
  return forms.includes('other') && forms.every((form) => PLURAL_CATEGORIES.has(form))
}

export function flatten(tree: unknown, prefix = ''): Catalog {
  if (typeof tree !== 'object' || tree === null) {
    throw new Error(`${prefix || 'a catalog'} is neither a text nor an object of texts`)
  }
  const flat: Catalog = {}
  for (const [key, value] of Object.entries(tree)) {
    if (typeof value === 'string') {
      flat[prefix + key] = value
    } else if (typeof value === 'object' && value !== null && isPluralObject(value)) {
      Object.assign(flat, flatten(value, `${prefix}${key}_`))
    } else {
      Object.assign(flat, flatten(value, `${prefix}${key}.`))
    }
  }
  return flat
}

// What a text is filled with: `{{count, number}}` of the frontend, `{{.Name}}` of the server.
function placeholders(text: string): string {
  const names = [...text.matchAll(/\{\{\s*\.?(\w+)/g)].map((match) => match[1])
  return [...new Set(names)].toSorted((a, b) => (a ?? '').localeCompare(b ?? '')).join(', ')
}

const PLURAL = /_(zero|one|two|few|many|other)$/

// The keys a language writes a text under: the key itself, or one per plural form of the language.
function formsOf(text: string, plural: boolean, language: Language): string[] {
  if (!plural) {
    return [text]
  }
  const { pluralCategories } = new Intl.PluralRules(language).resolvedOptions()
  return pluralCategories.map((category) => `${text}_${category}`)
}

// The problems of the catalogs: every text English has is complete in every language and filled
// with what the English one is, and no language has a key English does not.
export function problems(catalogs: Record<Language, Catalog>): string[] {
  const texts = new Map<string, boolean>()
  for (const key of Object.keys(catalogs.en)) {
    const stem = key.replace(PLURAL, '')
    // A key that only ends like a form (`too_many`) is no plural: a plural has its `_other`.
    const plural = stem !== key && catalogs.en[`${stem}_other`] !== undefined
    texts.set(plural ? stem : key, plural)
  }
  const missing = [...texts].flatMap(([text, plural]) => {
    const source = catalogs.en[plural ? `${text}_other` : text] ?? ''
    return LANGUAGES.flatMap((language) =>
      formsOf(text, plural, language).flatMap((key) => {
        const translated = catalogs[language][key]
        if (translated === undefined || translated === '') {
          return [`${language} lacks ${key}`]
        }
        // A plural form may write its number out ("one message").
        const wanted = placeholders(source)
        const found = placeholders(translated)
        if (found !== wanted && !(plural && key.endsWith('_one'))) {
          return [`${language} fills ${key} with [${found}], English with [${wanted}]`]
        }
        return []
      }),
    )
  })
  const extra = LANGUAGES.flatMap((language) => {
    const known = new Set([...texts].flatMap(([text, plural]) => formsOf(text, plural, language)))
    return Object.keys(catalogs[language])
      .filter((key) => !known.has(key))
      .map((key) => `${language} has ${key}, which English does not`)
  })
  // Extraction writes a key nobody gave a text as the key itself, which a screen would show.
  const unwritten = LANGUAGES.flatMap((language) =>
    Object.entries(catalogs[language])
      .filter(([key, value]) => key === value)
      .map(([key]) => `${language} writes ${key} as its own key`),
  )
  return [...missing, ...extra, ...unwritten]
}
