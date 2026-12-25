// The texts recipients read are complete in all three languages and keep their interpolations
// (ADR 0381). The server's and the console's catalogs hold every text in English and, in Russian and
// Spanish, the ones recipients read; the On-site forms' phrases are all a recipient's.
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
    required: ['email.preference_link.'],
  },
  {
    name: 'locales',
    catalogs: read((language) => `locales/${language}/translation.json`),
    required: [
      'preferences.',
      'preferenceTracking.',
      'confirmSubscription.',
      // What the pages share with the rest of the app and can show.
      'appError.',
      'accessibility.skipToMain',
      'actions.retry',
      'notifications.rateLimited',
    ],
  },
  {
    name: 'packages/analytics/src/formPhrases.ts',
    catalogs: formPhrases,
    required: [''],
  },
].flatMap(({ name, catalogs, required }) =>
  problems(catalogs, required).map((problem) => `${name}: ${problem}`),
)

if (found.length > 0) {
  process.stderr.write(`${found.join('\n')}\n`)
  process.exit(1)
}
