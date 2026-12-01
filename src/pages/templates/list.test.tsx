import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { handleSiteTemplatesDelete, handleSiteTemplatesList } from '../../generated/site/msw.gen.ts'
import { Route as templatesRoute } from '../../routes/workspaces/$workspaceId/templates/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, TIMESTAMPS, testId } from '../../test/payloads.ts'
import { requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { TemplatesListPage } from './list.tsx'

const WORKSPACE_ID = { workspaceId: 'TestWs01' }
const LIST_ROUTE = routeMount(templatesRoute, WORKSPACE_ID)
const LIST_REQUEST = 'GET /site/workspaces/TestWs01/templates?page=1&pageSize=10'

const WELCOME = {
  id: testId(1),
  name: 'Welcome',
  subject: 'Hello there',
  body: '',
  authors: [],
  revision: 1,
  doc: null,
  editorVersion: null,
  ...TIMESTAMPS,
}
const RECEIPT = {
  id: testId(2),
  name: 'Receipt',
  subject: 'Your receipt',
  body: '',
  authors: [],
  revision: 1,
  doc: null,
  editorVersion: null,
  ...TIMESTAMPS,
}

test('lists the workspace templates', async () => {
  worker.use(handleSiteTemplatesList({ body: page([WELCOME, RECEIPT], 2) }))

  const { screen } = await renderWithRouter(<TemplatesListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('Welcome')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('Hello there')).toBeInTheDocument()
  await expect.element(screen.getByText('Receipt', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByText('Your receipt')).toBeInTheDocument()
})

test('deleting a template asks for confirmation, deletes it and refreshes the list', async () => {
  const deleted: string[] = []
  const listRequests: string[] = []
  worker.use(
    handleSiteTemplatesList(({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page(deleted.length > 0 ? [RECEIPT] : [WELCOME, RECEIPT], 2))
    }),
    handleSiteTemplatesDelete(({ params }) => {
      deleted.push(params.id)
      return new HttpResponse(null, { status: 204 })
    }),
  )

  const { screen } = await renderWithRouter(<TemplatesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Welcome')).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).first().click()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  expect(deleted).toEqual([])
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleted).toEqual([testId(1)])
  await expect.element(screen.getByText('Template deleted')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.element(screen.getByText('Welcome')).not.toBeInTheDocument()
})
