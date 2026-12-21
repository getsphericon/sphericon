import { expect, test } from 'vitest'

import type { ContactImportColumnInput } from '../../generated/site-orval/models.ts'
import { columnFor, targetOf, targets, writesDate } from './importMapping.ts'

const fields = [
  { key: 'plan', type: 'string' as const },
  { key: 'renews_at', type: 'datetime' as const },
]

const birthday: ContactImportColumnInput = {
  kind: 'attribute',
  attribute: 'birthday',
  dateFormat: 'dd/mm/yyyy',
}

test('the targets are every key, every attribute and each Custom field', () => {
  const all = targets(fields)

  expect(all.keys).toContainEqual({ value: 'key:subjectId', key: 'subjectId' })
  expect(all.attributes).toContainEqual({ value: 'attribute:birthday', attribute: 'birthday' })
  expect(all.customFields.map((field) => field.value)).toEqual([
    'customField:plan',
    'customField:renews_at',
  ])
})

test('a column chosen in the type control shows as the target chosen', () => {
  for (const target of [
    'ignore',
    'tags',
    'key:email',
    'attribute:firstName',
    'customField:plan',
    'newCustomField',
    'refusal',
    'consent',
    'engagementTracking',
    'time',
  ]) {
    expect(targetOf(columnFor(target, 'Joined', birthday))).toBe(target)
  }
})

test('a column moved to another date keeps its format, a new field is proposed from its header', () => {
  expect(columnFor('customField:renews_at', 'Renews', birthday)).toEqual({
    kind: 'customField',
    key: 'renews_at',
    dateFormat: 'dd/mm/yyyy',
  })
  expect(columnFor('newCustomField', ' Last purchase (EUR) ', { kind: 'ignore' })).toEqual({
    kind: 'newCustomField',
    key: 'last_purchase_eur',
    label: 'Last purchase (EUR)',
    type: 'string',
    dateFormat: null,
  })
})

test('only the birthday, a time and a datetime field write a date', () => {
  expect(writesDate(birthday, fields)).toBe(true)
  expect(writesDate({ kind: 'time', of: null, dateFormat: null }, fields)).toBe(true)
  expect(writesDate({ kind: 'customField', key: 'renews_at', dateFormat: null }, fields)).toBe(true)
  expect(writesDate({ kind: 'customField', key: 'plan', dateFormat: null }, fields)).toBe(false)
  expect(
    writesDate({ kind: 'attribute', attribute: 'firstName', dateFormat: 'dd/mm/yyyy' }, fields),
  ).toBe(false)
  expect(
    writesDate(
      { kind: 'newCustomField', key: 'seen', label: 'Seen', type: 'datetime', dateFormat: null },
      fields,
    ),
  ).toBe(true)
})
