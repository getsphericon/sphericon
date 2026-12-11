import { numberFormat } from './intlFormats.ts'

// An integer amount in the minor unit of an ISO 4217 currency as a currency string in the locale.
// The currency's own number of decimal places comes from Intl (JPY has none, KWD three), so no
// table of exponents is kept here.
export function formatMoney(minorUnits: number, currency: string, locale: string): string {
  const format = numberFormat(locale, { style: 'currency', currency })
  const exponent = format.resolvedOptions().maximumFractionDigits ?? 2
  return format.format(minorUnits / 10 ** exponent)
}

// The decimal places of the minor unit of an ISO 4217 currency (2 for USD, 0 for JPY, 3 for KWD),
// from Intl as formatMoney reads them.
export function minorUnitDigits(currency: string, locale: string): number {
  return (
    numberFormat(locale, { style: 'currency', currency }).resolvedOptions().maximumFractionDigits ??
    2
  )
}
