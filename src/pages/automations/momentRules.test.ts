import { expect, test } from 'vitest'
import { renderHook } from 'vitest-browser-react'
import type * as z from 'zod'

import type { SiteCustomFieldResource } from '../../generated/site/types.gen.ts'
import { testId, TIMESTAMPS } from '../../test/payloads.ts'
import { newDateDraft, newTimeOfDayDraft } from './definition.ts'
import type { DateDraft } from './definition.ts'
import { offsetDaysBound, timeOfDaySchema, useDateSchema } from './momentRules.ts'

// The Workspace's datetime Custom field, as the catalogue lists it.
const TRIAL_ENDS: SiteCustomFieldResource = {
  id: testId(1),
  key: 'trial_ends_at',
  name: 'Trial ends',
  type: 'datetime',
  conditionTests: { text: [], number: [], moment: [], withinLast: false, presence: [] },
  revision: 1,
  ...TIMESTAMPS,
}

// A date set in full: ten days after the trial ends, at 09:00.
const TRIAL: DateDraft = {
  field: { kind: 'customField', key: 'trial_ends_at' },
  recurrence: 'once',
  days: 10,
  sign: 1,
  localTime: '09:00',
}

// The parts a draft is refused on, each with what is said under it.
function refusals(result: z.ZodSafeParseResult<unknown>) {
  return (result.error?.issues ?? []).map(({ path, message }) => ({ path, message }))
}

async function dateSchema(datetimeFields?: SiteCustomFieldResource[]) {
  const { result } = await renderHook(() => useDateSchema(datetimeFields))
  return result.current
}

test("a new Wait until's time of day is refused until its local time is set", () => {
  expect(refusals(timeOfDaySchema.safeParse(newTimeOfDayDraft()))).toEqual([
    { path: ['localTime'], message: 'This field is required' },
  ])
  expect(
    refusals(timeOfDaySchema.safeParse({ ...newTimeOfDayDraft(), localTime: '08:00' })),
  ).toEqual([])
})

test('a new date is refused until its field and its local time are chosen', async () => {
  const schema = await dateSchema([TRIAL_ENDS])

  expect(refusals(schema.safeParse(newDateDraft()))).toEqual([
    { path: ['field'], message: 'This field is required' },
    { path: ['localTime'], message: 'This field is required' },
  ])
  expect(refusals(schema.safeParse(TRIAL))).toEqual([])
})

test('a birthday repeats only every year', async () => {
  const schema = await dateSchema([TRIAL_ENDS])
  const birthday: DateDraft = { ...TRIAL, field: { kind: 'birthday' } }

  expect(refusals(schema.safeParse(birthday))).toEqual([
    {
      path: ['recurrence'],
      message: 'A birthday comes every year, so it can only repeat every year.',
    },
  ])
  expect(refusals(schema.safeParse({ ...birthday, recurrence: 'yearly' }))).toEqual([])
})

test('an offset holds within the bound on its side of the date', async () => {
  const schema = await dateSchema([TRIAL_ENDS])
  const bound = offsetDaysBound(-1)

  expect(refusals(schema.safeParse({ ...TRIAL, sign: -1, days: bound }))).toEqual([])
  expect(refusals(schema.safeParse({ ...TRIAL, sign: -1, days: bound + 1 }))).toEqual([
    { path: ['days'], message: `Enter at most ${bound} days.` },
  ])
})

test("a Custom field must be one of the catalogue's datetime fields, once the catalogue is read", async () => {
  const read = await dateSchema([TRIAL_ENDS])
  const unread = await dateSchema()
  const plan: DateDraft = { ...TRIAL, field: { kind: 'customField', key: 'plan' } }

  expect(refusals(read.safeParse(plan))).toEqual([
    { path: ['field'], message: 'plan is not a datetime custom field.' },
  ])
  expect(refusals(unread.safeParse(plan))).toEqual([])
})
