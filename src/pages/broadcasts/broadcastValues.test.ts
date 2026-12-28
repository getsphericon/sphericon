import { expect, test } from 'vitest'

import { plannedStartOf } from './broadcastValues.ts'

test.each([
  { name: 'Send now names no start', schedule: null, start: undefined },
  {
    name: 'a moment is the local date and time chosen',
    schedule: { kind: 'moment', at: '2030-05-06T07:08' },
    start: { at: '2030-05-06T07:08' },
  },
  {
    name: "a local time is read in each recipient's zone",
    schedule: { kind: 'localTime', date: '2030-05-06', time: '10:00' },
    start: { at: '2030-05-06T10:00', kind: 'localTime' },
  },
] as const)('the review is asked about the start chosen: $name', ({ schedule, start }) => {
  expect(plannedStartOf(schedule)).toEqual(start)
})
