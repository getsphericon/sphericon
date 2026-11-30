import { expect, test } from 'vitest'

import type { SiteSendingRulesResource } from '../../../generated/site/types.gen.ts'
import {
  clock,
  formPathOf,
  newWindow,
  periodIn,
  sendingRulesSchema,
  toValues,
} from './sendingRules.ts'

const messages = {
  countryOffPhone: 'country off phone',
  capIncomplete: 'cap incomplete',
  neverOpens: 'never opens',
  closesAfterOpens: 'closes after opens',
  timeRequired: 'time required',
  ruleRepeated: 'rule repeated',
}
const schema = sendingRulesSchema(messages)

const defaults: SiteSendingRulesResource = {
  frequencyCaps: [{ channel: 'sms', country: null, maxMessages: 3, periodMinutes: 1440 }],
  sendingWindows: [
    {
      channel: 'sms',
      country: null,
      hours: [
        { day: 'monday', startMinute: 480, endMinute: 1200 },
        { day: 'saturday', startMinute: 600, endMinute: 1440 },
      ],
    },
  ],
  revision: 4,
}

test('the rules the form opens with are saved back unchanged', () => {
  const body = schema.parse(toValues(defaults))

  expect(body).toEqual({
    frequencyCaps: defaults.frequencyCaps,
    sendingWindows: defaults.sendingWindows,
  })
})

test('a window that closes at 00:00 closes at midnight at the end of the day', () => {
  const values = toValues(defaults)

  expect(values.sendingWindows[0]?.days.saturday).toEqual({
    open: true,
    startMinute: '10:00',
    endMinute: '00:00',
  })
  expect(values.sendingWindows[0]?.days.sunday.open).toBe(false)
})

test('a blank country is the channel own rule and a lower-case one is read in capitals', () => {
  const body = schema.parse({
    frequencyCaps: [
      { channel: 'sms', country: 'us', maxMessages: 1, periodMinutes: 60 },
      { channel: 'email', country: '', maxMessages: '', periodMinutes: '' },
    ],
    sendingWindows: [],
  })

  expect(body.frequencyCaps).toEqual([
    { channel: 'sms', country: 'US', maxMessages: 1, periodMinutes: 60 },
    { channel: 'email', country: null, maxMessages: null, periodMinutes: null },
  ])
})

test('a cap with a maximum and no period, or a country on email, is refused', () => {
  const result = schema.safeParse({
    frequencyCaps: [
      { channel: 'sms', country: '', maxMessages: 3, periodMinutes: '' },
      { channel: 'email', country: 'US', maxMessages: 3, periodMinutes: 60 },
    ],
    sendingWindows: [],
  })

  expect(result.error?.issues.map((issue) => [issue.path.join('.'), issue.message])).toEqual([
    ['frequencyCaps.0.periodMinutes', 'cap incomplete'],
    ['frequencyCaps.1.country', 'country off phone'],
  ])
})

test('a window that never opens, or closes before it opens, is refused', () => {
  const closed = newWindow()
  for (const day of Object.values(closed.days)) {
    day.open = false
  }
  const backwards = { ...newWindow(), country: 'FR' }
  backwards.days.monday = { open: true, startMinute: '20:00', endMinute: '08:00' }

  const result = schema.safeParse({ frequencyCaps: [], sendingWindows: [closed, backwards] })

  expect(result.error?.issues.map((issue) => [issue.path.join('.'), issue.message])).toEqual([
    ['sendingWindows.0.country', 'never opens'],
    ['sendingWindows.1.days.monday.endMinute', 'closes after opens'],
  ])
})

test('a period reads in the largest unit that divides it', () => {
  expect([periodIn(10080), periodIn(120), periodIn(90)]).toEqual([
    { unit: 'days', count: 7 },
    { unit: 'hours', count: 2 },
    { unit: 'minutes', count: 90 },
  ])
})

test('a minute of the day reads as a clock', () => {
  expect([clock(0), clock(510), clock(1440)]).toEqual(['00:00', '08:30', '24:00'])
})

test('a second cap or window for one channel and country is refused under the field of its key', () => {
  const result = schema.safeParse({
    frequencyCaps: [
      { channel: 'sms', country: '', maxMessages: 3, periodMinutes: 1440 },
      { channel: 'sms', country: '', maxMessages: 2, periodMinutes: 60 },
      { channel: 'sms', country: 'us', maxMessages: 1, periodMinutes: 60 },
      { channel: 'sms', country: 'US', maxMessages: 1, periodMinutes: 60 },
      { channel: 'email', country: '', maxMessages: 1, periodMinutes: 60 },
    ],
    sendingWindows: [
      { ...newWindow(), country: 'FR' },
      { ...newWindow(), country: 'fr' },
    ],
  })

  expect(result.error?.issues.map((issue) => [issue.path.join('.'), issue.message])).toEqual([
    ['frequencyCaps.1.channel', 'rule repeated'],
    ['frequencyCaps.3.country', 'rule repeated'],
    ['sendingWindows.1.country', 'rule repeated'],
  ])
})

// The server names a window's day by its place among the open days it was sent, the form by its
// day; a window's hours as a whole, and its Channel, are its country's field.
test('a refusal the server reports is placed on the field the form shows for it', () => {
  const window = newWindow()
  window.days.monday.open = false
  window.days.wednesday.open = false
  const values = { frequencyCaps: [], sendingWindows: [newWindow(), window] }

  expect(
    [
      'sendingWindows.1.hours.0.endMinute',
      'sendingWindows.1.hours.1.startMinute',
      'sendingWindows.1.hours.2.day',
      'sendingWindows.0.hours',
      'sendingWindows.1.channel',
      'sendingWindows.1.country',
      'frequencyCaps.0.periodMinutes',
    ].map((path) => formPathOf(path, values)),
  ).toEqual([
    'sendingWindows.1.days.tuesday.endMinute',
    'sendingWindows.1.days.thursday.startMinute',
    'sendingWindows.1.days.friday.open',
    'sendingWindows.0.country',
    'sendingWindows.1.country',
    'sendingWindows.1.country',
    'frequencyCaps.0.periodMinutes',
  ])
})
