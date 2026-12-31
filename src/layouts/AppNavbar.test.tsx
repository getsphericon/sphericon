import { Outlet } from '@tanstack/react-router'
import { expect, test } from 'vitest'

import { Route as eventFeedRoute } from '../routes/workspaces/$workspaceId/activity.tsx'
import { Route as controlGroupRoute } from '../routes/workspaces/$workspaceId/analytics/control-group.tsx'
import { Route as opensByHourRoute } from '../routes/workspaces/$workspaceId/analytics/email/opens-by-hour.tsx'
import { Route as newPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { Route as telegramReportRoute } from '../routes/workspaces/$workspaceId/analytics/telegram.tsx'
import { Route as capturedMessagesRoute } from '../routes/workspaces/$workspaceId/captured-messages/index.tsx'
import { Route as contactsRoute } from '../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as customFieldsRoute } from '../routes/workspaces/$workspaceId/custom-fields/index.tsx'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { Route as rulesRoute } from '../routes/workspaces/$workspaceId/rules/index.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { AppNavbar } from './AppNavbar.tsx'

const render = async (mount: ReturnType<typeof routeMount>) =>
  renderWithRouter(<AppNavbar workspaceId="1" />, mount)

test('a Channel adds no entry, and Analytics ends with Results and the Control group', async () => {
  const { screen } = await render(routeMount(overviewRoute, { workspaceId: '1' }))
  await screen.getByRole('button', { name: 'Analytics' }).click()

  const reports = [
    ['Summary', 'summary'],
    ['Channels', 'email'],
    ['People', 'new-people'],
    ['Clicks by link', 'clicks-by-link'],
    ['Events', 'events'],
    ['Results', 'results'],
    ['Ad links', 'ad-links'],
    ['Control group', 'control-group'],
  ] as const
  await Promise.all(
    reports.map(async ([name, path]) => {
      await expect
        .element(screen.getByRole('link', { name, exact: true }))
        .toHaveAttribute('href', `/workspaces/1/analytics/${path}`)
    }),
  )
  await expect
    .element(screen.getByRole('link', { name: 'Telegram', exact: true }))
    .not.toBeInTheDocument()
  await expectAccessible()
})

test('a report keeps the chosen window in the links of the section', async () => {
  const { screen } = await render(
    withSearch(routeMount(newPeopleRoute, { workspaceId: '1' }), { range: '90d' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Channels', exact: true }))
    .toHaveAttribute('href', '/workspaces/1/analytics/email?range=90d')
})

// A page that is a tab, or under one, keeps its entry lit and its group open.
test.each([
  {
    page: "Telegram's report",
    mount: routeMount(telegramReportRoute, { workspaceId: '1' }),
    entry: 'Channels',
  },
  {
    page: 'opens by hour',
    mount: routeMount(opensByHourRoute, { workspaceId: '1' }),
    entry: 'Channels',
  },
  {
    page: 'the event feed',
    mount: routeMount(eventFeedRoute, { workspaceId: '1' }),
    entry: 'Events',
  },
  {
    page: 'the Test inbox',
    mount: routeMount(capturedMessagesRoute, { workspaceId: '1' }),
    entry: 'Messages',
  },
  {
    page: 'the Control group',
    mount: routeMount(controlGroupRoute, { workspaceId: '1' }),
    entry: 'Control group',
  },
  { page: 'Rules', mount: routeMount(rulesRoute, { workspaceId: '1' }), entry: 'Rules' },
])('on $page the entry $entry is lit', async ({ mount, entry }) => {
  const { screen } = await render(mount)

  await expect
    .element(screen.getByRole('link', { name: entry, exact: true }))
    .toHaveAttribute('aria-current', 'page')
})

test('only the section being viewed is current, the overview not on a page under it', async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="1" />,
    routeMount(contactsRoute, { workspaceId: '1' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Contacts', exact: true }))
    .toHaveAttribute('aria-current', 'page')
  await expect
    .element(screen.getByRole('link', { name: 'Overview', exact: true }))
    .not.toHaveAttribute('aria-current')
})

// The navigation stays mounted from page to page, as under the workspace layout: a page of a closed
// group reached by a link outside the navigation (one on another page) opens it.
test('a closed group opens when one of its pages is reached from outside the navigation', async () => {
  const { screen, router } = await renderWithRouter(
    <>
      <AppNavbar workspaceId="1" />
      <Outlet />
    </>,
    {
      route: workspaceRoute,
      initialPath: routeMount(overviewRoute, { workspaceId: '1' }).initialPath,
      destinations: [
        { route: overviewRoute, ui: <span /> },
        { route: customFieldsRoute, ui: <span /> },
      ],
    },
  )
  await expect
    .element(screen.getByRole('link', { name: 'Custom fields', exact: true }))
    .not.toBeInTheDocument()

  await router.navigate({ to: customFieldsRoute.to, params: { workspaceId: '1' } })

  await expect
    .element(screen.getByRole('link', { name: 'Custom fields', exact: true }))
    .toHaveAttribute('aria-current', 'page')
})
