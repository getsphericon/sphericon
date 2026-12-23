import { numberFormat } from './intlFormats.ts'

// Every ISO 4217 currency Intl knows.
export const CURRENCIES = Intl.supportedValuesOf('currency')

// The decimal places of the minor unit of an ISO 4217 currency (2 for USD, 0 for JPY, 3 for KWD).
// They come from Intl, so no table of exponents is kept here.
export function minorUnitDigits(currency: string, locale: string): number {
  return (
    numberFormat(locale, { style: 'currency', currency }).resolvedOptions().maximumFractionDigits ??
    2
  )
}

// An integer amount in the minor unit of an ISO 4217 currency as a currency string in the locale.
export function formatMoney(minorUnits: number, currency: string, locale: string): string {
  return numberFormat(locale, { style: 'currency', currency }).format(
    minorUnits / 10 ** minorUnitDigits(currency, locale),
  )
}

// An amount typed in the units of a currency (500 for 500.00 USD) as a whole number of its minor unit.
export function toMinorUnits(major: number, currency: string, locale: string): number {
  return Math.round(major * 10 ** minorUnitDigits(currency, locale))
}

// An amount in the minor unit of a currency as the figure typed in its units.
export function toMajorUnits(minorUnits: number, currency: string, locale: string): number {
  return minorUnits / 10 ** minorUnitDigits(currency, locale)
}
