import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { CreateAutomationInput } from '../../generated/site-orval/models.ts'
import { getSiteAutomationsListMockHandler } from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteAutomationsCreateUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations.tsx'
import { Route as newAutomationRoute } from '../../routes/workspaces/$workspaceId/automations/new.tsx'
import { Route as automationsEditRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import { page, testId } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { NewAutomationModal } from './create.tsx'
import { AutomationsListPage } from './list.tsx'

const WORKSPACE_ID = { workspaceId: '101' }
const LIST_ROUTE = routeMount(automationsRoute, WORKSPACE_ID)
const LIST = '/workspaces/101/automations'
const NEW = `${LIST}/new`
const NOW = '2026-01-01T00:00:00Z'

async function renderAutomations(initialPath = NEW) {
  worker.use(getSiteAutomationsListMockHandler(page([])))
  return renderWithRouter(<AutomationsListPage />, {
    ...LIST_ROUTE,
    initialPath,
    destinations: [{ route: newAutomationRoute, ui: <NewAutomationModal /> }],
  })
}

const created = {
  id: testId(7),
  name: 'Welcome',
  status: 'inactive',
  trigger: {
    kind: 'event',
    selection: { kind: 'system', action: 'contact.created' },
    entryPolicy: 'once',
    cooldownHours: 1,
    enrollmentKey: '',
  },
  steps: [],
  createdAt: NOW,
  updatedAt: NOW,
}

test('Add, in the header and in the empty list, leads to the address of a new automation', async () => {
  const { screen, router } = await renderAutomations(`${LIST}?page=2`)
  await expect.element(screen.getByText('No automations')).toBeVisible()

  const links = screen.getByRole('link', { name: 'Add automation' })
  await expect.element(links.first()).toHaveAttribute('href', `${NEW}?page=2`)
  await expect.element(links.last()).toHaveAttribute('href', `${NEW}?page=2`)
  await links.last().click()

  await expect.element(screen.getByRole('dialog', { name: 'New automation' })).toBeVisible()
  expect(router.state.location.pathname).toBe(NEW)
  expect(router.state.location.search).toMatchObject({ page: 2 })
})

test('Cancel returns to the list as it was searched', async () => {
  const { screen, router } = await renderAutomations(`${NEW}?search=welcome&page=2`)
  await screen.getByRole('dialog').getByLabelText('Name', { exact: false }).fill('Half typed')

  await screen.getByRole('button', { name: 'Cancel' }).click()

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST)
  expect(router.state.location.search).toEqual({ search: 'welcome', page: 2 })
})

test('Back after an automation is created does not return to the sent form', async () => {
  worker.use(
    http.post<{ workspaceId: string }, CreateAutomationInput>(
      getSiteAutomationsCreateUrl(':workspaceId'),
      recording([], created, 201),
    ),
  )
  const { screen, router } = await renderAutomations(LIST)
  await screen.getByRole('link', { name: 'Add automation' }).first().click()
  await screen.getByRole('dialog').getByLabelText('Name', { exact: false }).fill('Welcome')
  await screen.getByRole('button', { name: 'Continue' }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      routeMount(automationsEditRoute, { ...WORKSPACE_ID, automationId: testId(7) }).initialPath,
    )

  router.history.back()

  await expect.poll(() => router.state.location.pathname).toBe(LIST)
})

test('creating an automation sends the name as typed, which the server trims, and the default trigger, then opens the builder', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, CreateAutomationInput>(
      getSiteAutomationsCreateUrl(':workspaceId'),
      recording(bodies, created, 201),
    ),
  )

  const { screen, router } = await renderAutomations()
  await expect.element(screen.getByText('New automation')).toBeInTheDocument()
  await expectAccessible()

  await screen.getByRole('dialog').getByLabelText('Name', { exact: false }).fill('  Welcome  ')
  await screen.getByRole('button', { name: 'Continue' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: '  Welcome  ',
        trigger: { kind: 'event', selection: { kind: 'system', action: 'contact.created' } },
      },
    ])
  await expect.element(screen.getByText('Automation created')).toBeInTheDocument()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(
      routeMount(automationsEditRoute, { ...WORKSPACE_ID, automationId: testId(7) }).initialPath,
    )
})

test('a refused create shows an error toast', async () => {
  worker.use(
    http.post<{ workspaceId: string }, CreateAutomationInput>(
      getSiteAutomationsCreateUrl(':workspaceId'),
      () => siteRefusal(500),
    ),
  )

  const { screen } = await renderAutomations()

  await screen.getByRole('dialog').getByLabelText('Name', { exact: false }).fill('Opens')
  await screen.getByRole('button', { name: 'Continue' }).click()

  await expect.element(screen.getByText('Failed to save automation')).toBeInTheDocument()
})

test('a success that arrives after the person left does not pull them back', async () => {
  const gate = requestGate()
  worker.use(
    http.post(getSiteAutomationsCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json(created, { status: 201 })
    }),
  )
  const { screen, router, queryClient } = await renderAutomations()
  await screen.getByRole('dialog').getByLabelText('Name', { exact: false }).fill('Welcome')
  await screen.getByRole('button', { name: 'Continue' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})
