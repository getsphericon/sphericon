import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import type {
  SiteSuppressionResource,
  SiteCreateSuppressionInput,
} from '../../generated/site-orval/models.ts'
import { getSiteSuppressionsListMockHandler } from '../../generated/site-orval/site-suppressions/site-suppressions.msw.ts'
import {
  getSiteSuppressionsCreateUrl,
  getSiteSuppressionsDeleteUrl,
  getSiteSuppressionsListUrl,
} from '../../generated/site-orval/site-suppressions/site-suppressions.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as suppressionsRoute } from '../../routes/workspaces/$workspaceId/suppressions.tsx'
import { Route as newSuppressionRoute } from '../../routes/workspaces/$workspaceId/suppressions/new.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import { testId, TIMESTAMPS, workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { NewSuppressionModal, SuppressionsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(suppressionsRoute, { workspaceId: '101' })
const LIST = '/workspaces/101/suppressions'
const NEW = `${LIST}/new`

const renderSuppressions = async (initialPath = LIST) =>
  renderWithRouter(<SuppressionsListPage />, {
    ...LIST_ROUTE,
    initialPath,
    destinations: [{ route: newSuppressionRoute, ui: <NewSuppressionModal /> }],
  })

// The header's Add suppression, first of the two an empty list shows: its state repeats it.
const addSuppression = (screen: Screen) =>
  screen.getByRole('link', { name: 'Add suppression' }).first()

// The signed-in User holds suppressions:manage, so adding and lifting are offered.
beforeEach(() => {
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspacePayload({
        postalAddress: null,
        permissions: ['suppressions:manage'],
        role: 'member',
      }),
    ]),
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
  getSiteSuppressionsListMockHandler({ items, page: 1, pageSize: 20, totalItems, totalPages: 1 })

test('lists suppressed addresses with their reason', async () => {
  worker.use(
    list([
      suppression({ contactId: testId(7) }),
      suppression({ id: testId(2), destination: 'angry@example.com', reason: 'complaint' }),
      suppression({ id: testId(3), destination: 'manual@example.com', reason: 'manual' }),
      suppression({ id: testId(4), destination: 'full@example.com', reason: 'soft_bounce_run' }),
    ]),
  )
  const { screen, router } = await renderSuppressions()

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
  const { screen } = await renderSuppressions()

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
  const { screen } = await renderSuppressions()

  await expect.element(screen.getByText('+14155550132')).toBeInTheDocument()
  await expect.element(screen.getByText('Erased number')).toBeInTheDocument()
  expect(screen.getByText(hash).query()).toBeNull()
})

test('Add, in the header and in the empty list, leads to the address of a new suppression', async () => {
  worker.use(list([]))
  const { screen, router } = await renderSuppressions(`${LIST}?page=2`)
  await expect.element(screen.getByText('No suppressed addresses')).toBeVisible()

  const links = screen.getByRole('link', { name: 'Add suppression' })
  await expect.element(links.first()).toHaveAttribute('href', `${NEW}?page=2`)
  await expect.element(links.last()).toHaveAttribute('href', `${NEW}?page=2`)
  await links.last().click()

  await expect.element(screen.getByRole('dialog', { name: 'Suppress' })).toBeVisible()
  expect(router.state.location.pathname).toBe(NEW)
  expect(router.state.location.search).toMatchObject({ page: 2 })
})

test('closing returns to the list as it was searched', async () => {
  worker.use(list([suppression()]))
  const { screen, router } = await renderSuppressions(`${NEW}?search=bounced&page=2`)
  const dialog = screen.getByRole('dialog', { name: 'Suppress' })
  await expect.element(dialog).toBeVisible()

  await dialog.getByRole('button', { name: 'Close' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST)
  expect(router.state.location.search).toEqual({ search: 'bounced', page: 2 })
})

test('a suppressed destination closes the dialog on the first page, the sent form out of history', async () => {
  worker.use(
    list([suppression()]),
    http.post<{ workspaceId: string }, SiteCreateSuppressionInput>(
      getSiteSuppressionsCreateUrl(':workspaceId'),
      recording([], suppression({ reason: 'manual' }), 201),
    ),
  )
  const { screen, router } = await renderSuppressions('/workspaces/101')
  router.history.push(`${LIST}?page=2`)
  await addSuppression(screen).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Email address/).fill('blocked@example.com')
  await dialog.getByRole('button', { name: 'Suppress' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST)
  expect(router.state.location.search).toEqual({})

  router.history.back()

  await expect.poll(() => router.state.location.search).toEqual({ page: 2 })
  expect(router.state.location.pathname).toBe(LIST)
})

test('tells a member without the permission so at the address of a new suppression', async () => {
  worker.use(
    list([suppression()]),
    getSiteWorkspacesListMockHandler([workspacePayload({ permissions: [], role: 'member' })]),
  )
  const { screen } = await renderSuppressions(NEW)

  const dialog = screen.getByRole('dialog', { name: 'Suppress' })
  await expect
    .element(dialog.getByText('An Owner or Admin of this Workspace can give it', { exact: false }))
    .toBeVisible()
  await expect.element(dialog.getByRole('textbox')).not.toBeInTheDocument()
  await expectAccessible()
})

test('a refused destination keeps the dialog open with the error under its field', async () => {
  worker.use(
    list([]),
    http.post<{ workspaceId: string }, SiteCreateSuppressionInput>(
      getSiteSuppressionsCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: { destination: 'Already suppressed' } }),
    ),
  )
  const { screen, router } = await renderSuppressions(NEW)
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Email address/).fill('x@example.com')
  await dialog.getByRole('button', { name: 'Suppress' }).click()

  await expect.element(dialog.getByText('Already suppressed')).toBeVisible()
  expect(router.state.location.pathname).toBe(NEW)
})

test('adds a suppression', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([]),
    http.post<{ workspaceId: string }, SiteCreateSuppressionInput>(
      getSiteSuppressionsCreateUrl(':workspaceId'),
      recording(bodies, suppression({ reason: 'manual' }), 201),
    ),
  )
  const { screen } = await renderSuppressions()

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
    http.post<{ workspaceId: string }, SiteCreateSuppressionInput>(
      getSiteSuppressionsCreateUrl(':workspaceId'),
      recording(bodies, suppression({ channel: 'telegram', reason: 'manual' }), 201),
    ),
  )
  const { screen } = await renderSuppressions()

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
    http.post<{ workspaceId: string }, SiteCreateSuppressionInput>(
      getSiteSuppressionsCreateUrl(':workspaceId'),
      recording(bodies, suppression({ channel: 'sms', reason: 'manual' }), 201),
    ),
  )
  const { screen } = await renderSuppressions()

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
    http.delete<{ workspaceId: string; suppressionId: string }>(
      getSiteSuppressionsDeleteUrl(':workspaceId', ':suppressionId'),
      () => {
        deleted = true
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await renderSuppressions()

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
    http.get<{ workspaceId: string }>(getSiteSuppressionsListUrl(':workspaceId'), ({ request }) => {
      const flag = new URL(request.url).searchParams.get('lifted')
      lifted.push(flag)
      const items = answerOf(listed, flag)
      return HttpResponse.json({ items, page: 1, pageSize: 20, totalItems: 1, totalPages: 1 })
    }),
  )
  const { screen } = await renderSuppressions()

  await expect.element(screen.getByText('bounced@example.com')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Lifted', exact: true }).click()

  await expect.element(screen.getByText('old@example.com')).toBeInTheDocument()
  expect(lifted).toContain('true')
  await expect.element(screen.getByRole('button', { name: 'More actions' })).not.toBeInTheDocument()
})

test('shows an error alert when the list fails to load', async () => {
  worker.use(
    http.get<{ workspaceId: string }>(getSiteSuppressionsListUrl(':workspaceId'), () =>
      siteRefusal(500, { fields: {}, form: 'boom' }),
    ),
  )
  const { screen } = await renderSuppressions()

  await expect
    .element(screen.getByRole('alert').getByText('Failed to load suppression list'))
    .toBeInTheDocument()
})

test('requests the next page when paginating', async () => {
  const pages: (string | null)[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteSuppressionsListUrl(':workspaceId'), ({ request }) => {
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
  const { screen } = await renderSuppressions()

  await expect.element(screen.getByText('bounced@example.com')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Next page' }).click()

  await expect.poll(() => pages).toContain('2')
})

test('reports a create failure', async () => {
  worker.use(
    list([]),
    http.post<{ workspaceId: string }, SiteCreateSuppressionInput>(
      getSiteSuppressionsCreateUrl(':workspaceId'),
      () => siteRefusal(400, { fields: {}, form: 'bad address' }),
    ),
  )
  const { screen } = await renderSuppressions()

  await addSuppression(screen).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Email address/).fill('x@example.com')
  await dialog.getByRole('button', { name: 'Suppress' }).click()

  await expect.element(screen.getByText('Failed to suppress address')).toBeInTheDocument()
})

test('an empty workspace has no suppressed addresses', async () => {
  worker.use(list([]))
  const { screen } = await renderSuppressions()

  await expect.element(screen.getByText('No suppressed addresses')).toBeInTheDocument()
})

test('a success that arrives after the person left does not pull them back', async () => {
  worker.use(list([]))
  const gate = requestGate()
  worker.use(
    http.post(getSiteSuppressionsCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json(suppression(), { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderSuppressions(NEW)
  const dialog = screen.getByRole('dialog', { name: 'Suppress' })
  await dialog.getByLabelText(/^Email/).fill('ann@example.com')
  await dialog.getByRole('button', { name: 'Suppress' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})
