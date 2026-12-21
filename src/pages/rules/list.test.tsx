import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import { HostUse } from '../../generated/site-orval/models.ts'
import type { SiteRuleResource, RevisionInput } from '../../generated/site-orval/models.ts'
import {
  getSiteRulesListMockHandler,
  getSiteRulesReviewMockHandler,
} from '../../generated/site-orval/site-rules/site-rules.msw.ts'
import {
  getSiteRulesListUrl,
  getSiteRulesPublishUrl,
  getSiteRulesReviewUrl,
  getSiteRulesDeactivateUrl,
  getSiteRulesDeleteUrl,
} from '../../generated/site-orval/site-rules/site-rules.ts'
import { Route as rulesRoute } from '../../routes/workspaces/$workspaceId/rules/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  agentConnectionAuthor,
  EMPTY_CONDITION,
  EMPTY_PUBLICATION_REVIEW,
  page,
  ruleAction,
  ruleRead,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { idle } from '../../test/queryClients.ts'
import { requestTarget } from '../../test/recording.ts'
import { appShell, renderApp, renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { RulesListPage } from './list.tsx'

const LIST_ROUTE = routeMount(rulesRoute, { workspaceId: '101' })
const LIST_REQUEST = 'GET /site/workspaces/101/rules?page=1&pageSize=10&sort=updatedAt'

const PUBLISH_DIALOG = 'Publish this rule?'

const WELCOME: SiteRuleResource = ruleRead({
  activatedAt: null,
  discardedAt: null,
  id: testId(1),
  name: 'Tag signups',
  activityState: 'inactive',
  live: null,
  draft: {
    number: 1,
    condition: EMPTY_CONDITION,
    triggerEvents: [
      { selection: { kind: 'customer', action: 'signed_up' } },
      { selection: { kind: 'customer', action: 'trial_started' } },
    ],
    actions: [ruleAction({ type: 'apply_tag', tag: 'new' })],
  },
  revision: 1,
  ...TIMESTAMPS,
})
const LIVE: SiteRuleResource = ruleRead({
  ...WELCOME,
  id: testId(2),
  name: 'Untag churned',
  activityState: 'active',
  live: WELCOME.draft,
  draft: null,
})

// A Rule is Draft until it is first published (WELCOME), then Active or Inactive; changes above its
// live version are a detail of that status (CHANGED).
const CHANGED: SiteRuleResource = ruleRead({
  ...LIVE,
  id: testId(3),
  name: 'Greet Telegram',
  activityState: 'inactive',
  live: {
    number: 1,
    condition: EMPTY_CONDITION,
    triggerEvents: [{ selection: { kind: 'system', action: 'telegram.bound' } }],
    actions: [ruleAction({ type: 'enroll' })],
  },
  draft: {
    number: 2,
    condition: EMPTY_CONDITION,
    triggerEvents: [
      { selection: { kind: 'system', action: 'telegram.bound' } },
      { selection: { kind: 'customer', action: 'signed_up' } },
    ],
    actions: [ruleAction({ type: 'enroll' })],
  },
  lastFiredAt: '2026-01-02T03:04:05Z',
})

test('lists the workspace rules with their status, what they do and when they last fired', async () => {
  worker.use(getSiteRulesListMockHandler(page([WELCOME, LIVE, CHANGED])))

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)

  const welcome = screen.getByRole('row', { name: /Tag signups/ })
  const live = screen.getByRole('row', { name: /Untag churned/ })
  const changed = screen.getByRole('row', { name: /Greet Telegram/ })
  await expect.element(welcome).toBeInTheDocument()
  await expectAccessible()
  await expect.element(welcome.getByText('Draft', { exact: true })).toBeInTheDocument()
  await expect.element(live.getByText('Active', { exact: true })).toBeInTheDocument()
  // A customer's own event as tracked, marked custom; any one of them fires the Rule.
  await expect
    .element(live.getByText('signed_up (custom) or trial_started (custom)'))
    .toBeInTheDocument()
  await expect.element(live.getByText('Apply tag: new')).toBeInTheDocument()
  await expect.element(live.getByRole('cell', { name: '-', exact: true })).toBeInTheDocument()

  // The live version is what runs, so the row says it; a System event reads by its words.
  await expect
    .element(changed.getByText('Telegram chat bound', { exact: true }))
    .toBeInTheDocument()
  await expect.element(changed.getByText(/signed_up/)).not.toBeInTheDocument()
  await expect.element(changed.getByText('Enroll in automation')).toBeInTheDocument()
  await expect
    .element(changed.getByRole('time').first())
    .toHaveAttribute('datetime', '2026-01-02T03:04:05Z')
  await changed.getByRole('button', { name: 'Inactive' }).click()
  await expect
    .element(screen.getByText(/the changes made since then are not published yet/))
    .toBeVisible()
})

test('the list asks the API with the search, the state and the order in the URL', async () => {
  const requested: Record<string, string>[] = []
  worker.use(
    http.get<{ workspaceId: string }>(getSiteRulesListUrl(':workspaceId'), ({ request }) => {
      requested.push(Object.fromEntries(new URL(request.url).searchParams))
      return HttpResponse.json(page([LIVE]))
    }),
  )

  const { screen } = await renderWithRouter(
    <RulesListPage />,
    withSearch(LIST_ROUTE, {
      search: 'untag',
      state: JSON.stringify(['active']),
      sort: 'name',
      direction: 'desc',
    }),
  )

  await expect.element(screen.getByRole('textbox', { name: 'Search by name' })).toHaveValue('untag')
  await expect
    .element(screen.getByRole('button', { name: /^Status/ }).getByText('Active', { exact: true }))
    .toBeVisible()
  await expect
    .poll(() => requested[0])
    .toMatchObject({ search: 'untag', state: 'active', sort: 'name', direction: 'desc' })
})

test('the Status filter keeps its three states and puts them in the URL', async () => {
  worker.use(getSiteRulesListMockHandler(page([WELCOME])))

  const { screen, router } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Tag signups')).toBeInTheDocument()

  await screen.getByRole('button', { name: 'Status', exact: true }).click()
  await screen.getByRole('checkbox', { name: 'Draft' }).click()
  await expect.element(screen.getByRole('checkbox', { name: 'Inactive' })).toBeInTheDocument()
  await screen.getByRole('checkbox', { name: 'Active' }).click()
  await expect.poll(() => router.state.location.search).toEqual({ state: ['draft', 'active'] })
})

test('a sortable header orders the list; the default order is the plain URL', async () => {
  worker.use(getSiteRulesListMockHandler(page([WELCOME])))

  const { screen, router } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await screen.getByRole('columnheader', { name: /^Name/ }).getByRole('button').click()
  await expect.poll(() => router.state.location.search).toEqual({ sort: 'name' })

  // Back to the last changed first, the default order, is the plain URL; turned round, the oldest.
  await screen
    .getByRole('columnheader', { name: /^Updated/ })
    .getByRole('button')
    .click()
  await expect.poll(() => router.state.location.search).toEqual({})
  await screen
    .getByRole('columnheader', { name: /^Updated/ })
    .getByRole('button')
    .click()
  await expect.poll(() => router.state.location.search).toEqual({ direction: 'asc' })
})

test('publishing a draft rule calls publish and refreshes the list', async () => {
  const published: string[] = []
  const listRequests: string[] = []
  let listed = [WELCOME]
  worker.use(
    http.get<{ workspaceId: string }>(getSiteRulesListUrl(':workspaceId'), ({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page(listed))
    }),
    getSiteRulesReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
    http.post<{ workspaceId: string; ruleId: string }, RevisionInput>(
      getSiteRulesPublishUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        published.push(params.ruleId)
        const live = ruleRead({
          ...WELCOME,
          activityState: 'active' as const,
          live: WELCOME.draft,
          draft: null,
        })
        listed = [live]
        return HttpResponse.json(live)
      },
    ),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Draft', { exact: true })).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(1)])
  await expect.element(screen.getByText('Rule published')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.element(screen.getByText('Active', { exact: true })).toBeInTheDocument()
})

// A row's Publish names the revision its review was read on, not the row's (ADR 0205); a draft
// changed again while the review is open is refused, and the refusal is said.
test('Publish from the row menu names the revision its review was read on, and a refusal is said', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteRulesListMockHandler(page([WELCOME])),
    getSiteRulesReviewMockHandler({ ...EMPTY_PUBLICATION_REVIEW, revision: 3 }),
    http.post<{ workspaceId: string; ruleId: string }, RevisionInput>(
      getSiteRulesPublishUrl(':workspaceId', ':ruleId'),
      async ({ request }) => {
        bodies.push(await request.json())
        return siteRefusal(409, { fields: {}, form: 'Changed' })
      },
    ),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => bodies).toEqual([{ revision: 3 }])
  await expect.element(screen.getByText('Failed to change rule status')).toBeInTheDocument()
})

// Publish from a row asks first, as on the detail page, with the review of that row's draft.
test('Publish from the row menu confirms with the draft review and publishes only once confirmed', async () => {
  const published: string[] = []
  const reviewed: string[] = []
  worker.use(
    getSiteRulesListMockHandler(page([WELCOME])),
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesReviewUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        reviewed.push(params.ruleId)
        return HttpResponse.json({
          publicationDecision: 'publish',
          revision: 1,
          authors: [agentConnectionAuthor('agent.example')],
          hosts: [{ host: 'hooks.example.net', new: false, uses: [HostUse.http] }],
        })
      },
    ),
    http.post<{ workspaceId: string; ruleId: string }, RevisionInput>(
      getSiteRulesPublishUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        published.push(params.ruleId)
        return HttpResponse.json({ ...WELCOME, activityState: 'active' })
      },
    ),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()

  const dialog = screen.getByRole('dialog', { name: PUBLISH_DIALOG })
  await expect
    .element(
      dialog
        .getByRole('list', { name: 'Authors' })
        .getByText('Agent connection acting for Lena Park'),
    )
    .toBeVisible()
  await expectAccessible()
  const host = dialog.getByRole('list', { name: 'Hosts' }).getByRole('listitem')
  await expect.element(host.getByText('hooks.example.net', { exact: true })).toBeVisible()
  await expect.element(host.getByText('HTTP', { exact: true })).toBeVisible()
  expect(reviewed).toEqual([testId(1)])
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(published).toEqual([])

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(1)])
  await expect.element(screen.getByText('Rule published')).toBeInTheDocument()
  // The second confirmation read the review again, not the one the first showed.
  expect(reviewed).toEqual([testId(1), testId(1)])
})

test('deactivating an active rule asks first, then calls deactivate', async () => {
  const deactivated: string[] = []
  worker.use(
    getSiteRulesListMockHandler(page([LIVE])),
    http.post<{ workspaceId: string; ruleId: string }>(
      getSiteRulesDeactivateUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        deactivated.push(params.ruleId)
        return HttpResponse.json({ ...LIVE, status: 'inactive' })
      },
    ),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Untag churned')).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Deactivate' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  expect(deactivated).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Deactivate' }).click()

  await expect.poll(() => deactivated).toEqual([testId(2)])
  await expect.element(screen.getByText('Rule deactivated')).toBeInTheDocument()
})

test('a failed publish shows the problem', async () => {
  worker.use(
    getSiteRulesListMockHandler(page([WELCOME])),
    getSiteRulesReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
    http.post<{ workspaceId: string; ruleId: string }, RevisionInput>(
      getSiteRulesPublishUrl(':workspaceId', ':ruleId'),
      () => siteRefusal(400, { fields: {}, form: 'a Rule needs an Action' }),
    ),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Tag signups')).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.element(screen.getByText('Failed to change rule status')).toBeInTheDocument()
  await expect.element(screen.getByText('a Rule needs an Action')).toBeInTheDocument()
})

test('a rule is deleted, never archived, after a confirmation', async () => {
  const deleted: string[] = []
  worker.use(
    getSiteRulesListMockHandler(page([WELCOME])),
    http.delete<{ workspaceId: string; ruleId: string }>(
      getSiteRulesDeleteUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        deleted.push(params.ruleId)
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Tag signups')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'More actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Archive' })).not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  expect(deleted).toEqual([])
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleted).toEqual([testId(1)])
  await expect.element(screen.getByText('Rule deleted')).toBeInTheDocument()
})

// The whole app, as a person opens the list: the route's loader and the page read one list (the
// search of the URL), so the page finds it in the cache and asks for nothing more.
test('opening the list at a page asks for that page once', async () => {
  const requests: string[] = []
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string }>(getSiteRulesListUrl(':workspaceId'), ({ request }) => {
      requests.push(requestTarget(request))
      return HttpResponse.json({ ...page([WELCOME], 11), page: 2, pageSize: 10, totalPages: 2 })
    }),
  )

  await renderApp('/workspaces/101/rules?page=2')

  await expect.element(browserPage.getByRole('row', { name: /Tag signups/ })).toBeVisible()
  await idle()
  expect(requests).toEqual(['GET /site/workspaces/101/rules?page=2&pageSize=10&sort=updatedAt'])
})

test('the next page keeps the rows on screen until its list is in', async () => {
  const gate = requestGate()
  // The list of each page, answered once it is ready: the second is held until the test lets it go.
  const pages = new Map<string | null, { list: object; ready: () => unknown }>([
    [
      '1',
      {
        list: { ...page([WELCOME], 11), pageSize: 10, totalPages: 2 },
        ready: () => undefined,
      },
    ],
    [
      '2',
      { list: { ...page([LIVE], 11), page: 2, pageSize: 10, totalPages: 2 }, ready: gate.hold },
    ],
  ])
  worker.use(
    ...appShell(),
    http.get<{ workspaceId: string }>(getSiteRulesListUrl(':workspaceId'), async ({ request }) => {
      const { list, ready } = answerOf(pages, new URL(request.url).searchParams.get('page'))
      await ready()
      return HttpResponse.json(list)
    }),
  )
  await renderApp('/workspaces/101/rules')
  const first = browserPage.getByRole('row', { name: /Tag signups/ })
  await expect.element(first).toBeVisible()

  await browserPage.getByRole('button', { name: 'Next page' }).click()
  await gate.received
  try {
    await expect.element(first).toBeVisible()
  } finally {
    gate.release()
  }

  await expect.element(browserPage.getByRole('row', { name: /Untag churned/ })).toBeVisible()
  await expect.element(first).not.toBeInTheDocument()
})
