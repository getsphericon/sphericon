import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  getSiteOnsiteFormsListMockHandler,
  getSiteOnsiteFormsGetMockHandler,
} from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.msw.ts'
import { getSiteOnsiteFormsCreateUrl } from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/onsite-forms.tsx'
import { Route as newRoute } from '../../routes/workspaces/$workspaceId/onsite-forms/new.tsx'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { leaveBeforeAnswer } from '../../test/leaveBeforeAnswer.ts'
import { page, testId } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, routePath } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { NewOnsiteFormModal } from './create.tsx'
import { OnsiteFormsListPage } from './list.tsx'

const form = { id: testId(9), name: 'Newsletter', format: 'popup', revision: 1 } as const

const LIST = routePath(listRoute, { workspaceId: '101' })
const NEW = routePath(newRoute, { workspaceId: '101' })

async function renderForms(initialPath = LIST) {
  worker.use(
    getSiteOnsiteFormsListMockHandler(page([])),
    getSiteOnsiteFormsGetMockHandler({
      ...form,
      purpose: 'capture',
      activityState: 'inactive',
      liveVersion: null,
      draftVersion: 1,
      archivedAt: null,
      liveSegment: null,
    }),
  )
  return renderWithRouter(<OnsiteFormsListPage />, {
    ...routeMount(listRoute, { workspaceId: '101' }),
    initialPath,
    destinations: [{ route: newRoute, ui: <NewOnsiteFormModal /> }],
  })
}

test('a created form opens its editor, and Back does not return to the sent form', async () => {
  worker.use(http.post(getSiteOnsiteFormsCreateUrl('101'), () => HttpResponse.json(form)))
  const { screen, router } = await renderForms()
  await screen.getByRole('link', { name: 'Add on-site form' }).first().click()
  await screen.getByRole('textbox', { name: 'Name' }).fill('Newsletter')
  await expectAccessible()
  await screen.getByRole('button', { name: 'Continue' }).click()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(editRoute, { workspaceId: '101', onsiteFormId: testId(9) }).initialPath)

  router.history.back()

  await expect.poll(() => router.state.location.pathname).toBe(LIST)
})

test('a success that arrives after the person left does not pull them back', async () => {
  const gate = requestGate()
  worker.use(
    http.post(getSiteOnsiteFormsCreateUrl('101'), async () => {
      await gate.hold()
      return HttpResponse.json(form)
    }),
  )
  const { screen, router, queryClient } = await renderForms(NEW)
  await screen.getByRole('textbox', { name: 'Name' }).fill('Newsletter')
  await screen.getByRole('button', { name: 'Continue' }).click()
  await leaveBeforeAnswer({ gate, router, queryClient })
  expect(router.state.location.pathname).toBe('/elsewhere')
})
