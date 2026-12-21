import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { getSiteTagsListMockHandler } from '../../generated/site-orval/site-tags/site-tags.msw.ts'
import {
  getSiteTagsListUrl,
  getSiteTagsDeleteUrl,
} from '../../generated/site-orval/site-tags/site-tags.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { Route as tagsRoute } from '../../routes/workspaces/$workspaceId/tags/index.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId } from '../../test/payloads.ts'
import { requestTarget } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { TagsListPage } from './list.tsx'

const LIST_ROUTE = routeMount(tagsRoute, { workspaceId: '101' })
const LIST_REQUEST = 'GET /site/workspaces/101/tags?page=1&pageSize=10'

const VIP = { id: testId(1), name: 'vip', createdAt: '2026-01-01T00:00:00Z' }
const TRIAL = { id: testId(2), name: 'trial', createdAt: '2026-01-02T00:00:00Z' }

test('lists the workspace tags', async () => {
  worker.use(getSiteTagsListMockHandler(page([VIP, TRIAL])))

  const { screen } = await renderWithRouter(<TagsListPage />, LIST_ROUTE)

  await expect.element(screen.getByText('vip')).toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByText('trial')).toBeInTheDocument()
})

test('deleting a tag asks for confirmation, deletes it and refreshes the list', async () => {
  const deleted: string[] = []
  const listRequests: string[] = []
  let listed = [VIP, TRIAL]
  worker.use(
    http.get<{ workspaceId: string }>(getSiteTagsListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page(listed, 2))
    }),
    http.delete<{ workspaceId: string; tagId: string }>(
      getSiteTagsDeleteUrl(':workspaceId', ':tagId'),
      ({ params }) => {
        deleted.push(params.tagId)
        listed = [TRIAL]
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await renderWithRouter(<TagsListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('vip')).toBeInTheDocument()

  await screen
    .getByRole('row', { name: /^vip/ })
    .getByRole('button', { name: 'More actions' })
    .click()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  expect(deleted).toEqual([])
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleted).toEqual([testId(1)])
  await expect.element(screen.getByText('Tag deleted')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.element(screen.getByText('vip')).not.toBeInTheDocument()
})

test('a tag opens the contacts that carry it', async () => {
  worker.use(getSiteTagsListMockHandler(page([VIP, TRIAL])))

  const { screen, router } = await renderWithRouter(<TagsListPage />, LIST_ROUTE)
  await screen.getByText('vip').click()

  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(contactsRoute, { workspaceId: '101' }).initialPath)
  expect(router.state.location.search).toEqual({ tags: ['vip'] })
})
