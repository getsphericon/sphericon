import { QueryClientProvider } from '@tanstack/react-query'
import { expect, test } from 'vitest'
import { renderHook } from 'vitest-browser-react'

import type { BroadcastSeriesSchedule } from '../../../generated/site-orval/models.ts'
import { makeQueryClient } from '../../../test/renderWithProviders.tsx'
import { useSeriesScheduleText } from './useSeriesScheduleText.ts'

const blank: BroadcastSeriesSchedule = {
  recurrence: 'weekly',
  localTime: '09:00',
  weekdays: [],
  dayOfMonth: null,
}

test.each<{ schedule: Partial<BroadcastSeriesSchedule>; text: string }>([
  {
    schedule: { weekdays: ['monday', 'friday'] },
    text: 'Every week on Monday and Friday at 9:00 AM',
  },
  {
    schedule: {
      weekdays: ['monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday'],
    },
    text: 'Every day at 9:00 AM',
  },
  {
    schedule: { recurrence: 'monthly', dayOfMonth: 31 },
    text: 'Every month on day 31 at 9:00 AM',
  },
])('says $text', async ({ schedule, text }) => {
  const queryClient = makeQueryClient()
  const { result } = await renderHook(() => useSeriesScheduleText(), {
    wrapper: ({ children }) => (
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    ),
  })

  expect(result.current({ ...blank, ...schedule })).toBe(text)
})
