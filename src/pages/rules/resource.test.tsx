import { useQuery } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  RuleCondition as zRuleCondition,
  RuleTriggerEvent as zRuleTriggerEvent,
  SiteUpdateRuleInput as zSiteUpdateRuleInput,
} from '../../generated/site-orval/forms.ts'
import type {
  RuleCondition,
  SiteRuleResource,
  SiteCreateRuleInput,
  SiteUpdateRuleInput,
  RevisionInput,
  DryRunRuleInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationEnrollmentTargetsListMockHandler,
  getSiteAutomationEnrollmentTargetsGetMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteAutomationEnrollmentTargetsGetUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import {
  getSiteEventsActionsMockHandler,
  getSiteEventsListMockHandler,
} from '../../generated/site-orval/site-events/site-events.msw.ts'
import { getSiteMembershipsListMockHandler } from '../../generated/site-orval/site-memberships/site-memberships.msw.ts'
import {
  getSiteRulesGetMockHandler,
  getSiteRulesReviewMockHandler,
} from '../../generated/site-orval/site-rules/site-rules.msw.ts'
import {
  getSiteRulesCreateUrl,
  getSiteRulesGetQueryOptions,
  getSiteRulesGetUrl,
  getSiteRulesCreateFiringPreviewUrl,
  getSiteRulesPublishUrl,
  getSiteRulesRevertUrl,
  getSiteRulesReviewUrl,
  getSiteRulesUpdateUrl,
} from '../../generated/site-orval/site-rules/site-rules.ts'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { Route as rulesCreateRoute } from '../../routes/workspaces/$workspaceId/rules/new.tsx'
import { answerOf } from '../../test/answers.ts'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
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
import { requestGate } from '../../test/requestGate.ts'
import { routeMount } from '../../test/routeMount.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { RuleCreatePage, RuleEditPage } from './resource.tsx'

const REFRESH_RULE = 'Refresh rule'

const CONDITION: RuleCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'attribute',
      attribute: 'email',
      test: { kind: 'text', operator: 'contains', value: '@x' },
    },
  ],
}

const STORED: SiteRuleResource = ruleRead({
  activatedAt: null,
  discardedAt: null,
  id: testId(7),
  name: 'Tag signups',
  activityState: 'inactive',
  live: null,
  draft: {
    number: 1,
    triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
    condition: CONDITION,
    actions: [ruleAction({ type: 'apply_tag', tag: 'new' })],
  },
  revision: 1,
  ...TIMESTAMPS,
})

// Published as version 1, with a draft above it that applies another Tag.
const EDITED: SiteRuleResource = ruleRead({
  ...STORED,
  activityState: 'active',
  live: {
    number: 1,
    condition: EMPTY_CONDITION,
    triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
    actions: [ruleAction({ type: 'apply_tag', tag: 'live' })],
  },
  draft: {
    number: 2,
    condition: EMPTY_CONDITION,
    triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
    actions: [ruleAction({ type: 'apply_tag', tag: 'drafted' })],
  },
})

const CREATE_ROUTE = routeMount(rulesCreateRoute, { workspaceId: '101' })
const EDIT_ROUTE = routeMount(rulesEditRoute, { workspaceId: '101', ruleId: testId(7) })

// Everything the rule form reads besides the rule itself: the known events (trigger picker and
// condition builder) and the custom fields (condition builder).
function serveCatalogue() {
  worker.use(
    getSiteEventsActionsMockHandler(eventActions(['signed_up', 'purchased'])),
    getSiteCustomFieldsListMockHandler(page([])),
    getSiteEventsListMockHandler(page([])),
  )
}

function RefetchRule() {
  const query = useQuery(getSiteRulesGetQueryOptions('101', testId(7)))
  return (
    <>
      <button
        type="button"
        onClick={() => {
          void query.refetch()
        }}
      >
        {REFRESH_RULE}
      </button>
      <output>{query.data?.name}</output>
    </>
  )
}

test('creating a rule sends its name, trigger events, empty condition and actions, then opens the editor', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateRuleInput>(
      getSiteRulesCreateUrl(':workspaceId'),
      recording(bodies, { ...STORED, id: testId(42) }, 201),
    ),
  )

  const { screen, router } = await renderWithRouter(<RuleCreatePage />, CREATE_ROUTE)

  await screen.getByLabelText('Name', { exact: false }).fill('Tag signups')
  await screen.getByRole('combobox', { name: 'Trigger events' }).fill('signed_up')
  await userEvent.keyboard('{Enter}')
  await screen.getByRole('button', { name: 'Add action' }).click()
  await screen.getByLabelText('Tag').fill('new')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        name: 'Tag signups',
        triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
        condition: EMPTY_CONDITION,
        actions: [ruleAction({ type: 'apply_tag', tag: 'new' })],
      },
    ])
  await expect.element(screen.getByText('Rule created')).toBeInTheDocument()
  await expectAccessible()
  await expect
    .poll(() => router.state.location.pathname)
    .toBe(routeMount(rulesEditRoute, { workspaceId: '101', ruleId: testId(42) }).initialPath)
})

test('a rule without trigger events is rejected before anything is sent', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    http.post<{ workspaceId: string }, SiteCreateRuleInput>(
      getSiteRulesCreateUrl(':workspaceId'),
      recording(bodies, STORED, 201),
    ),
  )

  const { screen } = await renderWithRouter(<RuleCreatePage />, CREATE_ROUTE)

  await screen.getByLabelText('Name', { exact: false }).fill('No trigger')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  expect(bodies).toEqual([])
})

test('editing shows the stored rule and saves a change, a removed action included', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    getSiteRulesGetMockHandler(STORED),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(
        bodies,
        ruleRead({
          ...STORED,
          name: 'Renamed',
          draft: {
            number: 1,
            triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
            condition: CONDITION,
            actions: [],
          },
        }),
      ),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Tag signups')
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('new')
  // The status line of its page is on its edit page too.
  await expect.element(screen.getByText('Not published yet')).toBeVisible()

  await screen.getByLabelText('Name', { exact: false }).fill('Renamed')
  await screen.getByRole('button', { name: 'Remove action' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.poll(() => bodies).toEqual([{ ...STORED, name: 'Renamed', actions: [] }])
  await expect.element(screen.getByText('Rule updated')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

// The editor's Publish asks first too, with the same review as the Rule's page.
test('Publish from the editor confirms with the draft review', async () => {
  const published: string[] = []
  serveCatalogue()
  worker.use(
    getSiteRulesGetMockHandler(STORED),
    getSiteRulesReviewMockHandler({
      ...EMPTY_PUBLICATION_REVIEW,
      authors: [inAppAuthor('Ada Lovelace')],
    }),
    http.post<{ workspaceId: string; ruleId: string }, RevisionInput>(
      getSiteRulesPublishUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        published.push(params.ruleId)
        return HttpResponse.json(
          ruleRead({ ...STORED, activityState: 'active', live: STORED.draft, draft: null }),
        )
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Publish' }).click()

  await expect
    .element(
      screen
        .getByRole('dialog', { name: 'Publish this rule?' })
        .getByRole('list', { name: 'Authors' })
        .getByText('Ada Lovelace in the app'),
    )
    .toBeVisible()
  await expectAccessible()
  expect(published).toEqual([])
  await confirmPublish(screen, 'Publish this rule?')

  await expect.poll(() => published).toEqual([testId(7)])
  await expect.element(screen.getByText('Rule published')).toBeInTheDocument()
})

// The editor's Publish names the revision its review was read on, not the one the editor read
// (ADR 0205); a draft changed again while the review is open is refused, and the refusal is said.
test('Publish from the editor names the revision its review was read on, and a refusal is said', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    getSiteRulesGetMockHandler(STORED),
    getSiteRulesReviewMockHandler({ ...EMPTY_PUBLICATION_REVIEW, revision: 3 }),
    http.post<{ workspaceId: string; ruleId: string }, RevisionInput>(
      getSiteRulesPublishUrl(':workspaceId', ':ruleId'),
      async ({ request }) => {
        bodies.push(await request.json())
        return siteRefusal(409, { fields: {}, form: 'Changed' })
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, 'Publish this rule?')

  await expect.poll(() => bodies).toEqual([{ revision: 3 }])
  await expect.element(screen.getByText('Failed to change rule status')).toBeInTheDocument()
})

const welcomeTarget = { id: testId(5), name: 'Welcome flow' }
const nurtureTarget = { id: testId(6), name: 'Nurture flow' }
const birthdayTarget = { id: testId(7), name: 'Birthday flow' }

const ENROLLING = ruleRead({
  ...STORED,
  draft: {
    number: 1,
    triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
    condition: CONDITION,
    actions: [ruleAction({ type: 'enroll', automationId: testId(5) })],
  },
})

// The review a Publish is confirmed on is a submit of the Rule's form (ADR 0203): a draft the
// server would not publish is refused there, at the field it names, and nothing opens.
test("Publish of a draft whose review is refused shows the refusal under the Action's Automation", async () => {
  const published: string[] = []
  serveCatalogue()
  worker.use(
    getSiteAutomationEnrollmentTargetsListMockHandler(page([welcomeTarget])),
    getSiteAutomationEnrollmentTargetsGetMockHandler({ ...welcomeTarget, unavailableReason: null }),
    getSiteRulesGetMockHandler(ENROLLING),
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesReviewUrl(':workspaceId', ':ruleId'),
      () => siteRefusal(400, { fields: { 'actions[0].automationId': 'automation not found' } }),
    ),
    http.post<{ workspaceId: string; ruleId: string }, RevisionInput>(
      getSiteRulesPublishUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        published.push(params.ruleId)
        return HttpResponse.json(ENROLLING)
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Publish' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Automation' }))
    .toHaveAccessibleDescription(/automation not found/)
  await expect
    .element(screen.getByRole('dialog', { name: 'Publish this rule?' }))
    .not.toBeInTheDocument()
  await expect.element(screen.getByText('Failed to change rule status')).not.toBeInTheDocument()
  expect(published).toEqual([])
})

test('an enroll action picks one of the automations and saves it', async () => {
  const bodies: unknown[] = []
  const targets = new Map([welcomeTarget, nurtureTarget].map((target) => [target.id, target]))
  serveCatalogue()
  worker.use(
    getSiteAutomationEnrollmentTargetsListMockHandler(page([welcomeTarget, nurtureTarget])),
    http.get<{ workspaceId: string; targetId: string }>(
      getSiteAutomationEnrollmentTargetsGetUrl(':workspaceId', ':targetId'),
      ({ params }) =>
        HttpResponse.json({
          ...answerOf(targets, params.targetId),
          unavailableReason: null,
        }),
    ),
    getSiteRulesGetMockHandler(ENROLLING),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect
    .element(screen.getByRole('combobox', { name: 'Automation' }))
    .toHaveValue('Welcome flow')
  await screen.getByRole('combobox', { name: 'Automation' }).click()
  await screen.getByRole('option', { name: 'Nurture flow' }).click()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...ENROLLING,
        actions: [ruleAction({ type: 'enroll', automationId: testId(6) })],
      },
    ])
})

test('an inaccessible target loses its label even when a cached page still offers it', async () => {
  serveCatalogue()
  worker.use(
    getSiteRulesGetMockHandler(ENROLLING),
    getSiteAutomationEnrollmentTargetsListMockHandler(page([welcomeTarget, nurtureTarget])),
    getSiteAutomationEnrollmentTargetsGetMockHandler({ ...welcomeTarget, unavailableReason: null }),
  )
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  const picker = screen.getByRole('combobox', { name: 'Automation' })
  await expect.element(picker).toHaveValue(welcomeTarget.name)
  await picker.click()
  worker.use(
    http.get<{ workspaceId: string; targetId: string }>(
      getSiteAutomationEnrollmentTargetsGetUrl(':workspaceId', ':targetId'),
      () => siteRefusal(404),
    ),
  )
  await screen.getByRole('option', { name: nurtureTarget.name }).click()
  await expect.element(screen.getByText(/saved automation is no longer available/)).toBeVisible()
  await expect.element(picker).toHaveValue('')
  await picker.click()
  await expect.element(screen.getByRole('option', { name: welcomeTarget.name })).toBeVisible()
  await expect
    .element(screen.getByRole('option', { name: nurtureTarget.name }))
    .not.toBeInTheDocument()
})

test('an enroll action does not offer an automation a date starts', async () => {
  serveCatalogue()
  worker.use(
    getSiteAutomationEnrollmentTargetsListMockHandler(page([welcomeTarget])),
    getSiteAutomationEnrollmentTargetsGetMockHandler({ ...welcomeTarget, unavailableReason: null }),
    getSiteRulesGetMockHandler(ENROLLING),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('combobox', { name: 'Automation' }).click()

  await expect.element(screen.getByRole('option', { name: 'Welcome flow' })).toBeInTheDocument()
  await expect
    .element(screen.getByRole('option', { name: 'Birthday flow' }))
    .not.toBeInTheDocument()
})

test('a stored enroll action shows the name of an automation that a date starts by now', async () => {
  serveCatalogue()
  worker.use(
    getSiteAutomationEnrollmentTargetsListMockHandler(page([])),
    getSiteAutomationEnrollmentTargetsGetMockHandler({
      ...birthdayTarget,
      unavailableReason: 'dateTrigger',
    }),
    getSiteRulesGetMockHandler(
      ruleRead({
        ...STORED,
        draft: {
          number: 1,
          triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
          condition: CONDITION,
          actions: [ruleAction({ type: 'enroll', automationId: birthdayTarget.id })],
        },
      }),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect
    .element(screen.getByRole('combobox', { name: 'Automation' }))
    .toHaveValue('Birthday flow')
})

const OWNER = {
  id: testId(21),
  userId: testId(10),
  name: 'Ann',
  email: 'ann@example.com',
  role: 'owner' as const,
  source: 'creator' as const,
  deactivatedAt: null,
  hasJoinLink: false,
  createdAt: '2026-01-01T00:00:00Z',
}

const NOTIFYING = ruleRead({
  ...STORED,
  draft: {
    number: 1,
    triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
    condition: CONDITION,
    actions: [ruleAction({ type: 'notify', membershipIds: [testId(21), testId(99)], text: 'Hi' })],
  },
})

test('a notify action shows a Member who left as such and saves the chosen Members and text', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    getSiteMembershipsListMockHandler([OWNER]),
    getSiteRulesGetMockHandler(NOTIFYING),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByText('Ann (ann@example.com)').first()).toBeInTheDocument()
  await expect.element(screen.getByText('A Member who left').first()).toBeInTheDocument()
  await screen.getByRole('textbox', { name: 'Text' }).fill('Call them: {{ first_name }}')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...NOTIFYING,
        actions: [
          ruleAction({
            type: 'notify',
            membershipIds: [testId(21), testId(99)],
            text: 'Call them: {{ first_name }}',
          }),
        ],
      },
    ])
})

test('a notify action with no Member shows the refusal under its Members', async () => {
  serveCatalogue()
  worker.use(
    getSiteMembershipsListMockHandler([OWNER]),
    getSiteRulesGetMockHandler(
      ruleRead({
        ...STORED,
        draft: {
          number: 1,
          triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
          condition: CONDITION,
          actions: [ruleAction({ type: 'notify', membershipIds: [], text: 'Hi' })],
        },
      }),
    ),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      () =>
        siteRefusal(400, { fields: { 'actions[0].membershipIds': 'name at least one Member' } }),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByText('name at least one Member')).toBeInTheDocument()
})

// A recorded Event the try picks.
const RECORDED_EVENT = {
  id: testId(55),
  subjectId: 's',
  email: null,
  properties: null,
  contactId: null,
  emailSubject: null,
  tag: null,
  customField: null,
  automation: null,
  topic: null,
  broadcast: null,
  action: 'signed_up',
  occurredAt: '2026-01-02T00:00:00Z',
  createdAt: '2026-01-02T00:00:00Z',
}

test('trying the rule on a recorded event shows whether it would fire and which actions would run', async () => {
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    getSiteRulesGetMockHandler(STORED),
    getSiteEventsListMockHandler(page([RECORDED_EVENT])),
    http.post<{ workspaceId: string; ruleId: string }, DryRunRuleInput>(
      getSiteRulesCreateFiringPreviewUrl(':workspaceId', ':ruleId'),
      recording(bodies, {
        outcome: 'would_fire',
        actions: [{ type: 'apply_tag', summary: 'Apply tag "new"' }],
      }),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Try on an event' }).click()
  await screen.getByRole('combobox', { name: 'Event' }).click()
  await screen.getByRole('option', { name: /signed_up/ }).click()
  await screen.getByRole('button', { name: 'Try the rule' }).click()

  await expect.poll(() => bodies).toEqual([{ eventId: testId(55) }])
  await expect.element(screen.getByText('Would fire. These actions would run:')).toBeInTheDocument()
  await expect.element(screen.getByText('Apply tag "new"')).toBeInTheDocument()
})

// The try's Event is a small form of its own: none picked is required, and nothing is tried or
// saved; a refusal of the Event shows under it, and one that names no field above the outcome.
test('trying the rule with no event picked says one is needed, and a refusal shows where it belongs', async () => {
  const tried: unknown[] = []
  const saved: unknown[] = []
  let answer = siteRefusal(400, { fields: { eventId: 'the event is no longer stored' } })
  serveCatalogue()
  worker.use(
    getSiteRulesGetMockHandler(STORED),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(saved, STORED),
    ),
    getSiteEventsListMockHandler(page([RECORDED_EVENT])),
    http.post<{ workspaceId: string; ruleId: string }, DryRunRuleInput>(
      getSiteRulesCreateFiringPreviewUrl(':workspaceId', ':ruleId'),
      async ({ request }) => {
        tried.push(await request.json())
        return answer
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('button', { name: 'Try on an event' }).click()
  // The Popover focuses the Event's search, which opens its options over the button.
  await screen.getByText('Try the saved rule on a recorded event', { exact: false }).click()
  await screen.getByRole('button', { name: 'Try the rule' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Event' }))
    .toHaveAccessibleDescription('This field is required')
  expect(tried).toEqual([])
  await screen.getByRole('combobox', { name: 'Event' }).click()
  await screen.getByRole('option', { name: /signed_up/ }).click()
  await screen.getByRole('button', { name: 'Try the rule' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Event' }))
    .toHaveAccessibleDescription('the event is no longer stored')
  answer = siteRefusal(404, { fields: {}, form: 'the rule is gone' })
  await screen.getByRole('button', { name: 'Try the rule' }).click()

  await expect.element(screen.getByText('Failed to try the rule')).toBeVisible()
  await expect.element(screen.getByText('the rule is gone')).toBeVisible()
  expect(tried).toEqual([{ eventId: testId(55) }, { eventId: testId(55) }])
  expect(saved).toEqual([])
})

test('the editor edits the draft of a live rule, and Publish waits for unsaved changes', async () => {
  serveCatalogue()
  worker.use(getSiteRulesGetMockHandler(EDITED))

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect.element(screen.getByLabelText('Tag')).toHaveValue('drafted')
  await expect.element(screen.getByText('Unpublished changes')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
  await expect.element(screen.getByRole('button', { name: 'Try on an event' })).toBeEnabled()
  await screen.getByLabelText('Tag').fill('edited')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Try on an event' })).toBeDisabled()
})

test('after a revert the editor shows the live version', async () => {
  const reverted: string[] = []
  const afterRevert = ruleRead({ ...EDITED, draft: null })
  // The draft also tests the email, which the live version does not.
  let stored = ruleRead({
    ...EDITED,
    draft: {
      number: 2,
      condition: CONDITION,
      triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
      actions: [ruleAction({ type: 'apply_tag', tag: 'drafted' })],
    },
  })
  serveCatalogue()
  worker.use(
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesGetUrl(':workspaceId', ':ruleId'),
      () => HttpResponse.json(stored),
    ),
    http.post<{ workspaceId: string; ruleId: string }>(
      getSiteRulesRevertUrl(':workspaceId', ':ruleId'),
      ({ params }) => {
        reverted.push(params.ruleId)
        stored = afterRevert
        return HttpResponse.json(afterRevert)
      },
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('drafted')
  await expect.element(screen.getByRole('textbox', { name: 'Value' })).toHaveValue('@x')
  await screen.getByRole('button', { name: 'Revert' }).click()
  await screen.getByRole('dialog').getByRole('button', { name: 'Revert' }).click()

  await expect.poll(() => reverted).toEqual([testId(7)])
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('live')
  await expect.element(screen.getByRole('textbox', { name: 'Value' })).not.toBeInTheDocument()
})

test('a background refetch preserves unfinished structured edits and their dirty state', async () => {
  let latest = STORED
  serveCatalogue()
  worker.use(
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesGetUrl(':workspaceId', ':ruleId'),
      () => HttpResponse.json(latest),
    ),
  )

  const { screen } = await renderWithRouter(
    <>
      <RefetchRule />
      <RuleEditPage />
    </>,
    EDIT_ROUTE,
  )
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('new')
  await screen.getByLabelText('Tag').fill('unfinished')
  latest = ruleRead({ ...STORED, name: 'Refetched name' })
  await screen.getByRole('button', { name: REFRESH_RULE }).click()

  await expect.element(screen.getByRole('status')).toHaveTextContent('Refetched name')
  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Tag signups')
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('unfinished')
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
})

// A server whose first write waits at the gate until released; it then holds what it was sent as
// the draft above the live version.
function gatedRuleServer(initial: SiteRuleResource) {
  const gate = requestGate()
  let server = initial
  worker.use(
    http.get<{ workspaceId: string; ruleId: string }>(
      getSiteRulesGetUrl(':workspaceId', ':ruleId'),
      () => HttpResponse.json(server),
    ),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      async ({ request }) => {
        const { name, triggerEvents, condition, actions } = zSiteUpdateRuleInput.parse(
          await request.json(),
        )
        await gate.hold()
        const number = server.draft?.number ?? (server.live?.number ?? 0) + 1
        server = ruleRead({
          ...server,
          name,
          draft: {
            number,
            triggerEvents: zRuleTriggerEvent.array().parse(triggerEvents),
            condition: zRuleCondition.parse(condition),
            actions: actions.map((action) => ruleAction(action)),
          },
        })
        return HttpResponse.json(server)
      },
    ),
  )
  return gate
}

test.each([
  ['a live rule without a draft', ruleRead({ ...EDITED, draft: null }), 'live'],
  ['a rule with a draft', EDITED, 'drafted'],
])(
  'on %s, Save blocks the form until it is acknowledged, then the saved rule is clean',
  async (_case, rule, tag) => {
    serveCatalogue()
    const gate = gatedRuleServer(rule)

    const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
    await expect.element(screen.getByLabelText('Tag')).toHaveValue(tag)
    await screen.getByLabelText('Tag').fill('saved')
    await screen.getByRole('button', { name: 'Save' }).click()
    await gate.received

    await expect.element(screen.getByLabelText('Name', { exact: false })).toBeDisabled()
    await expect.element(screen.getByLabelText('Tag')).toBeDisabled()
    await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
    gate.release()

    await expect.element(screen.getByText('Rule updated')).toBeInTheDocument()
    await expect.element(screen.getByText('Unpublished changes')).toBeInTheDocument()
    await expect.element(screen.getByLabelText('Tag')).toBeEnabled()
    await expect.element(screen.getByLabelText('Tag')).toHaveValue('saved')
    await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
  },
)

test('the editor offers Resume for a paused live rule until it has unsaved changes', async () => {
  serveCatalogue()
  worker.use(
    getSiteRulesGetMockHandler(ruleRead({ ...EDITED, activityState: 'inactive', draft: null })),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  const resume = screen.getByRole('button', { name: 'Resume' })
  await expect.element(resume).toBeEnabled()
  await screen.getByLabelText('Tag').fill('edited')
  await expect.element(resume).toBeDisabled()
})

test('Publish and Revert wait while Save is pending', async () => {
  serveCatalogue()
  const gate = gatedRuleServer(EDITED)

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
  await screen.getByRole('button', { name: 'Save' }).click()
  await gate.received

  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeDisabled()
  gate.release()
  await expect.element(screen.getByText('Rule updated')).toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

// Publish and Revert act on the stored draft: while the form holds changes, they wait for Save,
// and once the changes are typed back they act again.
test('Publish and Revert wait while the form holds unsaved changes', async () => {
  serveCatalogue()
  worker.use(getSiteRulesGetMockHandler(EDITED))

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeEnabled()
  await screen.getByLabelText('Tag').fill('edited')

  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeDisabled()
  await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeDisabled()
  await screen.getByLabelText('Tag').fill('drafted')
  await expect.element(screen.getByRole('button', { name: 'Revert' })).toBeEnabled()
  await expect.element(screen.getByRole('button', { name: 'Publish' })).toBeEnabled()
})

// Every kind of leaf a Rule's Condition admits besides a Segment's own, as the server stores it.
const WITH_PROPERTY: RuleCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'property',
      of: { kind: 'trigger' },
      key: 'url',
      test: { kind: 'text', operator: 'beginsWith', value: '/pricing' },
    },
    {
      kind: 'group',
      combinator: 'or',
      entries: [
        {
          kind: 'property',
          of: { kind: 'trigger' },
          key: 'order.total',
          test: { kind: 'number', operator: 'gt', value: 100 },
        },
        { kind: 'tag', name: 'vip', operator: 'doesNotHave' },
        {
          kind: 'attribute',
          attribute: 'email',
          test: { kind: 'text', operator: 'contains', value: '@x' },
        },
        {
          kind: 'event',
          selection: { kind: 'customer', action: 'purchased' },
          operator: 'atMost',
          times: 0,
        },
      ],
    },
  ],
}

test("a Rule's Condition edited in the builder is saved in the typed shape it was read in", async () => {
  const bodies: unknown[] = []
  const withProperty = ruleRead({
    ...STORED,
    draft: {
      number: 1,
      triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
      condition: WITH_PROPERTY,
      actions: [],
    },
  })
  serveCatalogue()
  worker.use(
    getSiteRulesGetMockHandler(withProperty),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  // The first rule is the top-level property, url.
  const key = screen
    .getByRole('group', { name: 'Rule 1', exact: true })
    .getByLabelText('Event property name')
  await expect.element(key).toHaveValue('url')
  await key.fill('path')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...withProperty,
        condition: {
          ...WITH_PROPERTY,
          entries: [
            {
              kind: 'property',
              of: { kind: 'trigger' },
              key: 'path',
              test: { kind: 'text', operator: 'beginsWith', value: '/pricing' },
            },
            WITH_PROPERTY.entries[1],
          ],
        },
      },
    ])
})

// A property's key cleared in the builder leaves a Condition the Rule cannot hold yet: Save refuses
// it, and saves once the key is typed again.
test("a Rule's Condition with a property's key cleared is refused, then saves once it is typed", async () => {
  const bodies: unknown[] = []
  const keyed: RuleCondition = {
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'property',
        of: { kind: 'trigger' },
        key: 'url',
        test: { kind: 'text', operator: 'beginsWith', value: '/pricing' },
      },
    ],
  }
  const keyedRule = ruleRead({
    ...STORED,
    draft: {
      number: 1,
      triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
      condition: keyed,
      actions: [],
    },
  })
  serveCatalogue()
  worker.use(
    getSiteRulesGetMockHandler(keyedRule),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, STORED),
    ),
  )

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  const key = screen.getByLabelText('Event property name')
  await expect.element(key).toHaveValue('url')
  await key.fill('')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  expect(bodies).toEqual([])

  await key.fill('path')
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect
    .poll(() => bodies)
    .toEqual([
      {
        ...keyedRule,
        condition: {
          kind: 'group',
          combinator: 'and',
          entries: [
            {
              kind: 'property',
              of: { kind: 'trigger' },
              key: 'path',
              test: { kind: 'text', operator: 'beginsWith', value: '/pricing' },
            },
          ],
        },
      },
    ])
})

// The Condition builder's caveat on a test of an open (ADR 0189).
const WEAK_OPEN_WARNING =
  'Email opens are a weak signal because mail apps can open messages automatically or block tracking images. Clicks are a stronger signal.'

test.each([
  ['email.opened', [WEAK_OPEN_WARNING]],
  ['message.clicked', []],
] as const)('saving a Rule that counts %s explains weak opens', async (action, warnings) => {
  const condition: RuleCondition = {
    ...EMPTY_CONDITION,
    entries: [
      {
        kind: 'event',
        selection: { kind: 'system', action, channels: ['email'] },
        operator: 'atLeast',
        times: 1,
      },
    ],
  }
  const stored = ruleRead({
    ...STORED,
    draft: {
      number: 1,
      triggerEvents: [{ selection: { kind: 'customer', action: 'signed_up' } }],
      condition,
      actions: [],
    },
  })
  const bodies: unknown[] = []
  serveCatalogue()
  worker.use(
    getSiteEventsActionsMockHandler(eventActions([action, 'signed_up'])),
    getSiteRulesGetMockHandler(stored),
    http.put<{ workspaceId: string; ruleId: string }, SiteUpdateRuleInput>(
      getSiteRulesUpdateUrl(':workspaceId', ':ruleId'),
      recording(bodies, stored),
    ),
  )
  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByLabelText('Name', { exact: false }).fill('Engaged')
  const warning = screen.getByText(/clicks are a stronger signal/i)
  await expect.poll(() => warning.elements().map((el) => el.textContent)).toEqual(warnings)
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.poll(() => bodies).toMatchObject([{ name: 'Engaged', condition }])
})
