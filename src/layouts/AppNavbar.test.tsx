import { Outlet } from '@tanstack/react-router'
import { expect, test } from 'vitest'

import { Route as emailReportRoute } from '../routes/workspaces/$workspaceId/analytics/email/index.tsx'
import { Route as opensByHourRoute } from '../routes/workspaces/$workspaceId/analytics/email/opens-by-hour.tsx'
import { Route as newPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { Route as smsReportRoute } from '../routes/workspaces/$workspaceId/analytics/sms.tsx'
import { Route as telegramReportRoute } from '../routes/workspaces/$workspaceId/analytics/telegram.tsx'
import { Route as whatsAppReportRoute } from '../routes/workspaces/$workspaceId/analytics/whatsapp.tsx'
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

test('outside analytics its links name no period', async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="1" />,
    routeMount(overviewRoute, { workspaceId: '1' }),
  )
  await screen.getByText('Analytics', { exact: true }).click()

  await expect
    .element(screen.getByRole('link', { name: 'New people', exact: true }))
    .toHaveAttribute('href', routeMount(newPeopleRoute, { workspaceId: '1' }).initialPath)
  await expectAccessible()
})

test('the analytics group is open on one of its reports, and keeps the chosen window', async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="1" />,
    withSearch(routeMount(newPeopleRoute, { workspaceId: '1' }), { range: '90d' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Subscribed people', exact: true }))
    .toHaveAttribute('href', '/workspaces/1/analytics/subscribed-people?range=90d')
})

test('the email report is current on its pages, which have no entry of their own', async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="1" />,
    withSearch(routeMount(opensByHourRoute, { workspaceId: '1' }), { range: '30d' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Email', exact: true }))
    .toHaveAttribute('aria-current', 'page')
  await expect
    .element(screen.getByRole('link', { name: 'Opens by hour', exact: true }))
    .not.toBeInTheDocument()
})

test.each([
  { name: 'Email', route: emailReportRoute },
  { name: 'Telegram', route: telegramReportRoute },
  { name: 'SMS', route: smsReportRoute },
  { name: 'WhatsApp', route: whatsAppReportRoute },
])(
  "$name's report is an entry of the analytics section, in the chosen window",
  async ({ name, route }) => {
    const { screen } = await renderWithRouter(
      <AppNavbar workspaceId="1" />,
      withSearch(routeMount(newPeopleRoute, { workspaceId: '1' }), { range: '30d' }),
    )

    await expect
      .element(screen.getByRole('link', { name, exact: true }))
      .toHaveAttribute('href', `${routeMount(route, { workspaceId: '1' }).initialPath}?range=30d`)
  },
)

// A page that is a tab, or under one, keeps its entry lit and its group open.
test.each([
  {
    page: 'the Test inbox',
    mount: routeMount(capturedMessagesRoute, { workspaceId: '1' }),
    entry: 'Messages',
  },
  { page: 'Rules', mount: routeMount(rulesRoute, { workspaceId: '1' }), entry: 'Rules' },
])('on $page the entry $entry is lit', async ({ mount, entry }) => {
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="1" />, mount)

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
