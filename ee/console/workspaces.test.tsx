import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { StaffPermission } from '#core/generated/staff-orval/models.ts'
import { expectAccessible } from '#core/test/expectAccessible.ts'
import { page } from '#core/test/payloads.ts'
import { staffProblem as problem } from '#core/test/problem.ts'
import { renderWithRouter } from '#core/test/renderWithRouter.tsx'
import { routeMount } from '#core/test/routeMount.ts'
import { signedInStaff } from '#core/test/staffSession.ts'
import { worker } from '#core/test/worker.ts'

import type { StaffWorkspaceResource, StaffSuspendInput } from './generated/staffee-orval/models.ts'
import { getStaffWorkspacesListMockHandler } from './generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.msw.ts'
import {
  getStaffWorkspacesListUrl,
  getStaffWorkspacesSuspendUrl,
} from './generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import { Route as consoleWorkspaceRoute } from './routes/console/_authed/_enterprise/workspaces.$workspaceId.tsx'
import { Route as consoleWorkspacesRoute } from './routes/console/_authed/_enterprise/workspaces.index.tsx'
import { ConsoleWorkspacesPage } from './workspaces.tsx'

const HOME = routeMount(consoleWorkspacesRoute)

beforeEach(() => {
  worker.use(signedInStaff([StaffPermission.workspacesread]))
})

function workspace(over: Partial<StaffWorkspaceResource> = {}): StaffWorkspaceResource {
  return {
    id: '1',
    name: 'Acme',
    createdAt: '2026-01-01T00:00:00Z',
    exempt: false,
    warned: false,
    reasons: [],
    discardedAt: null,
    erasedAt: null,
    suspension: null,
    ...over,
  }
}

test('lists workspaces with their suspension state', async () => {
  worker.use(
    getStaffWorkspacesListMockHandler(
      page([
        workspace(),
        workspace({
          id: '5',
          name: 'Hooli',
          suspension: {
            at: '2026-02-01T00:00:00Z',
            actor: { kind: 'staff', id: 'op-fixture' },
            reason: 'abuse report',
          },
        }),
      ]),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)

  await expect.element(screen.getByRole('cell', { name: '1', exact: true })).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByRole('cell', { name: '5', exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Suspended', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Active', { exact: true })).toBeInTheDocument()
})

test('searching sends the text to the API as id or name', async () => {
  const searches: (string | null)[] = []
  worker.use(
    http.get(getStaffWorkspacesListUrl(), ({ request }) => {
      searches.push(new URL(request.url).searchParams.get('search'))
      return HttpResponse.json(page([workspace()]))
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)

  await screen.getByLabelText('Search by id or name').fill('hoo')

  await expect.poll(() => searches).toContain('hoo')
})

test('a warned and an exempt workspace say so next to their state', async () => {
  worker.use(
    getStaffWorkspacesListMockHandler(
      page([
        workspace({ id: '2', name: 'Globex', warned: true }),
        workspace({ id: '8', name: 'Kramerica', exempt: true }),
      ]),
    ),
  )

  const { screen } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)

  // Each in its own row: the Review filter offers a Warned of its own.
  await expect
    .element(screen.getByRole('row', { name: /Globex/ }).getByText('Warned', { exact: true }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('row', { name: /Kramerica/ }).getByText('Exempt', { exact: true }))
    .toBeInTheDocument()
})

test('choosing a review state sends it to the API', async () => {
  const reviews: (string | null)[] = []
  worker.use(
    http.get(getStaffWorkspacesListUrl(), ({ request }) => {
      reviews.push(new URL(request.url).searchParams.get('review'))
      return HttpResponse.json(page([workspace()]))
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)

  await screen.getByRole('button', { name: 'Review', exact: true }).click()
  await screen.getByRole('checkbox', { name: 'Frozen by the detector' }).click()

  await expect.poll(() => reviews).toContain('systemFrozen')
})

test('a listed workspace names each reason and when it last happened', async () => {
  worker.use(
    getStaffWorkspacesListMockHandler(
      page([
        workspace({
          id: '2',
          name: 'Globex',
          reasons: [
            { kind: 'volumeJump', at: '2026-02-03T10:00:00Z' },
            { kind: 'bounceHeld', at: '2026-02-01T10:00:00Z' },
          ],
        }),
        workspace({ id: '3', name: 'Initech' }),
      ]),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)

  const row = screen.getByRole('row', { name: /Globex/ })
  await expect.element(row.getByText("A jump in a sending domain's volume")).toBeInTheDocument()
  await expect.element(row.getByText('A broadcast held for its bounces')).toBeInTheDocument()
  await expect
    .element(
      screen.getByRole('row', { name: /Initech/ }).getByText('A broadcast held for its bounces'),
    )
    .not.toBeInTheDocument()
})

test('choosing a reason filter sends it to the API', async () => {
  const reviews: (string | null)[] = []
  worker.use(
    http.get(getStaffWorkspacesListUrl(), ({ request }) => {
      reviews.push(new URL(request.url).searchParams.get('review'))
      return HttpResponse.json(page([workspace()]))
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)

  await screen.getByRole('button', { name: 'Review', exact: true }).click()
  await screen.getByRole('checkbox', { name: 'Sender rejections' }).click()

  await expect.poll(() => reviews).toContain('senderRejections')
})

test('opening a row navigates to the workspace', async () => {
  worker.use(getStaffWorkspacesListMockHandler(page([workspace({ id: 'Seven007' })])))
  const { screen, router } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)

  await screen.getByText('Seven007', { exact: true }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(consoleWorkspaceRoute, { workspaceId: 'Seven007' }).initialPath)
})

test('the row menu suspends the selected workspace after confirmation', async () => {
  const selected = workspace({ id: '5', name: 'Hooli', exempt: true })
  const suspension = {
    at: '2026-02-01T00:00:00Z',
    actor: { kind: 'staff', id: 'op-fixture' },
    reason: 'abuse report',
  } as const
  let record = selected
  const suspended: unknown[] = []
  worker.use(
    signedInStaff(),
    http.get(getStaffWorkspacesListUrl(), () => HttpResponse.json(page([workspace(), record]))),
    http.post<{ workspaceId: string }, StaffSuspendInput>(
      getStaffWorkspacesSuspendUrl(':workspaceId'),
      async ({ params, request }) => {
        suspended.push({ id: params.workspaceId, body: await request.json() })
        record = { ...selected, suspension }
        return HttpResponse.json({ changed: true })
      },
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)
  const row = screen.getByRole('row', { name: /Hooli/ })

  await row.getByRole('button', { name: 'More actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'View' }))
    .toHaveAttribute('href', routeMount(consoleWorkspaceRoute, { workspaceId: '5' }).initialPath)
  await expect.element(screen.getByRole('menuitem', { name: 'Police again' })).toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Suspend sending' }).click()

  const dialog = screen.getByRole('dialog')
  await dialog.getByRole('textbox', { name: /Reason/ }).fill('abuse report')
  await expectAccessible()
  expect(suspended).toEqual([])
  await dialog.getByRole('button', { name: 'Suspend sending' }).click()

  await expect.poll(() => suspended).toEqual([{ id: '5', body: { reason: 'abuse report' } }])
  await expect.element(row.getByText('Suspended', { exact: true })).toBeInTheDocument()
  await row.getByRole('button', { name: 'More actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Lift suspension' }))
    .toBeInTheDocument()
})

test('the row menu offers only the actions granted for the current Workspace state', async () => {
  worker.use(
    signedInStaff([StaffPermission.workspacesread, StaffPermission.workspace_sendingsuspend]),
    getStaffWorkspacesListMockHandler(
      page([
        workspace(),
        workspace({
          id: '5',
          name: 'Hooli',
          exempt: true,
          suspension: {
            at: '2026-02-01T00:00:00Z',
            actor: { kind: 'staff', id: 'op-fixture' },
            reason: 'abuse report',
          },
        }),
      ]),
    ),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)
  const acme = screen.getByRole('row', { name: /Acme/ })
  const hooli = screen.getByRole('row', { name: /Hooli/ })

  await acme.getByRole('button', { name: 'More actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Suspend sending' }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Exempt from detector' }))
    .not.toBeInTheDocument()

  await userEvent.keyboard('{Escape}')
  await hooli.getByRole('button', { name: 'More actions' }).click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'View' }))
    .toHaveAttribute('href', routeMount(consoleWorkspaceRoute, { workspaceId: '5' }).initialPath)
  await expect
    .element(screen.getByRole('menuitem', { name: 'Lift suspension' }))
    .not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('menuitem', { name: 'Police again' }))
    .not.toBeInTheDocument()
})

test('a failed load shows the error', async () => {
  worker.use(http.get(getStaffWorkspacesListUrl(), () => problem(500, { detail: 'boom' })))
  const { screen } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)

  await expect.element(screen.getByText('boom')).toBeInTheDocument()
})
