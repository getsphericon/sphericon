import { expect, test } from 'vitest'

import { getSiteUserGetMeQueryKey } from '../generated/site-orval/site-user/site-user.ts'
import { siteUser } from '../test/payloads.ts'
import { makeQueryClient, renderWithProviders } from '../test/renderWithProviders.tsx'
import { browserTimeZone, formatDateTime } from '../utils/datetime.ts'
import { RelativeTime } from './RelativeTime.tsx'

const AT = '2026-03-08T00:00:00Z'

test.each([
  {
    zone: "the User's zone",
    timezone: 'Asia/Kathmandu',
    exact: '03/08/2026 5:45:00 AM Asia/Kathmandu',
  },
  {
    zone: "the browser's zone while the User chose none",
    timezone: null,
    exact: `${formatDateTime(AT, 'en')} ${browserTimeZone()}`,
  },
])('the tooltip gives the exact time and names $zone', async ({ timezone, exact }) => {
  const queryClient = makeQueryClient()
  queryClient.setQueryData(getSiteUserGetMeQueryKey(), siteUser({ timezone }))
  const screen = await renderWithProviders(<RelativeTime value={AT} />, queryClient)

  await screen.getByRole('time').hover()

  await expect.element(screen.getByRole('tooltip')).toHaveTextContent(exact)
})
