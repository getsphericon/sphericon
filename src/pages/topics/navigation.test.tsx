import { http, HttpResponse } from 'msw'
import { assert, expect, test } from 'vitest'

import type { SiteTopicResource, SiteTopicsList200 } from '../../generated/site-orval/models.ts'
import { getSiteTopicsListMockHandler } from '../../generated/site-orval/site-topics/site-topics.msw.ts'
import { getSiteTopicsListUrl } from '../../generated/site-orval/site-topics/site-topics.ts'
import { Route as topicsRoute } from '../../routes/workspaces/$workspaceId/topics/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { page, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { idle } from '../../test/queryClients.ts'
import { requestTarget } from '../../test/recording.ts'
import { appShell, renderApp } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'

const WORKSPACE_ID = '101'
const LIST_ROUTE = routeMount(topicsRoute, { workspaceId: WORKSPACE_ID })

const PROMOTIONS = {
  id: testId(1),
  name: 'Promotions',
  archivedAt: '2026-01-01T00:00:00Z',
  automations: [{ id: testId(5), name: 'Welcome flow', activityState: 'active' }],
  broadcasts: [{ id: testId(6), name: 'January email', channel: 'email', sendState: 'sent' }],
  ...TIMESTAMPS,
} satisfies SiteTopicResource

const KEPT = { ...PROMOTIONS, id: testId(2), name: 'Product updates', archivedAt: null }

test('opens a saved filtered page with one request using the server page size', async () => {
  const requests: string[] = []
  worker.use(
    ...appShell(),
    getSiteTopicsListMockHandler(({ request }) => {
      requests.push(requestTarget(request))
      return { ...page([PROMOTIONS], 26), page: 2 }
    }),
  )
  const { initialPath } = withSearch(LIST_ROUTE, { page: '2', archived: 'true', search: 'promo' })
  const { screen } = await renderApp(initialPath)

  await expect.element(screen.getByRole('row', { name: /Promotions/ })).toBeVisible()
  await expect.element(screen.getByPlaceholder('Search by name')).toHaveValue('promo')
  await expect
    .element(screen.getByRole('link', { name: 'Welcome flow' }))
    .toHaveAttribute('href', `/workspaces/101/automations/${testId(5)}/report`)
  await expect
    .element(screen.getByRole('link', { name: 'January email' }))
    .toHaveAttribute('href', `/workspaces/101/email-broadcasts/${testId(6)}/report`)
  await expectAccessible()
  await idle()
  expect(requests).toEqual(['GET /site/workspaces/101/topics?page=2&archived=true&search=promo'])
})

test('searching and switching to archived topics start on the first page', async () => {
  const requests: string[] = []
  const gate = requestGate()
  const first = page([KEPT], 26)
  const second = { ...first, page: 2 }
  const pages = new Map<string, () => SiteTopicsList200 | Promise<SiteTopicsList200>>([
    ['?page=2', () => second],
    ['?search=prod', () => first],
    ['?page=2&search=prod', () => second],
    [
      '?archived=true&search=prod',
      async () => {
        await gate.hold()
        return page([PROMOTIONS])
      },
    ],
  ])
  worker.use(
    ...appShell(),
    getSiteTopicsListMockHandler(async ({ request }) => {
      requests.push(requestTarget(request))
      return answerOf(pages, new URL(request.url).search)()
    }),
  )
  const { initialPath } = withSearch(LIST_ROUTE, { page: '2', archived: 'false' })
  const { screen, router } = await renderApp(initialPath)
  const kept = screen.getByRole('row', { name: /Product updates/ })
  await expect.element(kept).toBeVisible()

  await screen.getByPlaceholder('Search by name').fill('prod')
  await expect.poll(() => router.state.location.search).toEqual({ search: 'prod' })
  await screen.getByRole('button', { name: 'Next page' }).click()
  await expect.poll(() => router.state.location.search).toEqual({ page: 2, search: 'prod' })

  const archiveFilter = screen.getByRole('button', { name: 'Archived', exact: true })
  await archiveFilter.click()
  await gate.received
  try {
    await expect.element(kept).toBeVisible()
    await expect.element(archiveFilter).toHaveAttribute('aria-pressed', 'false')
  } finally {
    gate.release()
  }

  await expect.element(screen.getByRole('row', { name: /Promotions/ })).toBeVisible()
  await expect.element(archiveFilter).toHaveAttribute('aria-pressed', 'true')
  await expect.element(kept).not.toBeInTheDocument()
  await expect.poll(() => router.state.location.search).toEqual({ archived: true, search: 'prod' })
  await idle()
  expect(requests).toEqual([
    'GET /site/workspaces/101/topics?page=2',
    'GET /site/workspaces/101/topics?search=prod',
    'GET /site/workspaces/101/topics?page=2&search=prod',
    'GET /site/workspaces/101/topics?archived=true&search=prod',
  ])
})

test('a pending search keeps old topic rows visible and suspends their actions', async () => {
  const gate = requestGate()
  const pages = new Map<string, () => SiteTopicsList200 | Promise<SiteTopicsList200>>([
    ['', () => page([KEPT])],
    [
      '?search=different+topic',
      async () => {
        await gate.hold()
        return page([])
      },
    ],
  ])
  worker.use(
    ...appShell(),
    getSiteTopicsListMockHandler(async ({ request }) =>
      answerOf(pages, new URL(request.url).search)(),
    ),
  )
  const { screen } = await renderApp(LIST_ROUTE.initialPath)
  const actions = screen.getByRole('button', { name: 'More actions' })
  const topic = screen.getByText('Product updates', { exact: true })
  const search = screen.getByPlaceholder('Search by name')
  const table = screen.getByRole('table', { name: 'Topics' })
  await expect.element(actions).toBeVisible()

  const actionButton = actions.element()
  assert.instanceOf(actionButton, HTMLButtonElement)
  await search.fill('different topic')
  try {
    await expect.element(table).toHaveAttribute('aria-busy', 'true')
    await gate.received
    await expect.element(topic).toBeVisible()
    await expect.element(table).toHaveAttribute('aria-busy', 'true')
    await expect.element(search).toBeEnabled()
    await topic.click({ force: true })
    await expect.element(screen.getByRole('dialog')).not.toBeInTheDocument()
    search.element().focus()
    actionButton.focus()
    await expect.element(search).toHaveFocus()
  } finally {
    gate.release()
  }
  await expect.element(search).toHaveValue('different topic')
  await expect.element(topic).not.toBeInTheDocument()
})

const unavailable = () => HttpResponse.json({ form: 'Topics are unavailable.' }, { status: 503 })

test('retries the first load and keeps rows visible when a later refresh fails', async () => {
  let answer: () => Response = unavailable
  worker.use(
    ...appShell(),
    http.get(getSiteTopicsListUrl(WORKSPACE_ID), () => answer()),
  )
  const { screen } = await renderApp(LIST_ROUTE.initialPath)
  const heading = screen.getByText('Failed to load topics', { exact: true })
  await expect.element(heading).toBeVisible()

  answer = () => HttpResponse.json(page([KEPT]))
  await screen.getByRole('button', { name: 'Try again' }).click()
  const row = screen.getByRole('row', { name: /Product updates/ })
  await expect.element(row).toBeVisible()

  answer = unavailable
  await screen.getByRole('button', { name: 'Refresh' }).click()
  await expect.element(heading).toBeVisible()
  await expect.element(row).toBeVisible()
})
