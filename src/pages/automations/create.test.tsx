import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { getSiteAutomationsListMockHandler } from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteAutomationsCreateUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations.tsx'
import { Route as newAutomationRoute } from '../../routes/workspaces/$workspaceId/automations/new.tsx'
import { draftAutomation } from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import { page, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { NewAutomationModal } from './create.tsx'
import { AutomationsListPage } from './list.tsx'

const WORKSPACE_ID = { workspaceId: '101' }
const LIST_ROUTE = routeMount(automationsRoute, WORKSPACE_ID)
const NEW = '/workspaces/101/automations/new'

async function renderAutomations() {
  worker.use(getSiteAutomationsListMockHandler(page([])))
  return renderWithRouter(<AutomationsListPage />, {
    ...LIST_ROUTE,
    initialPath: NEW,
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
  await expectAccessible()
  await screen.getByRole('button', { name: 'Continue' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})
