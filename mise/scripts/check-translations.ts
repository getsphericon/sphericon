// Every text of the app is complete in all three languages and keeps its interpolations (ADR 0381):
// the server's catalog, the console's and the On-site forms' phrases.
import { readFileSync } from 'node:fs'

import { formPhrases } from '../../packages/analytics/src/formPhrases.ts'
import { flatten, LANGUAGES, problems } from './translations.ts'
import type { Catalog, Language } from './translations.ts'

function read(path: (language: Language) => string): Record<Language, Catalog> {
  const [en, ru, es] = LANGUAGES.map((language) =>
    flatten(JSON.parse(readFileSync(path(language), 'utf8'))),
  )
  return { en: en ?? {}, ru: ru ?? {}, es: es ?? {} }
}

const found = [
  {
    name: 'internal/kernel/i18n/locales',
    catalogs: read((language) => `internal/kernel/i18n/locales/${language}.json`),
  },
  { name: 'locales', catalogs: read((language) => `locales/${language}/translation.json`) },
  {
    name: 'ee/console/locales',
    catalogs: read((language) => `ee/console/locales/${language}/edition.json`),
  },
  { name: 'packages/analytics/src/formPhrases.ts', catalogs: formPhrases },
].flatMap(({ name, catalogs }) => problems(catalogs).map((problem) => `${name}: ${problem}`))

if (found.length > 0) {
  process.stderr.write(`${found.join('\n')}\n`)
  process.exit(1)
}
