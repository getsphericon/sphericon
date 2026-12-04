import { expect, test } from 'vitest'

import { formatNumber, numberSeparators } from './number.ts'
import { REGIONAL_FORMATS } from './regionalFormats.ts'

// 1 234 567.5 as each grouping style writes it, with a locale's thousand (t) and decimal (d)
// separators.
const TYPED = {
  thousand: (t: string, d: string) => `1${t}234${t}567${d}5`,
  lakh: (t: string, d: string) => `12${t}34${t}567${d}5`,
}

// The browser's own locale data decides the separators (Chromium writes de-CH with an ASCII
// apostrophe, Node with a typographic one), so an input is checked against the number the pages
// show, whatever the data says.
test('an input writes a number as the pages show it, in every Regional format', () => {
  for (const locale of REGIONAL_FORMATS) {
    const {
      decimalSeparator: d,
      thousandSeparator: t,
      thousandsGroupStyle,
    } = numberSeparators(locale)
    const typed = TYPED[thousandsGroupStyle](t, d)
    expect({ locale, typed }).toEqual({ locale, typed: formatNumber(1_234_567.5, locale) })
  }
})
