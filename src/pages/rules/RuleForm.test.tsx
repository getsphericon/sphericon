import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { RuleTriggerAction } from '../../generated/site-orval/models.ts'
import type { SiteRuleResource, SiteUpdateRuleInput } from '../../generated/site-orval/models.ts'
import { getSiteAutomationEnrollmentTargetsGetMockHandler } from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import {
  getSiteAutomationEnrollmentTargetsGetUrl,
  getSiteAutomationEnrollmentTargetsListUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteRulesGetMockHandler } from '../../generated/site-orval/site-rules/site-rules.msw.ts'
import { getSiteRulesUpdateUrl } from '../../generated/site-orval/site-rules/site-rules.ts'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  EMPTY_CONDITION,
  eventActions,
  page,
  ruleAction,
  ruleRead,
  testId,
  TIMESTAMPS,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { RuleEditPage } from './resource.tsx'

const EDIT_ROUTE = routeMount(rulesEditRoute, { workspaceId: '101', ruleId: testId(7) })

const STORED: SiteRuleResource = ruleRead({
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

function serve(rule: SiteRuleResource) {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['signed_up', 'purchased'])),
    getSiteCustomFieldsListMockHandler(page([])),
    getSiteEventsListMockHandler(page([])),
    getSiteRulesGetMockHandler(rule),
  )
}

// Keeps the body of every Save, in order, and answers each with the stored Rule.
function recordSaves() {
  const bodies: unknown[] = []
  worker.use(
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )
  return bodies
}

test('switching an action to a URL call shows its fields and saves the headers kept', async () => {
  serve(STORED)
  const bodies = recordSaves()

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('new')
  await screen.getByRole('combobox', { name: 'Type' }).click()
  await screen.getByRole('option', { name: 'Call a URL' }).click()

  await screen.getByLabelText('URL', { exact: true }).fill('https://hooks.example.com/a')
  await screen.getByRole('button', { name: 'Add header' }).click()
  await screen.getByLabelText('Header name').fill('X-One')
  await screen.getByLabelText('Header value').fill('1')
  await screen.getByRole('button', { name: 'Add header' }).click()
  const added = screen.getByRole('group', { name: 'Header 2' })
  await added.getByLabelText('Header name').fill('X-Two')
  await added.getByRole('button', { name: 'Remove header' }).click()
  await screen.getByLabelText('Request body').fill('{"a":1}')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        actions: [
          {
            type: 'http',
            url: 'https://hooks.example.com/a',
            headers: [{ name: 'X-One', value: '1' }],
            body: '{"a":1}',
          },
        ],
      },
    ])
})

test('offers permitted System triggers before the Workspace records any events', async () => {
  serve(STORED)
  const bodies: unknown[] = []
  worker.use(getSiteEventsActionsMockHandler(eventActions([])))
  worker.use(
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  const picker = screen.getByRole('combobox', { name: 'Trigger events' })
  await picker.click()
  const options = screen.getByRole('listbox').getByRole('option')
  expect(
    new Set(
      options.elements().map((option) => option.lastElementChild?.lastElementChild?.textContent),
    ),
  ).toEqual(new Set(Object.values(RuleTriggerAction)))
  await expect
    .element(screen.getByRole('option', { name: /returned to a sending source/i }))
    .toBeVisible()
  await expect
    .element(screen.getByRole('option', { name: /received an email/i }))
    .not.toBeInTheDocument()
  await screen.getByRole('option', { name: /email\.resubscribed/i }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      expect.objectContaining({
        triggerEvents: [
          { selection: { kind: 'customer', action: 'signed_up' } },
          { selection: { kind: 'system', action: 'email.resubscribed' } },
        ],
      }),
    ])
})

test('a Rule keeps its target across search and submits a later-page choice even if it was archived', async () => {
  const old = { id: testId(16), name: 'Welcome automation' }
  const late = { id: testId(17), name: 'Renewal automation' }
  const action = ruleAction({ type: 'enroll', automationId: old.id })
  const rule = ruleRead({
    ...STORED,
    draft: {
      number: 1,
      condition: STORED.condition,
      triggerEvents: STORED.triggerEvents,
      actions: [action],
    },
  })
  const bodies: unknown[] = []
  const sourceIds: (string | null)[] = []
  const refusal = 'The selected automation was archived.'
  const suggestions = new Map([
    ['1:', { ...page([old], 101), pageSize: 100, totalPages: 2 }],
    ['1:absent', page([])],
    ['2:', { ...page([late], 101), page: 2, pageSize: 100, totalPages: 2 }],
  ])
  const targets = new Map([
    [old.id, { ...old, unavailableReason: null }],
    [late.id, { ...late, unavailableReason: null }],
  ])
  serve(rule)
  worker.use(
    http.get<{ workspaceId: string; targetId: string }>(
      getSiteAutomationEnrollmentTargetsGetUrl(':workspaceId', ':targetId'),
      ({ params }) => HttpResponse.json(answerOf(targets, params.targetId)),
    ),
    http.get<{ workspaceId: string }>(
      getSiteAutomationEnrollmentTargetsListUrl(':workspaceId'),
      ({ request }) => {
        const query = new URL(request.url).searchParams
        sourceIds.push(query.get('sourceAutomationId'))
        return HttpResponse.json(
          answerOf(suggestions, `${query.get('page') ?? '1'}:${query.get('search') ?? ''}`),
        )
      },
    ),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, () => siteRefusal(400, { fields: { 'actions[0].automationId': refusal } })),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  const picker = screen.getByRole('combobox', { name: 'Automation', exact: true })
  await expect.element(picker).toHaveValue(old.name)
  await picker.fill('absent')
  await expect.element(screen.getByText('No eligible automations found')).toBeVisible()
  await userEvent.keyboard('{Escape}')
  await expect.element(picker).toHaveValue(old.name)

  await picker.click()
  await screen.getByRole('option', { name: 'Load more' }).click()
  await screen.getByRole('option', { name: late.name }).click()
  await expect.element(picker).toHaveValue(late.name)
  await expectAccessible()
  worker.use(
    getSiteAutomationEnrollmentTargetsGetMockHandler({ ...late, unavailableReason: 'archived' }),
  )
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText(refusal)).toBeVisible()
  await expect.element(picker).toHaveValue(late.name)
  expect(bodies).toMatchObject([{ actions: [{ type: 'enroll', automationId: late.id }] }])
  expect(new Set(sourceIds)).toEqual(new Set([null]))
})
