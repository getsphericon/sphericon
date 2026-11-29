import { expect, test } from 'vitest'

import { actionFilter, labelledActionFilter } from './actionFilter.ts'

const WORDS: Record<string, string> = {
  'email.opened': 'Opened an email',
  'email.complained': 'Marked an email as spam',
}

// A picker of codes, as the free-text action fields are: the option is the code, the words come
// from wordsOf.
const OPENED = { value: 'email.opened', label: 'email.opened' }
const COMPLAINED = { value: 'email.complained', label: 'email.complained' }
const PURCHASE = { value: 'purchase', label: 'purchase' }
const byWords = actionFilter(({ value }) => WORDS[value] ?? value)

const search = (filter: typeof byWords, options: (typeof OPENED)[], text: string) =>
  filter({ options, search: text, limit: Infinity })

test('a picker of codes finds a System event by its words', () => {
  expect(search(byWords, [OPENED, COMPLAINED, PURCHASE], 'spam')).toEqual([COMPLAINED])
})

test('a picker of words finds a System event by its code', () => {
  const opened = { value: 'email.opened', label: 'Opened an email' }
  const purchase = { value: 'purchase', label: 'purchase' }

  expect(search(labelledActionFilter, [opened, purchase], 'email.op')).toEqual([opened])
})

test("a customer's action is found by its name, whatever the case", () => {
  expect(search(byWords, [OPENED, COMPLAINED, PURCHASE], ' PURCH ')).toEqual([PURCHASE])
})
