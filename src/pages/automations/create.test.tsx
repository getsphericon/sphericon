import { http } from 'msw'
import { expect, test, vi } from 'vitest'

import type { CreateAutomationInput } from '../../generated/site-orval/models.ts'
import { getSiteAutomationsCreateUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { Route as automationsEditRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/edit.tsx'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { testId } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { AutomationCreateModal } from './create.tsx'

const WORKSPACE_ID = { workspaceId: '101' }
const CREATE_ROUTE = routeMount(automationsRoute, WORKSPACE_ID)
const onClose = vi.fn<() => void>()
const NOW = '2026-01-01T00:00:00Z'

test('creating an automation sends the name as typed, which the server trims, and the default trigger, then opens the builder', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, CreateAutomationInput>(
      getSiteAutomationsCreateUrl(':workspaceId'),
      recording(
        bodies,
        {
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
        },
        201,
      ),
    ),
  )

  const { screen, router } = await renderWithRouter(
    <AutomationCreateModal opened onClose={onClose} />,
    CREATE_ROUTE,
  )
  await expect.element(screen.getByText('New automation')).toBeInTheDocument()
  await expectAccessible()

  await screen.getByLabelText('Name', { exact: false }).fill('  Welcome  ')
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

  const { screen } = await renderWithRouter(
    <AutomationCreateModal opened onClose={onClose} />,
    CREATE_ROUTE,
  )

  await screen.getByLabelText('Name', { exact: false }).fill('Opens')
  await screen.getByRole('button', { name: 'Continue' }).click()

  await expect.element(screen.getByText('Failed to save automation')).toBeInTheDocument()
})
