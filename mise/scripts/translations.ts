// The pure part of check-translations.ts: what is wrong with a set of catalogs of the texts
// recipients read (ADR 0381).

export const LANGUAGES = ['en', 'ru', 'es'] as const
export type Language = (typeof LANGUAGES)[number]

// A catalog as a flat object of key to text.
export type Catalog = Record<string, string>

export function flatten(tree: unknown, prefix = ''): Catalog {
  if (typeof tree !== 'object' || tree === null) {
    throw new Error(`${prefix || 'a catalog'} is neither a text nor an object of texts`)
  }
  const flat: Catalog = {}
  for (const [key, value] of Object.entries(tree)) {
    if (typeof value === 'string') {
      flat[prefix + key] = value
    } else {
      Object.assign(flat, flatten(value, `${prefix}${key}.`))
    }
  }
  return flat
}

// What a text is filled with: `{{count, number}}` of the console, `{{.Name}}` of the server.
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

// The problems of the catalogs. A text recipients read is one under a prefix of `required`, or one a
// language other than English has: each is complete in every language, and filled with what the
// English one is.
export function problems(
  catalogs: Record<Language, Catalog>,
  required: readonly string[],
): string[] {
  const texts = new Map<string, boolean>()
  for (const language of LANGUAGES) {
    for (const key of Object.keys(catalogs[language])) {
      if (language !== 'en' || required.some((prefix) => key.startsWith(prefix))) {
        const plural = PLURAL.test(key)
        texts.set(plural ? key.replace(PLURAL, '') : key, plural)
      }
    }
  }
  return [...texts].flatMap(([text, plural]) => {
    const source = catalogs.en[plural ? `${text}_other` : text]
    if (source === undefined) {
      return [`en lacks ${text}`]
    }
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
}
