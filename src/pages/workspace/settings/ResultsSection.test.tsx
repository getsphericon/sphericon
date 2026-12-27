import { Outlet } from '@tanstack/react-router'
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
import { Route as generalLayoutRoute } from '../../../routes/workspaces/$workspaceId/settings/_general.tsx'
import { Route as generalRoute } from '../../../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import { Route as newResultRoute } from '../../../routes/workspaces/$workspaceId/settings/_general/results/new.tsx'
import { expectAccessible } from '../../../test/expectAccessible.ts'
import { workspace as workspacePayload } from '../../../test/payloads.ts'
import { renderWithRouter } from '../../../test/renderWithRouter.tsx'
import { routeMount } from '../../../test/routeMount.ts'
import { siteRefusal } from '../../../test/siteRefusal.ts'
import { worker } from '../../../test/worker.ts'
import { NewResultModal } from './NewResultModal.tsx'
import { ResultsSection } from './ResultsSection.tsx'

const ROUTE = routeMount(generalLayoutRoute, { workspaceId: '101' })

const owner = workspacePayload({ permissions: ['results:manage'] })
const member = workspacePayload({ permissions: [] })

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
  return await renderWithRouter(
    <>
      <ResultsSection workspace={workspace} />
      <Outlet />
    </>,
    {
      ...ROUTE,
      // The index route is what makes the pathless layout answer the settings' own address.
      destinations: [
        { route: generalRoute, ui: <span /> },
        { route: newResultRoute, ui: <NewResultModal /> },
      ],
    },
  )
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
        return HttpResponse.json(
          { result: result('9', 'Paid', 'payment_succeeded') },
          { status: 201 },
        )
      },
    ),
  )
  const { screen } = await render(owner)

  await expect
    .element(screen.getByText('Add the first Result: the Event your messages are for.'))
    .toBeVisible()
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

test('an order Event says that only the server is counted', async () => {
  worker.use(...serves([TRIAL]))
  const { screen } = await render(owner)

  await screen.getByRole('link', { name: 'Add Result' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add Result' })
  const action = dialog.getByRole('combobox', { name: /^Event/ })
  const hint = dialog.getByText(
    'Only the order Events your server reports are counted, not those the tracker sends.',
  )
  await action.fill('trial_started')
  await expect.element(hint).not.toBeInTheDocument()

  await action.fill('Order Completed')

  await expect.element(hint).toBeVisible()
})

test('a refusal of the server shows at its field', async () => {
  worker.use(
    ...serves([TRIAL]),
    http.post(getSiteWorkspaceResultsCreateUrl(':workspaceId'), () =>
      siteRefusal(422, { fields: { name: 'Another Result already has this name.' } }),
    ),
  )
  const { screen } = await render(owner)

  await screen.getByRole('link', { name: 'Add Result' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Add Result' })
  await dialog.getByLabelText(/^Name/).fill('Trial')
  await dialog.getByRole('combobox', { name: /^Event/ }).fill('trial_started')
  await dialog.getByRole('button', { name: 'Save' }).click()

  await expect.element(dialog.getByText('Another Result already has this name.')).toBeVisible()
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

test('a Member reads the list and each matcher, with no controls', async () => {
  worker.use(...serves([TRIAL]))
  const { screen } = await render(member)

  await screen.getByRole('button', { name: 'Trial' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Trial' })
  await expect
    .element(dialog.getByRole('combobox', { name: /^Event/ }))
    .toHaveValue('trial_started')
  await expect.element(dialog.getByLabelText(/^Name/)).toBeDisabled()
  await expect.element(dialog.getByRole('button', { name: 'Save' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Add Result' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('a full list says so in place of Add', async () => {
  worker.use(
    ...serves(Array.from({ length: 20 }, (_, i) => result(String(i), `R${String(i)}`, 'e'))),
  )
  const { screen } = await render(owner)

  await expect
    .element(screen.getByText(/The list is full: it holds up to 20 Results/))
    .toBeVisible()
  await expect.element(screen.getByRole('link', { name: 'Add Result' })).not.toBeInTheDocument()
  await expectAccessible()
})

test('a Result being counted over the past says how far it is', async () => {
  worker.use(...serves([{ ...TRIAL, counting: 0.4 }, DEMO]))
  const { screen } = await render(owner)

  await expect
    .element(screen.getByRole('row', { name: /Trial/ }).getByText('Still being counted, 40%'))
    .toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /Demo/ }).getByText(/Still being counted/))
    .not.toBeInTheDocument()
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
