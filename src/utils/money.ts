import { numberFormat } from './intlFormats.ts'

// Every ISO 4217 currency Intl knows.
export const CURRENCIES = Intl.supportedValuesOf('currency')

// isNumeric tells a string Intl reads as a number, which every amount of the API is.
function isNumeric(text: string): text is Intl.StringNumericLiteral {
  return !Number.isNaN(Number(text))
}

// An amount in the main unit of an ISO 4217 currency as a currency string in the locale. An exact
// amount is the decimal string the API answers with, which Intl formats without a binary float; an
// average is a number (ADR 0405).
export function formatMoney(amount: string | number, currency: string, locale: string): string {
  return numberFormat(locale, { style: 'currency', currency }).format(
    typeof amount === 'number' || isNumeric(amount) ? amount : Number.NaN,
  )
}
