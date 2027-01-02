import { expect, test } from 'vitest'

import { joined, parseSchema, partSchema, settingsDefaults, split } from './schemaForm.ts'

const SCHEMA = JSON.stringify({
  type: 'object',
  properties: {
    region: { type: 'string', default: 'eu' },
    team: { type: 'string' },
    apiKey: { type: 'string', writeOnly: true, default: 'preset' },
  },
})

test('the fields the schema marks writeOnly are parted from the rest', () => {
  expect(
    split(parseSchema(SCHEMA), { region: 'us', team: 'north', apiKey: 'fixture-key' }),
  ).toEqual({ values: { region: 'us', team: 'north' }, secrets: { apiKey: 'fixture-key' } })
})

test('a field the schema does not name stays a plain value', () => {
  expect(split(parseSchema(SCHEMA), { other: 'x' })).toEqual({
    values: { other: 'x' },
    secrets: {},
  })
})

test.each([
  [{}, {}],
  [{ values: { region: 'us' } }, { region: 'us' }],
  [
    { values: { region: 'us' }, secrets: { apiKey: 'fixture-key' } },
    { region: 'us', apiKey: 'fixture-key' },
  ],
])('the settings %j are drawn as %j', (settings, drawn) => {
  expect(joined(settings)).toEqual(drawn)
})

test('a form starts from the defaults of the plain values, and a secret takes none', () => {
  expect(settingsDefaults(SCHEMA)).toEqual({ values: { region: 'eu' }, secrets: {} })
})

test('a secret takes no default of the whole object either, and an edit takes none at all', () => {
  const schema = parseSchema(
    JSON.stringify({
      type: 'object',
      default: { region: 'us', apiKey: 'preset' },
      properties: { region: { type: 'string' }, apiKey: { type: 'string', writeOnly: true } },
    }),
  )
  const part = { schema, names: undefined, whole: true }

  expect(settingsDefaults(JSON.stringify(schema))).toEqual({
    values: { region: 'us' },
    secrets: {},
  })
  expect(partSchema({ ...part, editing: undefined }).default).toEqual({ region: 'us' })
  expect(partSchema({ ...part, editing: { secretNote: '' } }).default).toBeUndefined()
})
