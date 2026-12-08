import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { handleStaffWorkspacesList } from '../generated/staffee/msw.gen.ts'
import type { StaffWorkspaceResource } from '../generated/staffee/types.gen.ts'
import { Route as consoleWorkspaceRoute } from '../routes/console/_authed/_enterprise/workspaces.$workspaceId.tsx'
import { Route as consoleWorkspacesRoute } from '../routes/console/_authed/_enterprise/workspaces.index.tsx'
import { expectAccessible } from '../test/expectAccessible.ts'
import { page } from '../test/payloads.ts'
import { problem } from '../test/problem.ts'
import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { routeMount } from '../test/routeMount.ts'
import { worker } from '../test/worker.ts'
import { ConsoleWorkspacesPage } from './workspaces.tsx'

const HOME = routeMount(consoleWorkspacesRoute)

function workspace(over: Partial<StaffWorkspaceResource> = {}): StaffWorkspaceResource {
  return {
    id: '1',
    name: 'Acme',
    createdAt: '2026-01-01T00:00:00Z',
    exempt: false,
    warned: false,
    discardedAt: null,
    erasedAt: null,
    suspension: null,
    ...over,
  }
}

test('lists workspaces with their suspension state', async () => {
  worker.use(
    handleStaffWorkspacesList({
      body: page([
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
    }),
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
    handleStaffWorkspacesList(({ request }) => {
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
    handleStaffWorkspacesList({
      body: page([
        workspace({ id: '2', name: 'Globex', warned: true }),
        workspace({ id: '8', name: 'Kramerica', exempt: true }),
      ]),
    }),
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
    handleStaffWorkspacesList(({ request }) => {
      reviews.push(new URL(request.url).searchParams.get('review'))
      return HttpResponse.json(page([workspace()]))
    }),
  )
  const { screen } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)

  await screen.getByRole('button', { name: 'Review', exact: true }).click()
  await screen.getByRole('checkbox', { name: 'Frozen by the detector' }).click()

  await expect.poll(() => reviews).toContain('systemFrozen')
})

test('opening a row navigates to the workspace', async () => {
  worker.use(handleStaffWorkspacesList({ body: page([workspace({ id: 'Seven007' })]) }))
  const { screen, router } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)

  await screen.getByText('Seven007', { exact: true }).click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(consoleWorkspaceRoute, { workspaceId: 'Seven007' }).initialPath)
})

test('a failed load shows the error', async () => {
  worker.use(handleStaffWorkspacesList(() => problem(500, { detail: 'boom' })))
  const { screen } = await renderWithRouter(<ConsoleWorkspacesPage />, HOME)

  await expect.element(screen.getByText('boom')).toBeInTheDocument()
})
