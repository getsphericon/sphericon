import { http, HttpResponse } from 'msw'
import { beforeEach, expect, test } from 'vitest'

import { HostUse } from '../../generated/site-orval/models.ts'
import type { SiteRuleResource, RevisionInput } from '../../generated/site-orval/models.ts'
import { getSiteEventsActionsMockHandler } from '../../generated/site-orval/site-events/site-events.msw.ts'
import {
  getSiteRuleFiringsListMockHandler,
  getSiteRulesGetMockHandler,
  getSiteRulesReviewMockHandler,
} from '../../generated/site-orval/site-rules/site-rules.msw.ts'
import {
  getSiteRulesPublishUrl,
  getSiteRulesDeactivateUrl,
  getSiteRulesDeleteUrl,
  getSiteRulesReviewUrl,
} from '../../generated/site-orval/site-rules/site-rules.ts'
import { Route as rulesDetailRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/index.tsx'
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
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { RuleDetailPage } from './detail.tsx'

const DETAIL_ROUTE = routeMount(rulesDetailRoute, { workspaceId: '101', ruleId: testId(7) })

const PUBLISH_DIALOG = 'Publish this rule?'

// The revision the review of the draft was read on: newer than the page's read (1).
const REVIEWED = 3

// A version of the Rule that applies `tag` when a Contact signs up.
function version(number: number, tag: string): NonNullable<SiteRuleResource['draft']> {
  return {
    number,
    condition: EMPTY_CONDITION,
    triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
    actions: [ruleAction({ type: 'apply_tag', tag })],
  }
}

const RULE: SiteRuleResource = ruleRead({
  activatedAt: null,
  discardedAt: null,
  id: testId(7),
  name: 'Tag signups',
  activityState: 'inactive',
  live: null,
  draft: version(1, 'new'),
  revision: 1,
  ...TIMESTAMPS,
})

// Published as version 1, with a draft above it that applies another Tag.
const EDITED: SiteRuleResource = ruleRead({
  ...RULE,
  activityState: 'active',
  live: version(1, 'new'),
  draft: version(2, 'newer'),
})

beforeEach(() => {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['signed_up', 'viewed_pricing'])),
    getSiteRuleFiringsListMockHandler(page([])),
  )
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
  await screen.getByRole('button', { name: 'Rule actions' }).click()
  await screen.getByRole('menuitem', { name: 'Deactivate' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Deactivate rule' })
  await expect.element(dialog.getByText('Tag signups', { exact: true })).toBeVisible()
  await expectAccessible()
  expect(deactivated).toEqual([])
  await dialog.getByRole('button', { name: 'Deactivate' }).click()

  await expect.poll(() => deactivated).toEqual([testId(7)])
  await expect.element(screen.getByText('Rule deactivated')).toBeInTheDocument()
})

// A deleted Rule stays on its page, shown as deleted.
test('Delete is in the rule actions menu, asks first and leaves the rule shown as deleted', async () => {
  const deleted: string[] = []
  let current = EDITED
  worker.use(
    getSiteRulesGetMockHandler(() => current),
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
  await screen.getByRole('button', { name: 'Rule actions' }).click()
  await screen.getByRole('menuitem', { name: 'Delete' }).click()
  const dialog = screen.getByRole('dialog', { name: 'Delete rule' })
  await expect.element(dialog.getByText('Tag signups', { exact: true })).toBeVisible()
  expect(deleted).toEqual([])
  await dialog.getByRole('button', { name: 'Delete' }).click()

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
      recording(bodies, () => siteRefusal(409, { fields: {}, form: 'Changed' })),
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
    getSiteRulesGetMockHandler(() => current),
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
  await expect.element(screen.getByText('Apply tag: newer')).toBeInTheDocument()
  // The second confirmation read the review again, not the one the first showed.
  expect(reviewed).toEqual([testId(7), testId(7)])
})
