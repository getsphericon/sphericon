import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import { RuleTriggerAction } from '../../generated/site-orval/models.ts'
import type {
  SiteEventResource,
  SiteRuleResource,
  DryRunRuleInput,
  SiteUpdateRuleInput,
} from '../../generated/site-orval/models.ts'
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
import {
  getSiteRulesGetMockHandler,
  getSiteRulesCreateFiringPreviewMockHandler,
} from '../../generated/site-orval/site-rules/site-rules.msw.ts'
import {
  getSiteRulesCreateFiringPreviewUrl,
  getSiteRulesUpdateUrl,
} from '../../generated/site-orval/site-rules/site-rules.ts'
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

const SIGNED_UP: SiteEventResource = {
  email: null,
  properties: null,
  contactId: null,
  emailSubject: null,
  tag: null,
  customField: null,
  automation: null,
  topic: null,
  broadcast: null,
  id: testId(55),
  subjectId: 's',
  action: 'signed_up',
  occurredAt: '2026-01-02T00:00:00Z',
  createdAt: '2026-01-02T00:00:00Z',
}

const HTTP_ID = '01J00000000000000000000001'

function serve(rule: SiteRuleResource, events: SiteEventResource[] = []) {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['signed_up', 'purchased'])),
    getSiteCustomFieldsListMockHandler(page([])),
    getSiteEventsListMockHandler(page(events)),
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

test('a dry run that would not fire says why and lists no actions', async () => {
  serve(STORED, [SIGNED_UP])
  worker.use(getSiteRulesCreateFiringPreviewMockHandler({ outcome: 'not_triggered', actions: [] }))

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Try on an event' }).click()
  await screen.getByRole('combobox', { name: 'Event' }).click()
  await screen.getByRole('option', { name: /signed_up/ }).click()
  await screen.getByRole('button', { name: 'Try the rule' }).click()

  await expect
    .element(screen.getByText('Would not fire: the event is not one of the trigger events'))
    .toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByRole('listitem')).not.toBeInTheDocument()
})

test('a failed dry run shows the problem', async () => {
  serve(STORED, [SIGNED_UP])
  worker.use(
    http.post<{ workspaceId: string; ruleId: string }, DryRunRuleInput>(
      getSiteRulesCreateFiringPreviewUrl(':workspaceId', ':ruleId'),
      () => siteRefusal(404, { fields: {}, form: 'event not found' }),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Try on an event' }).click()
  await screen.getByRole('combobox', { name: 'Event' }).click()
  await screen.getByRole('option', { name: /signed_up/ }).click()
  await screen.getByRole('button', { name: 'Try the rule' }).click()

  await expect.element(screen.getByText('Failed to try the rule')).toBeInTheDocument()
  await expect.element(screen.getByText('event not found')).toBeInTheDocument()
})

test('removing the last trigger event is refused before anything is sent', async () => {
  serve(STORED)
  const bodies = recordSaves()

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Tag signups')
  await screen.getByRole('combobox', { name: 'Trigger events' }).click()
  await userEvent.keyboard('{Backspace}')
  // Leaving the field shows nothing, so the button stays where it is under the click.
  await userEvent.tab()
  await expect.element(screen.getByText('This field is required')).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  expect(bodies).toEqual([])
})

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

// A removed row takes its button with it, so the focus goes to the Remove of the row now last, or to
// Add when none is left: a keyboard user would otherwise start again from the top of the page.
test('removing the last action by keyboard keeps the focus in the list', async () => {
  serve(
    ruleRead({
      ...STORED,
      draft: {
        number: 1,
        condition: EMPTY_CONDITION,
        triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
        actions: [
          ruleAction({ type: 'apply_tag', tag: 'new' }),
          ruleAction({ type: 'apply_tag', tag: 'trial' }),
        ],
      },
    }),
  )
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  const removeOf = (action: RegExp) =>
    screen.getByRole('group', { name: action }).getByRole('button', { name: 'Remove action' })
  const second = removeOf(/^Action 2/)
  await expect.element(second).toBeVisible()

  second.element().focus()
  await userEvent.keyboard('{Enter}')
  await expect.element(second).not.toBeInTheDocument()
  await expect.element(removeOf(/^Action 1/)).toHaveFocus()

  await userEvent.keyboard('{Enter}')
  await expect.element(removeOf(/^Action 1/)).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add action' })).toHaveFocus()
})

test('at the limit of five headers Add adds nothing and says why, on hover and by keyboard', async () => {
  serve(
    ruleRead({
      ...STORED,
      draft: {
        number: 1,
        condition: EMPTY_CONDITION,
        triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
        actions: [
          ruleAction({
            type: 'http',
            id: HTTP_ID,
            headers: ['a', 'b', 'c', 'd', 'e'].map((name) => ({ name, value: '' })),
          }),
        ],
      },
    }),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect
    .poll(() =>
      screen
        .getByLabelText('Header name')
        .elements()
        .filter((field) => field instanceof HTMLInputElement)
        .map((field) => field.value),
    )
    .toEqual(['a', 'b', 'c', 'd', 'e'])
  const addHeader = screen.getByRole('button', { name: 'Add header' })
  const reason = screen.getByRole('tooltip', { name: 'You have reached the limit of 5 headers' })
  await addHeader.hover()
  await expect.element(reason).toBeVisible()
  await addHeader.unhover()
  await expect.element(reason).not.toBeInTheDocument()

  // The Remove of the last header is the stop before Add.
  const lastRemove = screen
    .getByRole('group', { name: 'Header 5' })
    .getByRole('button', { name: 'Remove header' })
  lastRemove.element().focus()
  await userEvent.keyboard('{Tab}')
  await expect.element(addHeader).toHaveFocus()
  await expect.element(reason).toBeVisible()

  await userEvent.keyboard('{Enter}')
  await expect.element(screen.getByRole('group', { name: 'Header 6' })).not.toBeInTheDocument()
})

// The server names a refused field of an Action by its place in the Rule; Save shows each refusal
// under its field.
test("a refusal of an action's fields shows under them", async () => {
  const rule = ruleRead({
    ...STORED,
    draft: {
      number: 1,
      condition: EMPTY_CONDITION,
      triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
      actions: [
        ruleAction({ type: 'apply_tag', tag: 'new' }),
        ruleAction({ type: 'http', id: HTTP_ID, headers: [{ name: 'X-One', value: '' }] }),
      ],
    },
  })
  serve(rule)
  worker.use(
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      () =>
        siteRefusal(400, {
          fields: {
            'actions[0].tag': 'Tag is too long.',
            'actions[1].headers[0].name': 'Header name is not valid.',
          },
          form: 'invalid rule',
        }),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('new')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByLabelText('Tag')).toHaveAccessibleDescription('Tag is too long.')
  await expect
    .element(screen.getByLabelText('Header name'))
    .toHaveAccessibleDescription('Header name is not valid.')
})

test('typing in the trigger events searches every group by the words and by the code', async () => {
  serve(STORED)
  worker.use(
    getSiteEventsActionsMockHandler(
      eventActions(['email.opened', 'message.clicked', 'added_to_cart', 'opened_app']),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('combobox', { name: 'Trigger events' }).fill('open')
  const listbox = screen.getByRole('listbox')
  await expect.element(listbox.getByText('Custom events')).toBeVisible()

  expect(
    listbox
      .getByRole('option')
      .elements()
      .map((option) => option.textContent),
  ).toEqual([
    'Agreed to email open and click trackingemail.engagement_tracking_granted',
    'Opened an emailemail.opened',
    'Refused email open and click trackingemail.engagement_tracking_denied',
    'opened_app',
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
