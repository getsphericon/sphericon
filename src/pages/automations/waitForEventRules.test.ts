import { expect, test } from 'vitest'
import { renderHook } from 'vitest-browser-react'
import type * as z from 'zod'

import { emptyGroup } from '../../components/conditions/condition.ts'
import { and, stepId } from '../../test/payloads.ts'
import type { WaitForEventDraft } from './definition.ts'
import { useWaitForEventSchema } from './waitForEventRules.ts'

// A Wait for event on order.created, a day long, set in full.
const PURCHASE: WaitForEventDraft = {
  name: 'purchase',
  timeoutSeconds: 86_400,
  form: 'event',
  matchers: [{ action: 'order.created', filter: emptyGroup }],
  condition: emptyGroup,
  messageStep: '',
  engagement: 'opened',
}

// The send Steps before the wait: an email, whose opens are tracked, and an SMS.
const WELCOME = { id: stepId(30), opens: true }
const NUDGE = { id: stepId(31), opens: false }

// The parts a draft is refused on, each with what is said under it.
function refusals(result: z.ZodSafeParseResult<unknown>) {
  return (result.error?.issues ?? []).map(({ path, message }) => ({ path, message }))
}

async function schemaOf() {
  const { result } = await renderHook(() => useWaitForEventSchema())
  return result.current([WELCOME, NUDGE])
}

test('a Wait for event set in full is not refused', async () => {
  const schema = await schemaOf()

  expect(refusals(schema.safeParse(PURCHASE))).toEqual([])
})

test('a missing timeout is required, and one under a second refused', async () => {
  const schema = await schemaOf()

  expect(refusals(schema.safeParse({ ...PURCHASE, timeoutSeconds: null }))).toEqual([
    { path: ['timeoutSeconds'], message: 'This field is required' },
  ])
  expect(refusals(schema.safeParse({ ...PURCHASE, timeoutSeconds: 0 }))).toEqual([
    { path: ['timeoutSeconds'], message: 'The timeout must be at least 1 second' },
  ])
})

test('a missing name is required, and one out of format refused', async () => {
  const schema = await schemaOf()

  expect(refusals(schema.safeParse({ ...PURCHASE, name: '' }))).toEqual([
    { path: ['name'], message: 'This field is required' },
  ])
  expect(refusals(schema.safeParse({ ...PURCHASE, name: 'Purchase' }))).toEqual([
    {
      path: ['name'],
      message: 'Use lower-case letters, digits and underscores, starting with a letter',
    },
  ])
})

test('a wait for an Event names one', async () => {
  const schema = await schemaOf()

  expect(
    refusals(schema.safeParse({ ...PURCHASE, matchers: [{ action: '', filter: emptyGroup }] })),
  ).toEqual([{ path: ['matchers'], message: 'Name an event to wait for' }])
})

// Only the form it awaits is checked: the Events left on the other form are never saved.
test('a wait for a message names a send Step before it, and an open only of an email', async () => {
  const schema = await schemaOf()
  const message: WaitForEventDraft = { ...PURCHASE, form: 'message', matchers: [] }

  expect(refusals(schema.safeParse({ ...message, messageStep: WELCOME.id }))).toEqual([])
  expect(refusals(schema.safeParse(message))).toEqual([
    { path: ['messageStep'], message: 'This field is required' },
  ])
  expect(refusals(schema.safeParse({ ...message, messageStep: stepId(99) }))).toEqual([
    { path: ['messageStep'], message: 'Choose a send step that comes before this wait' },
  ])
  expect(refusals(schema.safeParse({ ...message, messageStep: NUDGE.id }))).toEqual([
    {
      path: ['engagement'],
      message: "Only an email's opens are tracked. Wait for a click of this message.",
    },
  ])
  expect(
    refusals(schema.safeParse({ ...message, messageStep: NUDGE.id, engagement: 'clicked' })),
  ).toEqual([])
})

// The panel says it twice: in words under the part, and at the leaf that is blank.
test('a Condition and a filter still being typed are refused at what they lack', async () => {
  const schema = await schemaOf()
  const typing = and({
    kind: 'event',
    selection: { kind: 'customer', action: 'order.created' },
    operator: 'atLeast',
  })
  const keyless = and({ kind: 'property', test: { kind: 'text', operator: 'eq', value: 'paid' } })

  const condition = refusals(schema.safeParse({ ...PURCHASE, condition: typing }))
  const matchers = refusals(
    schema.safeParse({
      ...PURCHASE,
      matchers: [...PURCHASE.matchers, { action: 'order.closed', filter: keyless }],
    }),
  )

  expect(condition).toEqual([
    { path: ['condition'], message: 'Finish every test of the condition: each needs a value' },
    { path: ['condition', 'entries', 0, 'times'], message: 'This field is required' },
  ])
  expect(matchers).toEqual([
    {
      path: ['matchers'],
      message:
        'Finish every test of the filters of the events: each needs a property key and a value',
    },
    { path: ['matchers', 1, 'filter', 'entries', 0, 'key'], message: 'This field is required' },
  ])
})
