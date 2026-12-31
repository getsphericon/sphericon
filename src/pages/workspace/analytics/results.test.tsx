import { HttpResponse, http } from 'msw'
import { expect, test } from 'vitest'

import type {
  SiteWorkspaceResource,
  SiteWorkspaceResultInput,
  SiteWorkspaceResultResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsPropertyKeysMockHandler,
} from '../../../generated/site-orval/site-events/site-events.msw.ts'
import {
  getSiteWorkspaceResultsListMockHandler,
  getSiteWorkspaceResultsSuggestionsMockHandler,
} from '../../../generated/site-orval/site-workspace-results/site-workspace-results.msw.ts'
import {
  getSiteWorkspaceResultsCreateUrl,
  getSiteWorkspaceResultsDeleteUrl,
  getSiteWorkspaceResultsReorderUrl,
} from '../../../generated/site-orval/site-workspace-results/site-workspace-results.ts'
import { getSiteWorkspacesListMockHandler } from '../../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as resultsRoute } from '../../../routes/workspaces/$workspaceId/analytics/results.tsx'
import { Route as newResultRoute } from '../../../routes/workspaces/$workspaceId/analytics/results/new.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { worker } from '../../../test/worker.ts'
import { NewResultModal } from './NewResultModal.tsx'
import { ResultsPage } from './results.tsx'

const ROUTE = routeMount(resultsRoute, { workspaceId: '101' })

const owner = workspacePayload({ permissions: ['results:manage'] })

const result = (id: string, name: string, action: string): SiteWorkspaceResultResource => ({
  id,
  name,
  matcher: { selection: { kind: 'customer', action } },
  counting: null,
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
})

const TRIAL = result('1', 'Trial', 'trial_started')
const DEMO = result('2', 'Demo', 'demo_booked')

async function render(workspace: SiteWorkspaceResource) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace]),
    getSiteEventsActionsMockHandler({ actions: [], messageActions: [] }),
    getSiteEventsPropertyKeysMockHandler({ keys: [] }),
  )
  return renderWithRouter(<ResultsPage />, {
    ...ROUTE,
    destinations: [{ route: newResultRoute, ui: <NewResultModal /> }],
  })
}

const serves = (items: SiteWorkspaceResultResource[], goals: string[] = []) => [
  getSiteWorkspaceResultsListMockHandler({ items }),
  getSiteWorkspaceResultsSuggestionsMockHandler({
    items: goals.map((action) => ({ selection: { kind: 'customer', action } })),
  }),
]

test('a suggested goal fills the form, and nothing is added until it is saved', async () => {
  const added: SiteWorkspaceResultInput[] = []
  worker.use(
    ...serves([], ['payment_succeeded']),
    http.post<{ workspaceId: string }, SiteWorkspaceResultInput>(
      getSiteWorkspaceResultsCreateUrl(':workspaceId'),
      async ({ request }) => {
        added.push(await request.json())
        return HttpResponse.json({ id: '9' }, { status: 201 })
      },
    ),
  )
  const { screen } = await render(owner)

  await screen.getByRole('link', { name: 'payment_succeeded' }).click()

  const dialog = screen.getByRole('dialog', { name: 'Add Result' })
  await expect
    .element(dialog.getByRole('combobox', { name: /^Event/ }))
    .toHaveValue('payment_succeeded')
  expect(added).toEqual([])

  await dialog.getByLabelText(/^Name/).fill('Paid')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => added)
    .toEqual([
      { name: 'Paid', matcher: { selection: { kind: 'customer', action: 'payment_succeeded' } } },
    ])
  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  await expectAccessible()
})

test('moves a Result and removes it after a confirmation', async () => {
  const orders: string[][] = []
  const removed: string[] = []
  worker.use(
    ...serves([TRIAL, DEMO]),
    http.put<{ workspaceId: string }, { ids: string[] }>(
      getSiteWorkspaceResultsReorderUrl(':workspaceId'),
      async ({ request }) => {
        const body = await request.json()
        orders.push(body.ids)
        return new HttpResponse(null, { status: 204 })
      },
    ),
    http.delete<{ workspaceId: string; resultId: string }>(
      getSiteWorkspaceResultsDeleteUrl(':workspaceId', ':resultId'),
      ({ params }) => {
        removed.push(params.resultId)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )
  const { screen } = await render(owner)
  const row = screen.getByRole('row', { name: /Demo/ })

  await row.getByRole('button').last().click()
  await screen.getByRole('menuitem', { name: 'Move up' }).click()
  await expect.poll(() => orders).toEqual([['2', '1']])

  await row.getByRole('button').last().click()
  await screen.getByRole('menuitem', { name: 'Remove' }).click()
  const confirmation = screen.getByRole('dialog', { name: 'Remove Result' })
  await expect
    .element(confirmation.getByText('Its figures go from the reports. Its Events stay.'))
    .toBeVisible()
  await confirmation.getByRole('button', { name: 'Remove' }).click()
  await expect.poll(() => removed).toEqual(['2'])
  await expectAccessible()
})

test('warns before a changed Event is saved that the past is counted anew', async () => {
  worker.use(...serves([TRIAL]))
  const { screen } = await render(owner)

  await screen.getByRole('button', { name: 'Trial' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Edit Result' })
  const warning = dialog.getByText(
    'Saving this change counts every past figure of this Result anew.',
  )
  await dialog.getByLabelText(/^Name/).fill('Trial of Pro')
  await expect.element(warning).not.toBeInTheDocument()

  await dialog.getByRole('combobox', { name: /^Event/ }).fill('call_booked')

  await expect.element(warning).toBeVisible()
  await expectAccessible()
})
