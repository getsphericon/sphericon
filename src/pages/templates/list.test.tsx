import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { getSiteTemplatesListMockHandler } from '../../generated/site-orval/site-templates/site-templates.msw.ts'
import {
  getSiteTemplatesListUrl,
  getSiteTemplatesDeleteUrl,
} from '../../generated/site-orval/site-templates/site-templates.ts'
import { Route as templatesRoute } from '../../routes/workspaces/$workspaceId/templates/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { DEFAULT_STYLE, page, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { TemplatesListPage } from './list.tsx'

const WORKSPACE_ID = { workspaceId: '101' }
const LIST_ROUTE = routeMount(templatesRoute, WORKSPACE_ID)
const LIST_REQUEST = 'GET /site/workspaces/101/templates?page=1&pageSize=10'

const WELCOME = {
  id: testId(1),
  name: 'Welcome',
  purpose: 'marketing' as const,
  subject: 'Hello there',
  body: '',
  authors: [],
  revision: 1,
  doc: null,
  previewText: '',
  style: DEFAULT_STYLE,
  ...TIMESTAMPS,
}
const RECEIPT = {
  id: testId(2),
  name: 'Receipt',
  purpose: 'transactional' as const,
  subject: 'Your receipt',
  body: '',
  authors: [],
  revision: 1,
  doc: null,
  previewText: '',
  style: DEFAULT_STYLE,
  ...TIMESTAMPS,
}

test('lists the workspace templates', async () => {
  worker.use(getSiteTemplatesListMockHandler(page([WELCOME, RECEIPT])))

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
  let listed = [WELCOME, RECEIPT]
  worker.use(
    http.get<{ workspaceId: string }>(getSiteTemplatesListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page(listed, 2))
    }),
    http.delete<{ workspaceId: string; templateId: string }>(
      getSiteTemplatesDeleteUrl(':workspaceId', ':templateId'),
      ({ params }) => {
        deleted.push(params.templateId)
        listed = [RECEIPT]
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await renderWithRouter(<TemplatesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Welcome')).toBeInTheDocument()

  await screen
    .getByRole('row', { name: /^Welcome/ })
    .getByRole('button', { name: 'More actions' })
    .click()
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

// The list is narrowed by purpose (ADR 0255): the filter of the link goes to the server as the
// query, and the answer is what the list shows.
test('lists the templates of the purpose the link names', async () => {
  const purposes: string[][] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteTemplatesListUrl(':workspaceId'), ({ request }) => {
      purposes.push(new URL(request.url).searchParams.getAll('purpose'))
      return HttpResponse.json(page([RECEIPT]))
    }),
  )

  const { screen } = await renderWithRouter(
    <TemplatesListPage />,
    withSearch(LIST_ROUTE, { purpose: JSON.stringify(['transactional']) }),
  )

  await expect.element(screen.getByText('Your receipt')).toBeInTheDocument()
  expect(purposes).toEqual([['transactional']])
  await expect.element(screen.getByRole('cell', { name: 'Transactional' })).toBeInTheDocument()
})
