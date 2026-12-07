import { Outlet } from '@tanstack/react-router'
import { expect, test } from 'vitest'

import { handleSiteAttentionGet } from '../generated/site/msw.gen.ts'
import { Route as emailReportRoute } from '../routes/workspaces/$workspaceId/analytics/email/index.tsx'
import { Route as opensByHourRoute } from '../routes/workspaces/$workspaceId/analytics/email/opens-by-hour.tsx'
import { Route as newPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { Route as smsReportRoute } from '../routes/workspaces/$workspaceId/analytics/sms.tsx'
import { Route as telegramReportRoute } from '../routes/workspaces/$workspaceId/analytics/telegram.tsx'
import { Route as attentionRoute } from '../routes/workspaces/$workspaceId/attention.tsx'
import { Route as contactsRoute } from '../routes/workspaces/$workspaceId/contacts/index.tsx'
import { Route as customFieldsRoute } from '../routes/workspaces/$workspaceId/custom-fields/index.tsx'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { Route as rulesRoute } from '../routes/workspaces/$workspaceId/rules/index.tsx'
import { Route as transactionalEmailsRoute } from '../routes/workspaces/$workspaceId/transactional-emails/index.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { testId } from '../test/payloads.ts'
import { problem } from '../test/problem.ts'
import { idle, readAgain } from '../test/queryClients.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { AppNavbar } from './AppNavbar.tsx'

test('an analytics report links in the default window outside the section, which the URL leaves out', async () => {
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="1" />)
  await screen.getByText('Analytics', { exact: true }).click()

  await expect
    .element(screen.getByRole('link', { name: 'New people', exact: true }))
    .toHaveAttribute('href', routeMount(newPeopleRoute, { workspaceId: '1' }).initialPath)
  await expectAccessible()
})

test("the overview's period does not ride into the analytics links", async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="1" />,
    withSearch(routeMount(overviewRoute, { workspaceId: '1' }), { range: '90d' }),
  )
  await screen.getByText('Analytics', { exact: true }).click()

  await expect
    .element(screen.getByRole('link', { name: 'New people', exact: true }))
    .toHaveAttribute('href', routeMount(newPeopleRoute, { workspaceId: '1' }).initialPath)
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
  await expect
    .element(screen.getByRole('link', { name: 'Needs attention', exact: true }))
    .not.toHaveAttribute('aria-current')
})

test('the people sections sit under one group, closed until one of them is viewed', async () => {
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="1" />)

  await expect.element(screen.getByText('People', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Contacts', exact: true }))
    .not.toBeInTheDocument()
})

test('the email sections sit under one group, closed until one of them is viewed', async () => {
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="1" />)

  await expect.element(screen.getByRole('link', { name: 'Broadcasts', exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Channels', exact: true }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText('Emails', { exact: true })).toBeVisible()
  await expect
    .element(screen.getByRole('link', { name: 'Templates', exact: true }))
    .not.toBeInTheDocument()
})

test.each([
  { group: 'people', mount: routeMount(customFieldsRoute, { workspaceId: '1' }), link: 'Contacts' },
  {
    group: 'email',
    mount: routeMount(transactionalEmailsRoute, { workspaceId: '1' }),
    link: 'Templates',
  },
  { group: 'workflow', mount: routeMount(rulesRoute, { workspaceId: '1' }), link: 'Automations' },
])('the $group group is open on one of its pages', async ({ mount, link }) => {
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="1" />, mount)

  await expect.element(screen.getByRole('link', { name: link, exact: true })).toBeVisible()
})

// The navigation stays mounted from page to page, as under the workspace layout: a page of a closed
// group reached by a link outside the navigation (the overview's "All automations") opens it.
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
        { route: rulesRoute, ui: <span /> },
      ],
    },
  )
  await expect
    .element(screen.getByRole('link', { name: 'Rules', exact: true }))
    .not.toBeInTheDocument()

  await router.navigate({ to: rulesRoute.to, params: { workspaceId: '1' } })

  await expect
    .element(screen.getByRole('link', { name: 'Rules', exact: true }))
    .toHaveAttribute('aria-current', 'page')
})

test('the website group announces its pages as coming soon, without links', async () => {
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="1" />)
  await screen.getByText('Website', { exact: true }).click()

  await expect.element(screen.getByText('Popups', { exact: true })).toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Popups' })).not.toBeInTheDocument()
})

// dmarc is an item about a Sending domain without DMARC, a kind the page says once for all of them.
const dmarc = (id: string, name: string) => ({
  kind: 'sendingDomainNotBulkReady' as const,
  severity: 'degraded' as const,
  since: null,
  holdReason: null,
  abuse: null,
  estimatedCompletionAt: null,
  subject: { type: 'sendingDomain' as const, id, name },
  count: 1,
})

const failedRuns = {
  kind: 'enrollmentsFailed' as const,
  severity: 'notice' as const,
  since: null,
  holdReason: null,
  abuse: null,
  estimatedCompletionAt: null,
  subject: { type: 'automation' as const, id: testId(9), name: 'Welcome series' },
  count: 2,
}

test('Needs attention sits right below the overview and counts the rows of its page', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          dmarc(testId(1), 'mail.acme.com'),
          dmarc(testId(2), 'news.acme.com'),
          failedRuns,
          dmarc(testId(3), 'shop.acme.com'),
        ],
      },
    }),
  )
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="1" />)

  const links = screen.getByRole('link')
  await expect.element(links.nth(0)).toHaveAccessibleName('Overview')
  await expect.element(links.nth(1)).toHaveAccessibleName(/^Needs attention/)
  await expect
    .element(links.nth(1))
    .toHaveAttribute('href', routeMount(attentionRoute, { workspaceId: '1' }).initialPath)
  await expect.element(links.nth(1).getByText('2', { exact: true })).toBeVisible()
  await expectAccessible()
})

test('items of one grouped kind count one', async () => {
  worker.use(
    handleSiteAttentionGet({
      body: {
        items: [
          dmarc(testId(1), 'mail.acme.com'),
          dmarc(testId(2), 'news.acme.com'),
          dmarc(testId(3), 'shop.acme.com'),
        ],
      },
    }),
  )
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="1" />)

  const entry = screen.getByRole('link', { name: /^Needs attention/ })
  await expect.element(entry.getByText('1', { exact: true })).toBeVisible()
})

test('Needs attention stays without a badge while nothing is open', async () => {
  worker.use(handleSiteAttentionGet({ body: { items: [] } }))
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="1" />)
  await idle()

  await expect
    .element(screen.getByRole('link', { name: 'Needs attention', exact: true }))
    .toBeVisible()
})

test('Needs attention stays without a badge when the read fails', async () => {
  worker.use(handleSiteAttentionGet(() => problem(500)))
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="1" />)
  await idle()

  await expect
    .element(screen.getByRole('link', { name: 'Needs attention', exact: true }))
    .toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Overview', exact: true })).toBeVisible()
})

test('Needs attention drops its count when a later read fails', async () => {
  worker.use(handleSiteAttentionGet({ body: { items: [failedRuns] } }))
  const { screen } = await renderWithRouter(<AppNavbar workspaceId="1" />)
  const entry = screen.getByRole('link', { name: /^Needs attention/ })
  await expect.element(entry.getByText('1', { exact: true })).toBeVisible()

  worker.use(handleSiteAttentionGet(() => problem(500)))
  await readAgain()

  await expect
    .element(screen.getByRole('link', { name: 'Needs attention', exact: true }))
    .toBeVisible()
})

test('Needs attention is current on its page, and the overview is not', async () => {
  const { screen } = await renderWithRouter(
    <AppNavbar workspaceId="1" />,
    routeMount(attentionRoute, { workspaceId: '1' }),
  )

  await expect
    .element(screen.getByRole('link', { name: 'Needs attention', exact: true }))
    .toHaveAttribute('aria-current', 'page')
  await expect
    .element(screen.getByRole('link', { name: 'Overview', exact: true }))
    .not.toHaveAttribute('aria-current')
})
