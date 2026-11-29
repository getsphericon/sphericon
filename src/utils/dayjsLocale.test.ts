import dayjs from 'dayjs'
import { expect, test } from 'vitest'

import {
  DAYJS_LOCALE_NAMES,
  dayjsLocaleName,
  firstDayOfWeek,
  loadDayjsLocale,
} from './dayjsLocale.ts'

test('a Regional format reads its dates from its own dayjs locale, else its language’s, else English', () => {
  expect(dayjsLocaleName(undefined)).toBe('en')
  expect(dayjsLocaleName('en-GB')).toBe('en-gb')
  expect(dayjsLocaleName('pt-BR')).toBe('pt-br')
  expect(dayjsLocaleName('de-DE')).toBe('de')
  expect(dayjsLocaleName('es-AR')).toBe('es')
  expect(dayjsLocaleName('xx-YY')).toBe('en')
})

// Each locale has its own loader, and each must really deliver data (a missing optimizeDeps entry
// in vite.config.ts or a wrong file name fails here, not in front of a User).
test('every offered dayjs locale loads its data, and English or an unknown one needs none', async () => {
  await loadDayjsLocale('en')
  await loadDayjsLocale('unknown')
  await Promise.all(DAYJS_LOCALE_NAMES.map(async (name) => loadDayjsLocale(name)))

  const missing = DAYJS_LOCALE_NAMES.filter((name) => dayjs.Ls[name] === undefined)
  expect(missing).toEqual([])
  expect(dayjs.Ls['unknown']).toBeUndefined()
})

test('the calendar starts on the day the locale says', () => {
  expect(firstDayOfWeek(undefined)).toBeUndefined()
  expect(firstDayOfWeek('en-US')).toBe(0)
  expect(firstDayOfWeek('de-DE')).toBe(1)
  expect(firstDayOfWeek('ar-EG')).toBe(6)
})
