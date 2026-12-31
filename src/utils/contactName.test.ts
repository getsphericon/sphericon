import { expect, test } from 'vitest'

import { contactName } from './contactName.ts'

const NAMELESS = { firstName: '', lastName: '', email: '', subjectId: '', phone: '' }

test.each([
  [
    'the full name',
    { firstName: 'Ada', lastName: 'Lovelace', email: 'ada@example.com' },
    'Ada Lovelace',
  ],
  ['the email', { email: 'ada@example.com', subjectId: 'user-77' }, 'ada@example.com'],
  ['the subject id', { subjectId: 'user-77', phone: '+14155550100' }, 'user-77'],
  ['the phone', { phone: '+14155550100' }, '+1 415 555 0100'],
  ['nothing', {}, ''],
])('a contact is named by %s', (_, known, name) => {
  expect(contactName({ ...NAMELESS, ...known })).toBe(name)
})
