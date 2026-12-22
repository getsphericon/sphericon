import { http, HttpResponse } from 'msw'
import { beforeEach, expect, onTestFinished, test, vi } from 'vitest'

import { HostUse } from '../../generated/site-orval/models.ts'
import type {
  RuleFiringResource,
  SiteRuleResource,
  RevisionInput,
} from '../../generated/site-orval/models.ts'
import { getSiteEventsActionsMockHandler } from '../../generated/site-orval/site-events/site-events.msw.ts'
import {
  getSiteRuleFiringsListMockHandler,
  getSiteRulesGetMockHandler,
  getSiteRulesReviewMockHandler,
} from '../../generated/site-orval/site-rules/site-rules.msw.ts'
import {
  getSiteRuleFiringsListUrl,
  getSiteRulesGetUrl,
  getSiteRulesPublishUrl,
  getSiteRulesDeactivateUrl,
  getSiteRulesDeleteUrl,
  getSiteRulesReviewUrl,
  getSiteRulesRevertUrl,
} from '../../generated/site-orval/site-rules/site-rules.ts'
import { Route as rulesDetailRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/index.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  agentConnectionAuthor,
  EMPTY_CONDITION,
  eventActions,
  inAppAuthor,
  EMPTY_PUBLICATION_REVIEW,
  page,
  ruleAction,
  ruleRead,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { requestGate } from '../../test/requestGate.ts'
import { routeMount, withSearch } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { RuleDetailPage } from './detail.tsx'

const DETAIL_ROUTE = routeMount(rulesDetailRoute, { workspaceId: '101', ruleId: testId(7) })

const PUBLISH_DIALOG = 'Publish this rule?'

// The revision the review of the draft was read on: newer than the page's read (1).
const REVIEWED = 3

const RULE: SiteRuleResource = ruleRead({
  activatedAt: null,
  discardedAt: null,
  id: testId(7),
  name: 'Tag signups',
  activityState: 'inactive',
  live: null,
  draft: {
    number: 1,
    condition: EMPTY_CONDITION,
    triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
    actions: [ruleAction({ type: 'apply_tag', tag: 'new' })],
  },
  revision: 1,
  ...TIMESTAMPS,
})

// Published as version 1, with a draft above it that applies another Tag.
const EDITED: SiteRuleResource = ruleRead({
  ...RULE,
  activityState: 'active',
  live: {
    number: 1,
    condition: EMPTY_CONDITION,
    triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
    actions: [ruleAction({ type: 'apply_tag', tag: 'new' })],
  },
  draft: {
    number: 2,
    condition: EMPTY_CONDITION,
    triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
    actions: [ruleAction({ type: 'apply_tag', tag: 'newer' })],
  },
})

const RUNNING: RuleFiringResource = {
  id: testId(70),
  ruleId: testId(7),
  contactId: testId(33),
  action: 'signed_up',
  eventSourceId: 'evt-1',
  results: [
    { type: 'apply_tag', status: 'succeeded' },
    { type: 'remove_tag', status: 'skipped', detail: 'the contact has no such tag' },
  ],
  createdAt: '2026-01-02T00:00:00Z',
}

const FIRING: RuleFiringResource = { ...RUNNING, completedAt: '2026-01-02T00:00:00Z' }

beforeEach(() => {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['signed_up', 'viewed_pricing'])),
    getSiteRuleFiringsListMockHandler(page([])),
  )
})

test('combines an Event filter and Action search across pages and clears an empty result', async () => {
  const runs = new Map<string, RuleFiringResource[]>([
    ['2 / null / tag', []],
    ['1 / signed_up / tag', [FIRING]],
    ['1 / signed_up / nothing like this', []],
    ['1 / null / null', []],
  ])
  worker.use(
    getSiteRulesGetMockHandler(RULE),
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRuleFiringsListUrl(':workspaceId', ':ruleId'),
      ({ request }) => {
        const query = new URL(request.url).searchParams
        const items = answerOf(
          runs,
          `${query.get('page')} / ${query.get('action')} / ${query.get('search')}`,
        )
        return HttpResponse.json(page(items))
      },
    ),
  )
  const { screen, router } = await renderWithRouter(
    <RuleDetailPage />,
    withSearch(DETAIL_ROUTE, { page: '2', search: 'tag' }),
  )

  await screen.getByRole('button', { name: 'Event', exact: true }).click()
  await screen.getByRole('radio', { name: 'signed_up' }).click()
  await expect.element(screen.getByRole('cell', { name: 'signed_up Custom event' })).toBeVisible()
  const search = screen.getByPlaceholder('Search actions')
  await search.fill('nothing like this')
  await expect.element(screen.getByText('No matching records')).toBeVisible()
  await screen.getByRole('button', { name: 'Clear filter', exact: true }).click()
  await expect.element(screen.getByText('This rule has not fired yet')).toBeVisible()
  await expect.poll(() => router.state.location.searchStr).toBe('')
})

test('shows the rule and each Firing with its Event, Contact and every Action result', async () => {
  worker.use(getSiteRulesGetMockHandler(RULE), getSiteRuleFiringsListMockHandler(page([FIRING])))

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByRole('heading', { name: 'Tag signups' })).toBeInTheDocument()
  await expect.element(screen.getByRole('heading', { name: 'Run history', level: 4 })).toBeVisible()
  await expectAccessible()
  await expect
    .element(screen.getByRole('cell', { name: 'signed_up Custom event' }))
    .toBeInTheDocument()
  await expect
    .element(screen.getByRole('link', { name: testId(33) }))
    .toHaveAttribute('href', `/workspaces/101/contacts/${testId(33)}`)
  await expect.element(screen.getByText('Succeeded')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Skipped' }).click()
  await expect.element(screen.getByText('the contact has no such tag')).toBeInTheDocument()
})

test('a Firing whose Actions are still running is marked in progress', async () => {
  worker.use(
    getSiteRulesGetMockHandler(RULE),
    getSiteRuleFiringsListMockHandler(page([{ ...RUNNING, results: [] }])),
  )

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByText('In progress')).toBeInTheDocument()
})

test('publishing the rule calls publish and shows it active', async () => {
  const published: string[] = []
  let current = RULE
  worker.use(
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesGetUrl(':workspaceId', ':ruleId'),
      () => HttpResponse.json(current),
    ),
    getSiteRulesReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
    http.post<{ workspaceId: string; ruleId: string }, RevisionInput>(
      getSiteRulesPublishUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        published.push(params.ruleId)
        current = { ...RULE, activityState: 'active' }
        return HttpResponse.json(current)
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(7)])
  await expect.element(screen.getByText('Rule published')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Rule actions' }).click()
  await expect.element(screen.getByRole('menuitem', { name: 'Deactivate' })).toBeInTheDocument()
})

test('Deactivate asks first and stops the rule only once the confirmation is accepted', async () => {
  const deactivated: string[] = []
  worker.use(
    getSiteRulesGetMockHandler(EDITED),
    http.post<{ workspaceId: string; ruleId: string }>(
      getSiteRulesDeactivateUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        deactivated.push(params.ruleId)
        return HttpResponse.json({ ...EDITED, status: 'inactive' })
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)
  // Deactivate is in the menu, never in view (docs/standards/ui.md, "Page header").
  await expect.element(screen.getByRole('button', { name: 'Deactivate' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Rule actions' }).click()
  await screen.getByRole('menuitem', { name: 'Deactivate' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  await expectAccessible()
  expect(deactivated).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Deactivate' }).click()

  await expect.poll(() => deactivated).toEqual([testId(7)])
  await expect.element(screen.getByText('Rule deactivated')).toBeInTheDocument()
})

// The Rule's page offers the same Delete as its row, in the resource menu and never in view
// (docs/standards/ui.md, "Page header"); a deleted Rule stays on its page, shown as deleted.
test('Delete is in the rule actions menu, asks first and leaves the rule shown as deleted', async () => {
  const deleted: string[] = []
  let current = EDITED
  worker.use(
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesGetUrl(':workspaceId', ':ruleId'),
      () => HttpResponse.json(current),
    ),
    http.delete<{ workspaceId: string; ruleId: string }>(
      getSiteRulesDeleteUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        deleted.push(params.ruleId)
        current = { ...EDITED, activityState: 'inactive', discardedAt: TIMESTAMPS.updatedAt }
        return new HttpResponse(null, { status: 204 })
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)
  await expect.element(screen.getByRole('button', { name: 'Delete' })).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Rule actions' }).click()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  await expect.element(screen.getByRole('dialog')).toBeVisible()
  expect(deleted).toEqual([])
  await screen.getByRole('dialog').getByRole('button', { name: 'Delete' }).click()

  await expect.poll(() => deleted).toEqual([testId(7)])
  await expect.element(screen.getByText('Rule deleted')).toBeInTheDocument()
  await expect.element(screen.getByText('Deleted', { exact: true })).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Rule actions' })).not.toBeInTheDocument()
})

// Publish names the revision its review was read on, not the one the page read (ADR 0205): the
// draft changed between the two. A draft changed again while the review is open is refused, and
// the refusal is said.
test('Publish names the revision its review was read on, and a draft changed since is refused and said so', async () => {
  const bodies: unknown[] = []
  worker.use(
    getSiteRulesGetMockHandler(RULE),
    getSiteRulesReviewMockHandler({ ...EMPTY_PUBLICATION_REVIEW, revision: REVIEWED }),
    http.post<{ workspaceId: string; ruleId: string }, RevisionInput>(
      getSiteRulesPublishUrl(':workspaceId', ':ruleId'),
      async ({ request }) => {
        bodies.push(await request.json())
        return siteRefusal(409, { fields: {}, form: 'Changed' })
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => bodies).toEqual([{ revision: REVIEWED }])
  await expect.element(screen.getByText('Failed to change rule status')).toBeInTheDocument()
})

// Publish asks first with the review of the draft: who wrote it, and the host of the HTTP Action
// URL it adds, by its host alone. Cancel publishes nothing; Publish in the dialog does.
test('Publish confirms with the draft review and publishes only once confirmed', async () => {
  const published: string[] = []
  const reviewed: string[] = []
  const afterPublish = ruleRead({ ...EDITED, live: EDITED.draft, draft: null })
  let current = EDITED
  worker.use(
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesGetUrl(':workspaceId', ':ruleId'),
      () => HttpResponse.json(current),
    ),
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesReviewUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        reviewed.push(params.ruleId)
        return HttpResponse.json({
          publicationDecision: 'publish',
          revision: 1,
          authors: [agentConnectionAuthor('agent.example'), inAppAuthor('Ada Lovelace')],
          hosts: [{ host: 'hooks.example.net', new: true, uses: [HostUse.http] }],
        })
      },
    ),
    http.post<{ workspaceId: string; ruleId: string }, RevisionInput>(
      getSiteRulesPublishUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        published.push(params.ruleId)
        current = afterPublish
        return HttpResponse.json(current)
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('button', { name: 'Publish' }).click()

  const dialog = screen.getByRole('dialog', { name: PUBLISH_DIALOG })
  const authors = dialog.getByRole('list', { name: 'Authors' })
  await expect.element(authors.getByText('Agent connection acting for Lena Park')).toBeVisible()
  await expectAccessible()
  await expect.element(authors.getByText('agent.example', { exact: true })).toBeVisible()
  await expect.element(authors.getByText('Ada Lovelace in the app')).toBeVisible()
  const host = dialog.getByRole('list', { name: 'Hosts' }).getByRole('listitem')
  await expect.element(host.getByText('hooks.example.net', { exact: true })).toBeVisible()
  await expect.element(host.getByText('HTTP', { exact: true })).toBeVisible()
  await expect.element(host.getByText('New', { exact: true })).toBeVisible()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.element(dialog).not.toBeInTheDocument()
  expect(published).toEqual([])

  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(7)])
  await expect.element(screen.getByText('Live version 2')).toBeInTheDocument()
  // The second confirmation read the review again, not the one the first showed.
  expect(reviewed).toEqual([testId(7), testId(7)])
})

test('the status line says what the live version does, or that the rule is not published yet', async () => {
  // Its relative time is read from a known now: two months after the rule last changed.
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date('2026-03-01T00:00:00Z'))
  onTestFinished(() => {
    vi.useRealTimers()
  })
  worker.use(getSiteRulesGetMockHandler(EDITED))
  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByText('Active', { exact: true })).toBeVisible()
  await expect.element(screen.getByText('Live version 1')).toBeVisible()
  await expect.element(screen.getByText('Fires on signed_up')).toBeVisible()
  await expect.element(screen.getByText('Then Apply tag: new')).toBeVisible()
  await expect.element(screen.getByText('Updated 2 months ago')).toBeVisible()

  worker.use(getSiteRulesGetMockHandler(RULE))
  const { screen: unpublished } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)
  await expect.element(unpublished.getByText('Not published yet')).toBeVisible()
})

test('a deleted rule is shown as deleted with its firings and offers no change', async () => {
  worker.use(
    getSiteRulesGetMockHandler({
      ...EDITED,
      activityState: 'inactive',
      discardedAt: TIMESTAMPS.updatedAt,
    }),
    getSiteRuleFiringsListMockHandler(page([FIRING])),
  )

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)

  await expect.element(screen.getByText('Deleted', { exact: true })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('cell', { name: 'signed_up Custom event' }))
    .toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('link', { name: 'Edit' })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Revert' })).not.toBeInTheDocument()
})

test('a live rule with a draft shows the live version and the pending changes, and publishes them', async () => {
  const published: string[] = []
  const afterPublish = ruleRead({ ...EDITED, live: EDITED.draft, draft: null })
  let current = EDITED
  worker.use(
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesGetUrl(':workspaceId', ':ruleId'),
      () => HttpResponse.json(current),
    ),
    getSiteRulesReviewMockHandler(EMPTY_PUBLICATION_REVIEW),
    http.post<{ workspaceId: string; ruleId: string }, RevisionInput>(
      getSiteRulesPublishUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        published.push(params.ruleId)
        current = afterPublish
        return HttpResponse.json(current)
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)
  await expect.element(screen.getByText('Live version 1')).toBeInTheDocument()
  await expect.element(screen.getByText('Apply tag: new')).toBeInTheDocument()
  await expect.element(screen.getByText('Unpublished changes')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, PUBLISH_DIALOG)

  await expect.poll(() => published).toEqual([testId(7)])
  await expect.element(screen.getByText('Live version 2')).toBeInTheDocument()
  await expect.element(screen.getByText('Unpublished changes')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
})

// The review is read afresh before the confirmation opens (ADR 0132): Publish is pending meanwhile.
test('Publish waits while its review is read, then asks', async () => {
  const gate = requestGate()
  worker.use(
    getSiteRulesGetMockHandler(EDITED),
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesReviewUrl(':workspaceId', ':ruleId'),
      async () => {
        await gate.hold()
        return HttpResponse.json(EMPTY_PUBLICATION_REVIEW)
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('button', { name: 'Publish' }).click()
  await gate.received
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  gate.release()

  await expect.element(screen.getByRole('dialog', { name: PUBLISH_DIALOG })).toBeVisible()
})

test('reverting drops the draft', async () => {
  const reverted: string[] = []
  const afterRevert = ruleRead({ ...EDITED, draft: null })
  let current = EDITED
  worker.use(
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesGetUrl(':workspaceId', ':ruleId'),
      () => HttpResponse.json(current),
    ),
    http.post<{ workspaceId: string; ruleId: string }>(
      getSiteRulesRevertUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        reverted.push(params.ruleId)
        current = afterRevert
        return HttpResponse.json(current)
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('button', { name: 'Revert' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Revert' }).click()

  await expect.poll(() => reverted).toEqual([testId(7)])
  await expect.element(screen.getByText('Unpublished changes dropped')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Revert' })).not.toBeInTheDocument()
})

test('a refused revert shows the reason', async () => {
  worker.use(
    getSiteRulesGetMockHandler(EDITED),
    http.post<{ workspaceId: string; ruleId: string }>(
      getSiteRulesRevertUrl(':workspaceId', ':ruleId'),
      () => siteRefusal(409, { fields: {}, form: 'no unpublished changes to revert' }),
    ),
  )

  const { screen } = await renderWithRouter(<RuleDetailPage />, DETAIL_ROUTE)
  await screen.getByRole('button', { name: 'Revert' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Revert' }).click()

  await expect.element(screen.getByText('no unpublished changes to revert')).toBeInTheDocument()
})
