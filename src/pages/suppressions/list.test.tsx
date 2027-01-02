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
} from '../../generated/site-orval/site-suppressions/site-suppressions.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as suppressionsRoute } from '../../routes/workspaces/$workspaceId/suppressions.tsx'
import { Route as newSuppressionRoute } from '../../routes/workspaces/$workspaceId/suppressions/new.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import { testId, TIMESTAMPS, workspace as workspacePayload } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, routePath, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { NewSuppressionModal, SuppressionsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(suppressionsRoute, { workspaceId: '101' })
const LIST = LIST_ROUTE.initialPath
const NEW = routePath(newSuppressionRoute, { workspaceId: '101' })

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

  // The confirmation names the record as its row does.
  await screen
    .getByRole('row', { name: /Erased number/ })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Lift' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Lift suppression' })
  await expect.element(dialog.getByText('Erased number', { exact: true })).toBeVisible()
  expect(screen.getByText(hash).query()).toBeNull()
})

test('a suppressed destination is sent and closes the dialog on the first page, the sent form out of history', async () => {
  const bodies: unknown[] = []
  worker.use(
    list([suppression()]),
    http.post<{ workspaceId: string }, SiteCreateSuppressionInput>(
      getSiteSuppressionsCreateUrl(':workspaceId'),
      recording(bodies, suppression({ reason: 'manual' }), 201),
    ),
  )
  const { screen, router } = await renderSuppressions('/workspaces/101')
  router.history.push(withSearch(LIST_ROUTE, { page: '2' }).initialPath)
  await addSuppression(screen).click()
  const dialog = screen.getByRole('dialog')
  await dialog.getByLabelText(/^Email address/).fill('blocked@example.com')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Suppress' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([{ channel: 'email', destination: 'blocked@example.com' }])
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
  const dialog = screen.getByRole('dialog', { name: 'Lift suppression' })
  await expect.element(dialog.getByText('bounced@example.com', { exact: true })).toBeVisible()
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Lift' }).click()

  await expect.poll(() => deleted).toBe(true)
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
  await dialog.getByRole('textbox', { name: /^Email/ }).fill('ann@example.com')
  await dialog.getByRole('button', { name: 'Suppress' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})
