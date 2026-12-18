import { expect, test } from 'vitest'

import { measureSms, tooLongForSms } from './sms.ts'
import links from './testdata/links.json' with { type: 'json' }
import table from './testdata/parts.json' with { type: 'json' }

// The table the backend counter reads too: the two agree on every case.
const cases = table.cases.map((c) => ({
  ...c,
  text: c.text.map(([piece, times]) => String(piece).repeat(Number(times))).join(''),
}))

test.each(cases)('$name', ({ text, encoding, characters, parts }) => {
  expect(measureSms(text)).toEqual({ encoding, characters, parts })
})

// The limit cases: the text fits the supplied limit.
const limitCases = table.limitCases.map((c) => ({
  ...c,
  text: c.text.map(([piece, times]) => String(piece).repeat(Number(times))).join(''),
}))

test.each(limitCases)('$name', ({ text, fits }) => {
  expect(tooLongForSms(measureSms(text), table.limit)).toBe(!fits)
})

const linkCases = links.cases.map((c) => ({
  ...c,
  text: c.text.map(([piece, times]) => String(piece).repeat(Number(times))).join(''),
}))

test.each(linkCases)('$name', ({ text, linkLength, encoding, characters, parts }) => {
  expect(measureSms(text, linkLength)).toEqual({ encoding, characters, parts })
})
