import { createInstance } from 'i18next'
import { initReactI18next } from 'react-i18next'
import * as z from 'zod'

import { editionTexts } from '#edition/catalogs.ts'

import docs from '../internal/kernel/docslinks/links.json' with { type: 'json' }
import en from '../locales/en/translation.json' with { type: 'json' }
import { numberFormat } from './utils/intlFormats.ts'

// The interface's locale is a property of the instance (a SaaS deployment runs per country),
// fixed at startup — there is no in-app language switcher and no browser
// detection. The backend substitutes window.__APP_LOCALE__ into index.html at
// serve time (see internal/server/spa/spa.go); Vite does the same in dev. We read it
// synchronously here, so no extra request is needed at boot.
const INSTANCE_LOCALES = ['en', 'ru', 'es'] as const
export type Locale = (typeof INSTANCE_LOCALES)[number]

function isLocale(value: unknown): value is Locale {
  return INSTANCE_LOCALES.some((locale) => locale === value)
}

// The pages a recipient opens from a message are in the browser's language instead (ADR 0381). The
// catalog of a language other than English is fetched when a page first needs it, so an Instance
// loads its own alone. English is in the bundle: the fallback, and the type of every key.
const CATALOGS = {
  ru: async () => import('../locales/ru/translation.json'),
  es: async () => import('../locales/es/translation.json'),
}
type Language = 'en' | keyof typeof CATALOGS

// Zod's own words for the issues the app does not word itself.
const ZOD_LOCALES = { en: z.locales.en, ru: z.locales.ru, es: z.locales.es }

function isCatalogLanguage(value: string): value is keyof typeof CATALOGS {
  return Object.hasOwn(CATALOGS, value)
}

// Not i18next's browser detector: it reads stored choices and hands the whole tag to fallbackLng,
// where ADR 0381 takes the browser's list alone, by language.
// The first of the browser's preferred languages the app is written in, by language alone ("ru-RU"
// is Russian), and English when none is.
function browserLanguage(): Language {
  for (const tag of navigator.languages) {
    // Not Intl.Locale: it throws on a tag some browsers send (`en-US@posix`), and the page with it.
    const language = tag.toLowerCase().split('-', 1)[0] ?? ''
    if (language === 'en' || isCatalogLanguage(language)) {
      return language
    }
  }
  return 'en'
}

export function resolveLocale(): Locale {
  const injected: unknown = Reflect.get(window, '__APP_LOCALE__')
  return isLocale(injected) ? injected : 'en'
}

// The app runs on an i18next instance of its own, which components reach through the
// <I18nextProvider> in App.tsx.
const i18n = createInstance()

const REGIONAL_FORMAT_CHANGED = 'regionalFormatChanged'

// index.html ships a static lang="en" (so the a11y lint accepts a real code);
// reflect the language of the page onto <html lang>.
i18n.on('languageChanged', (language) => {
  document.documentElement.lang = language
})

void i18n.use(initReactI18next).init({
  lng: resolveLocale(),
  fallbackLng: 'en',
  // `docs` is the paths of the Docs links (src/utils/docs.ts). English is the registry itself, which
  // the Go side and the documentation site read too (ADR 0259). A locale with translated pages adds
  // its own `docs`, of those pages alone: the others fall back to the English ones.
  resources: {
    en: { translation: en, docs, ...editionTexts.en },
  },
  interpolation: {
    escapeValue: false,
  },
  // A string re-renders when the User's Regional format changes, as when the language does.
  react: { bindI18n: `languageChanged ${REGIONAL_FORMAT_CHANGED}` },
})

// Puts the strings in the language of the page being opened, the root route's job on every
// navigation: the browser's for a page a recipient opens, the Instance's for every other one.
export async function showPage({ recipient }: { recipient: boolean }): Promise<void> {
  const language = recipient ? browserLanguage() : resolveLocale()
  const fetched = isCatalogLanguage(language) && !i18n.hasResourceBundle(language, 'translation')
  if (fetched) {
    const [catalog, added] = await Promise.all([CATALOGS[language](), editionTexts[language]()])
    for (const [namespace, texts] of Object.entries({ translation: catalog.default, ...added })) {
      i18n.addResourceBundle(language, namespace, texts)
    }
  }
  // The Instance's language is the one i18next starts in, so its catalog arrives with no change of
  // language: what was rendered before it, the theme's words, hears of it only from this.
  if (fetched || i18n.language !== language) {
    await i18n.changeLanguage(language)
  }
  z.config(ZOD_LOCALES[language]())
}

// The Regional format (#1010) the numbers inside strings are written in, or undefined for the
// Instance's language. It leaves the language of the strings, and with it the plural rules, as it
// is: only the digit grouping and the decimal separator of `{{count, number}}` do (#1022).
let regionalFormat: string | undefined

// i18next (since 26) has no `interpolation.format`: a formatter is added to the service after init, and
// it replaces the built-in `number` of the same name. The options after the name
// (`{{value, number(minimumFractionDigits: 2)}}`) reach `Intl.NumberFormat` as they did.
const formatter = i18n.services.formatter
if (!formatter) {
  throw new Error('i18next has no formatter after init: the number format would not apply')
}
// The built-in builds a new Intl.NumberFormat per call; this one reuses the memoised formatter
// (`utils/intlFormats.ts`), keyed by the locale in force, so a change of Regional format is seen at once.
formatter.add(
  'number',
  (value: number, lng: string | undefined, options: Intl.NumberFormatOptions) =>
    numberFormat(regionalFormat ?? lng ?? i18n.language, options).format(value),
)

// setRegionalFormat tells the strings which Regional format their numbers follow, and re-renders
// the ones already on screen. Called by <RegionalNumbers>, the one place that reads the profile.
export function setRegionalFormat(tag: string | undefined): void {
  if (tag === regionalFormat) {
    return
  }
  regionalFormat = tag
  i18n.emit(REGIONAL_FORMAT_CHANGED)
}

// Zod's default message for a missing required value ("Invalid input: expected string,
// received undefined") is useless in a form. Whatever the rule that failed, a value is missing
// when it is absent (resource forms drop blank fields), null (a Select with nothing chosen) or
// an empty string (a trimmed text input left blank) or an empty required collection.
z.config({
  ...ZOD_LOCALES[resolveLocale()](),
  customError: (issue) =>
    issue.input === undefined ||
    issue.input === null ||
    issue.input === '' ||
    (Array.isArray(issue.input) && issue.input.length === 0)
      ? i18n.t(($) => $.validation.required)
      : undefined,
})

export { i18n }
