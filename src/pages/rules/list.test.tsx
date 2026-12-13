import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { page as browserPage } from 'vitest/browser'

import {
  handleSiteRulesPublish,
  handleSiteRulesDeactivate,
  handleSiteRulesDelete,
  handleSiteRulesList,
  handleSiteRulesReview,
} from '../../generated/site/msw.gen.ts'
import { HostUse } from '../../generated/site/types.gen.ts'
import type { SiteRuleResource } from '../../generated/site/types.gen.ts'
import { Route as rulesRoute } from '../../routes/workspaces/$workspaceId/rules/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  agentConnectionAuthor,
  EMPTY_CONDITION,
  NO_DRAFT_REVIEW,
  page,
  ruleAction,
  ruleRead,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { idle } from '../../test/queryClients.ts'
import { requestTarget } from '../../test/recording.ts'
import { appShell, renderApp, renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { RulesListPage } from './list.tsx'

const LIST_ROUTE = routeMount(rulesRoute, { workspaceId: '101' })
const LIST_REQUEST = 'GET /site/workspaces/101/rules?page=1&pageSize=10'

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
    triggerEvents: ['signed_up', 'trial_started'],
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

test('lists the workspace rules with their trigger events and status', async () => {
  worker.use(handleSiteRulesList({ body: page([WELCOME, LIVE]) }))

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)

  const welcome = screen.getByRole('row', { name: /Tag signups/ })
  const live = screen.getByRole('row', { name: /Untag churned/ })
  await expect.element(welcome).toBeInTheDocument()
  await expectAccessible()
  await expect.element(welcome.getByText('signed_up, trial_started')).toBeInTheDocument()
  await expect.element(welcome.getByText('Inactive')).toBeInTheDocument()
  await expect.element(live.getByText('signed_up, trial_started')).toBeInTheDocument()
  await expect.element(live.getByText('Active')).toBeInTheDocument()
})

test('publishing an inactive rule calls publish and refreshes the list', async () => {
  const published: string[] = []
  const listRequests: string[] = []
  let listed = [WELCOME]
  worker.use(
    handleSiteRulesList(({ request }) => {
      listRequests.push(requestTarget(request))
      return HttpResponse.json(page(listed))
    }),
    handleSiteRulesReview({ body: NO_DRAFT_REVIEW }),
    handleSiteRulesPublish(({ params }) => {
      published.push(params.id)
      listed = [{ ...WELCOME, activityState: 'active' }]
      return HttpResponse.json({ ...WELCOME, activityState: 'active' })
    }),
  )

  const { screen } = await renderWithRouter(<RulesListPage />, LIST_ROUTE)
  await expect.element(screen.getByText('Inactive')).toBeInTheDocument()

  await screen.getByRole('button', { name: 'More actions' }).click()
  await screen.getByRole('menuitem', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(1)])
  await expect.element(screen.getByText('Rule published')).toBeInTheDocument()
  await expect.poll(() => listRequests).toEqual([LIST_REQUEST, LIST_REQUEST])
  await expect.element(screen.getByText('Active')).toBeInTheDocument()
})

// A row's Publish names the revision its review was read on, not the row's (ADR 0205); a draft
// changed again while the review is open is refused, and the refusal is said.
test('Publish from the row menu names the revision its review was read on, and a refusal is said', async () => {
  const bodies: unknown[] = []
  worker.use(
    handleSiteRulesList({ body: page([WELCOME]) }),
    handleSiteRulesReview({ body: { ...NO_DRAFT_REVIEW, revision: 3 } }),
    handleSiteRulesPublish(async ({ request }) => {
      bodies.push(await request.json())
      return problem(409, { title: 'Changed', code: 'revision_changed' })
    }),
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
    handleSiteRulesList({ body: page([WELCOME]) }),
    handleSiteRulesReview(({ params }) => {
      reviewed.push(params.id)
      return HttpResponse.json({
        revision: 1,
        authors: [agentConnectionAuthor('agent.example')],
        hosts: [{ host: 'hooks.example.net', new: false, uses: [HostUse.HTTP] }],
      })
    }),
    handleSiteRulesPublish(({ params }) => {
      published.push(params.id)
      return HttpResponse.json({ ...WELCOME, activityState: 'active' })
    }),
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
    handleSiteRulesList({ body: page([LIVE]) }),
    handleSiteRulesDeactivate(({ params }) => {
      deactivated.push(params.id)
      return HttpResponse.json({ ...LIVE, status: 'inactive' })
    }),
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
    handleSiteRulesList({ body: page([WELCOME]) }),
    handleSiteRulesReview({ body: NO_DRAFT_REVIEW }),
    handleSiteRulesPublish(() => problem(400, { detail: 'a Rule needs an Action' })),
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
    handleSiteRulesList({ body: page([WELCOME]) }),
    handleSiteRulesDelete(({ params }) => {
      deleted.push(params.id)
      return new HttpResponse(null, { status: 204 })
    }),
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
    handleSiteRulesList(({ request }) => {
      requests.push(requestTarget(request))
      return HttpResponse.json({ ...page([WELCOME], 11), page: 2, pageSize: 10, totalPages: 2 })
    }),
  )

  await renderApp('/workspaces/101/rules?page=2')

  await expect.element(browserPage.getByRole('row', { name: /Tag signups/ })).toBeVisible()
  await idle()
  expect(requests).toEqual(['GET /site/workspaces/101/rules?page=2&pageSize=10'])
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
    handleSiteRulesList(async ({ request }) => {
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
