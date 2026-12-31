import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { CreateAutomationInput } from '../../generated/site-orval/models.ts'
import { getSiteAutomationsListMockHandler } from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteAutomationsCreateUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations.tsx'
import { Route as newAutomationRoute } from '../../routes/workspaces/$workspaceId/automations/new.tsx'
import { Route as automationsEditRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/edit.tsx'
import { draftAutomation } from '../../test/automationEditor.tsx'
import { WAYS_TO_CLOSE } from '../../test/closeModal.ts'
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

async function renderAutomations(initialPath = NEW) {
  worker.use(getSiteAutomationsListMockHandler(page([])))
  return renderWithRouter(<AutomationsListPage />, {
    ...LIST_ROUTE,
    initialPath,
    destinations: [{ route: newAutomationRoute, ui: <NewAutomationModal /> }],
  })
}

const created = {
  ...draftAutomation([], {
    name: 'Welcome',
    trigger: {
      kind: 'event',
      selection: { kind: 'system', action: 'contact.created' },
      entryPolicy: 'once',
      cooldownHours: 1,
      enrollmentKey: '',
    },
  }),
  id: testId(7),
}

test('creating an automation sends the name as typed, which the server trims, and the default trigger, opens the builder, and Back does not return to the sent form', async () => {
  const bodies: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, CreateAutomationInput>(
      getSiteAutomationsCreateUrl(':workspaceId'),
      recording(bodies, created, 201),
    ),
  )

  const { screen, router } = await renderAutomations(LIST)
  await screen.getByRole('link', { name: 'Add automation' }).first().click()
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

  router.history.back()

  await expect.poll(() => router.state.location.pathname).toBe(LIST)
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

test.each(WAYS_TO_CLOSE)(
  '%s asks before it drops the name typed in the new automation',
  async (_, close) => {
    const { screen, router } = await renderAutomations()
    const dialog = screen.getByRole('dialog', { name: 'New automation' })
    const name = dialog.getByLabelText('Name', { exact: false })
    const question = screen.getByRole('dialog', { name: 'Leave without saving?' })
    await name.fill('Half typed')

    await close(screen, dialog)
    await question.getByRole('button', { name: 'Keep editing' }).click()
    await expect.element(question).not.toBeInTheDocument()
    await expect.element(name).toHaveValue('Half typed')

    await close(screen, dialog)
    await question.getByRole('button', { name: 'Leave' }).click()
    await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
    expect(router.state.location.pathname).toBe(LIST)
  },
)

test.each(WAYS_TO_CLOSE)('%s closes an untouched new automation at once', async (_, close) => {
  const { screen, router } = await renderAutomations()
  const dialog = screen.getByRole('dialog', { name: 'New automation' })
  const name = dialog.getByLabelText('Name', { exact: false })
  await name.fill('Half typed')
  await name.fill('')

  await close(screen, dialog)

  await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
  expect(router.state.location.pathname).toBe(LIST)
})
