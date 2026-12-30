import { expect, test } from 'vitest'

import { Route as eventsReportRoute } from '../routes/workspaces/$workspaceId/analytics/events.tsx'
import { Route as telegramReportRoute } from '../routes/workspaces/$workspaceId/analytics/telegram.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { TabbedPage } from './PageTabs.tsx'
import { useChannelReportTabs, useEventsTabs } from './pageTabSets.ts'

function ChannelsPage() {
  return <TabbedPage tabs={useChannelReportTabs()}>{'Report'}</TabbedPage>
}

function EventsPage() {
  return <TabbedPage tabs={useEventsTabs()}>{'Report'}</TabbedPage>
}

test('the chosen window goes along from one Channel to the next', async () => {
  const { screen } = await renderWithRouter(
    <ChannelsPage />,
    withSearch(routeMount(telegramReportRoute, { workspaceId: '1' }), { range: '30d' }),
  )

  await expect
    .element(screen.getByRole('tab', { name: 'Telegram' }))
    .toHaveAttribute('aria-selected', 'true')
  await expect
    .element(screen.getByRole('tab', { name: 'SMS' }))
    .toHaveAttribute('href', '/workspaces/1/analytics/sms?range=30d')
  await expectAccessible()
})

// The feed is outside the analytics section and has filters of its own.
test('the window stays behind on the way to the event feed', async () => {
  const { screen } = await renderWithRouter(
    <EventsPage />,
    withSearch(routeMount(eventsReportRoute, { workspaceId: '1' }), { range: '30d' }),
  )

  await expect
    .element(screen.getByRole('tab', { name: 'Feed' }))
    .toHaveAttribute('href', '/workspaces/1/activity')
})
