import { expect, test } from 'vitest'

import { getSiteUserGetMeQueryKey } from '../generated/site-orval/site-user/site-user.ts'
import { siteUser } from '../test/payloads.ts'
import { makeQueryClient, renderWithProviders } from '../test/renderWithProviders.tsx'
import { RelativeTime } from './RelativeTime.tsx'

test("the tooltip gives the exact time and names the User's zone", async () => {
  const queryClient = makeQueryClient()
  queryClient.setQueryData(getSiteUserGetMeQueryKey(), siteUser({ timezone: 'Asia/Kathmandu' }))
  const screen = await renderWithProviders(
    <RelativeTime value="2026-03-08T00:00:00Z" />,
    queryClient,
  )

  await screen.getByRole('time').hover()

  await expect
    .element(screen.getByRole('tooltip'))
    .toHaveTextContent('03/08/2026 5:45:00 AM Asia/Kathmandu')
})
