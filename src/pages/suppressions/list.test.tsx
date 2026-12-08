import { HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import {
  handleSiteSuppressionsCreate,
  handleSiteSuppressionsDelete,
  handleSiteSuppressionsList,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type { SiteSuppressionResource } from '../../generated/site/types.gen.ts'
import { Route as suppressionsRoute } from '../../routes/workspaces/$workspaceId/suppressions/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId, TIMESTAMPS, workspace as workspacePayload } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { SuppressionsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(suppressionsRoute, { workspaceId: '101' })

// The header's Add suppression, first of the two an empty list shows: its state repeats it.
const addSuppression = (screen: Screen) =>
  screen.getByRole('button', { name: 'Add suppression' }).first()

// The signed-in User holds suppressions:manage, so adding and lifting are offered.
beforeEach(() => {
  worker.use(
    handleSiteWorkspacesList({
      body: [
        workspacePayload({
          postalAddress: null,
          permissions: ['suppressions:manage'],
          role: 'member',
        }),
      ],
    }),
  )
})

function suppression(over: Partial<SiteSuppressionResource> = {}): SiteSuppressionResource {
  return {
    id: testId(1),
    channel: 'email',
    destination: 'bounced@example.com',
    reason: 'bounce',
    ...TIMESTAMPS,
    liftedAt: null,
    contactId: null,
    ...over,
  }
}

const list = (items: SiteSuppressionResource[], totalItems = items.length) =>
  handleSiteSuppressionsList({
    body: { items, page: 1, pageSize: 20, totalItems, totalPages: 1 },
  })

test('lists suppressed addresses with their reason', async () => {
  worker.use(
    list([
      suppression({ contactId: testId(7) }),
      suppression({ id: testId(2), destination: 'angry@example.com', reason: 'complaint' }),
      suppression({ id: testId(3), destination: 'manual@example.com', reason: 'manual' }),
      suppression({ id: testId(4), destination: 'full@example.com', reason: 'soft_bounce_run' }),
    ]),
  )
  const { screen, router } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  await expect
    .element(screen.getByRole('link', { name: 'bounced@example.com' }))
    .toHaveAttribute('href', `/workspaces/101/contacts/${testId(7)}`)
  await expectAccessible()
  expect(screen.getByRole('link', { name: 'manual@example.com' }).query()).toBeNull()
  await expect.element(screen.getByText('Bounced', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Complaint', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByText('Repeated soft bounces', { exact: true }))
    .toBeInTheDocument()
  await screen.getByText('Manual', { exact: true }).click()
  expect(router.state.location.pathname).toBe('/workspaces/101/suppressions')
  await screen.getByText('Bounced', { exact: true }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(`/workspaces/101/contacts/${testId(7)}`)
})

test('names the Channel of each suppressed destination', async () => {
  worker.use(
    list([
      suppression(),
      suppression({ id: testId(2), channel: 'sms', destination: '+14155550132', reason: 'manual' }),
      suppression({
        id: testId(3),
        channel: 'telegram',
        destination: '123456789',
        reason: 'manual',
      }),
    ]),
  )
  const { screen } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  // Each row names its Channel in a cell of its own.
  const channelOf = (row: RegExp, channel: string) =>
    screen.getByRole('row', { name: row }).getByRole('cell', { name: channel, exact: true })
  await expect.element(channelOf(/bounced@example\.com/, 'Email')).toBeInTheDocument()
  await expect.element(channelOf(/\+14155550132/, 'SMS')).toBeInTheDocument()
  await expect.element(channelOf(/123456789/, 'Telegram')).toBeInTheDocument()
  await expect.element(screen.getByText('Destination', { exact: true })).toBeInTheDocument()
})

test('a number erased with its Contact shows as an erased number, never as its hash', async () => {
  const hash = 'a'.repeat(64)
  worker.use(
    list([
      suppression({ channel: 'sms', destination: '+14155550132', reason: 'manual' }),
      suppression({ id: testId(2), channel: 'sms', destination: hash, reason: 'manual' }),
    ]),
  )
  const { screen } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('+14155550132')).toBeInTheDocument()
  await expect.element(screen.getByText('Erased number')).toBeInTheDocument()
  expect(screen.getByText(hash).query()).toBeNull()
})

test('adds a suppression', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([]),
    handleSiteSuppressionsCreate(recording(bodies, suppression({ reason: 'manual' }), 201)),
  )
  const { screen } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  await addSuppression(screen).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Email address/).fill('blocked@example.com')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Suppress' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ channel: 'email', destination: 'blocked@example.com' }])
})

test('adds a Telegram suppression by the user id', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([]),
    handleSiteSuppressionsCreate(
      recording(bodies, suppression({ channel: 'telegram', reason: 'manual' }), 201),
    ),
  )
  const { screen } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  await addSuppression(screen).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Channel').selectOptions('telegram')
  await expectAccessible()
  await dialog.getByLabelText(/^Telegram user id/).fill('123456789')
  await dialog.getByRole('button', { name: 'Suppress' }).click()

  await expect.poll(() => bodies).toEqual([{ channel: 'telegram', destination: '123456789' }])
})

test('adds an SMS suppression by the phone number', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([]),
    handleSiteSuppressionsCreate(
      recording(bodies, suppression({ channel: 'sms', reason: 'manual' }), 201),
    ),
  )
  const { screen } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  await addSuppression(screen).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText('Channel').selectOptions('sms')
  await dialog.getByLabelText(/^Phone number/).fill('+14155550132')
  await dialog.getByRole('button', { name: 'Suppress' }).click()

  await expect.poll(() => bodies).toEqual([{ channel: 'sms', destination: '+14155550132' }])
})

test('lifts a suppression after confirmation', async () => {
  let deleted = false
  worker.use(
    list([suppression({ contactId: testId(7) })]),
    handleSiteSuppressionsDelete(() => {
      deleted = true
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { screen } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Lift' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Lift' }).click()

  await expect.poll(() => deleted).toBe(true)
})

test('the Lifted chip lists the lifted suppressions, without a lift action', async () => {
  const lifted: (string | null)[] = []
  // The suppressions listed by the request's lifted flag, absent for the active ones.
  const listed = new Map<string | null, SiteSuppressionResource[]>([
    [null, [suppression()]],
    ['true', [suppression({ destination: 'old@example.com', liftedAt: '2026-02-01T00:00:00Z' })]],
  ])
  worker.use(
    handleSiteSuppressionsList(({ request }) => {
      const flag = new URL(request.url).searchParams.get('lifted')
      lifted.push(flag)
      const items = answerOf(listed, flag)
      return HttpResponse.json({ items, page: 1, pageSize: 20, totalItems: 1, totalPages: 1 })
    }),
  )
  const { screen } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('bounced@example.com')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Lifted', exact: true }).click()

  await expect.element(screen.getByText('old@example.com')).toBeInTheDocument()
  expect(lifted).toContain('true')
  await expect.element(screen.getByRole('button', { name: 'More actions' })).not.toBeInTheDocument()
})

test('shows an error alert when the list fails to load', async () => {
  worker.use(handleSiteSuppressionsList(() => problem(500, { detail: 'boom' })))
  const { screen } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  await expect
    .element(screen.getByRole('alert').getByText('Failed to load suppression list'))
    .toBeInTheDocument()
})

test('requests the next page when paginating', async () => {
  const pages: (string | null)[] = []
  worker.use(
    handleSiteSuppressionsList(({ request }) => {
      pages.push(new URL(request.url).searchParams.get('page'))
      return HttpResponse.json({
        items: [suppression()],
        page: 1,
        pageSize: 20,
        totalItems: 45,
        totalPages: 3,
      })
    }),
  )
  const { screen } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('bounced@example.com')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Next page' }).click()

  await expect.poll(() => pages).toContain('2')
})

test('reports a create failure', async () => {
  worker.use(
    list([]),
    handleSiteSuppressionsCreate(() => problem(422, { detail: 'bad address' })),
  )
  const { screen } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  await addSuppression(screen).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Email address/).fill('x@example.com')
  await dialog.getByRole('button', { name: 'Suppress' }).click()

  await expect.element(screen.getByText('Failed to suppress address')).toBeInTheDocument()
})

test('an empty list shows its heading, the count and the one action', async () => {
  worker.use(list([]))
  const { screen } = await renderWithRouter(<SuppressionsListPage />, LIST_ROUTE)

  await expect
    .element(screen.getByRole('heading', { name: 'Suppression list' }))
    .toBeInTheDocument()
  await expect.element(screen.getByText('No suppressed addresses')).toBeInTheDocument()
  // The empty state's action has the label of the header's add control and follows it; no named
  // container holds either, so the second of the two is the empty state's.
  await expect
    .element(screen.getByRole('button', { name: 'Add suppression' }).nth(1))
    .toBeInTheDocument()
})
