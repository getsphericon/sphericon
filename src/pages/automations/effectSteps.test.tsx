import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  AutomationStep,
  SavedEnrollmentTarget,
  SiteAutomationResource,
  SiteCustomFieldResource,
  SiteUpdateAutomationInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationEnrollmentTargetsListMockHandler,
  getSiteAutomationEnrollmentTargetsGetMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import {
  getSiteAutomationsListUrl,
  getSiteAutomationEnrollmentTargetsGetUrl,
  getSiteAutomationEnrollmentTargetsListUrl,
  getSiteAutomationsUpdateUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteMembershipsListMockHandler } from '../../generated/site-orval/site-memberships/site-memberships.msw.ts'
import {
  getSiteTopicChoicesListMockHandler,
  getSiteTopicsGetMockHandler,
} from '../../generated/site-orval/site-topics/site-topics.msw.ts'
import { answerOf } from '../../test/answers.ts'
import {
  draftAutomation,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { liveAutomation, page as pageOf, stepId, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'

// The canvas edits Set field, Enroll and Notify (ADR 0125): each is a node inserted on an edge, with
// its form in the side panel.

const UUID = /^[\da-f]{8}-[\da-f]{4}-4[\da-f]{3}-[89ab][\da-f]{3}-[\da-f]{12}$/
const anyId = expect.stringMatching(UUID)

const TAG: AutomationStep = { id: stepId(12), type: 'apply_tag', tag: 'vip' }

function customField(
  id: number,
  field: Pick<SiteCustomFieldResource, 'key' | 'name' | 'type'>,
): SiteCustomFieldResource {
  return {
    id: testId(id),
    ...field,
    conditionTests: { text: [], number: [], moment: [], withinLast: false, presence: [] },
    revision: 1,
    ...TIMESTAMPS,
  }
}

const CATALOGUE = [
  customField(1, { key: 'plan', name: 'Plan', type: 'string' }),
  customField(2, { key: 'courses_completed', name: 'Courses completed', type: 'number' }),
  customField(3, { key: 'is_trial', name: 'On trial', type: 'bool' }),
]

const ANN = {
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

// The Automations of the Workspace: this one (testId(5)), a nurture flow, and a birthday flow whose
// live version has a date Trigger, which cannot be enrolled into (ADR 0126).
const THIS = draftAutomation([TAG])
const NURTURE: SiteAutomationResource = liveAutomation({ id: testId(6), name: 'Nurture flow' })
const BIRTHDAY: SiteAutomationResource = liveAutomation({
  id: testId(7),
  name: 'Birthday flow',
  live: {
    number: 1,
    trigger: {
      kind: 'date',
      field: { kind: 'birthday' },
      recurrence: 'yearly',
      offsetDays: 0,
      localTime: '10:00',
    },
    exitEvents: [],
    goalEvent: null,
    steps: { id: stepId(2), steps: [] },
  },
})

const PROMOTIONS = { id: testId(31), name: 'Promotions', archived: false }

// The lists serve the kept rows, and with `archived=true` the archived ones, as the API does.
function listing<T>(kept: T[], archived: T[] = []) {
  return ({ request }: { request: Request }) =>
    pageOf(new URL(request.url).searchParams.get('archived') === 'true' ? archived : kept)
}

async function editing(steps: AutomationStep[] = [TAG]) {
  return renderEditor(
    draftAutomation(steps),
    getSiteCustomFieldsListMockHandler(pageOf(CATALOGUE)),
    getSiteMembershipsListMockHandler([ANN]),
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), (info) =>
      HttpResponse.json(listing([THIS, NURTURE, BIRTHDAY])(info)),
    ),
    getSiteAutomationEnrollmentTargetsListMockHandler(
      pageOf([{ id: NURTURE.id, name: NURTURE.name }]),
    ),
    getSiteAutomationEnrollmentTargetsGetMockHandler({
      id: NURTURE.id,
      name: NURTURE.name,
      unavailableReason: null,
    }),
    getSiteTopicChoicesListMockHandler(pageOf([PROMOTIONS])),
    getSiteTopicsGetMockHandler(PROMOTIONS),
  )
}

test('a Set field inserted on an edge, its Custom field and literal set in its panel, saves the Step', async () => {
  const { screen, saved } = await editing()

  await screen.getByRole('button', { name: 'Add a step before Apply tag' }).click()
  await screen.getByRole('menuitem', { name: 'Set a field' }).click()
  const panel = panelOf(screen, 'Set a field')
  await panel.getByRole('combobox', { name: 'Custom field' }).click()
  await screen.getByRole('option', { name: 'Courses completed' }).click()
  await expectAccessible()
  await panel.getByRole('textbox', { name: 'Value' }).fill('3')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        id: anyId,
        type: 'set_field',
        field: 'courses_completed',
        value: { kind: 'literal', value: 3 },
      },
      TAG,
    ],
  ])
})

test('the Set field form offers the input of its field type, a clear and the event as a source', async () => {
  const { screen, saved } = await editing([])

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Set a field' }).click()
  const panel = panelOf(screen, 'Set a field')
  await panel.getByRole('combobox', { name: 'Custom field' }).click()
  await expect.element(screen.getByRole('option', { name: 'On trial' })).toBeInTheDocument()
  await screen.getByRole('option', { name: 'On trial' }).click()
  await panel.getByRole('combobox', { name: 'Value' }).click()
  await screen.getByRole('option', { name: 'No' }).click()
  await panel.getByRole('combobox', { name: 'Write' }).click()
  await screen.getByRole('option', { name: 'A property of the event' }).click()
  await panel.getByRole('combobox', { name: 'Source' }).click()
  await expect
    .element(screen.getByRole('option', { name: 'The event that started the automation' }))
    .toBeInTheDocument()
  await screen.getByRole('option', { name: 'The event that started the automation' }).click()
  await panel.getByRole('textbox', { name: 'Event property' }).fill('plan')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        id: anyId,
        type: 'set_field',
        field: 'is_trial',
        value: { kind: 'property', subject: { kind: 'trigger' }, key: 'plan' },
      },
    ],
  ])
})

test('a Set field clears its Custom field', async () => {
  const { screen, saved } = await editing([])

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Set a field' }).click()
  const panel = panelOf(screen, 'Set a field')
  await panel.getByRole('combobox', { name: 'Custom field' }).click()
  await screen.getByRole('option', { name: 'Plan' }).click()
  await panel.getByRole('combobox', { name: 'Write' }).click()
  await screen.getByRole('option', { name: 'Clear the field' }).click()
  await expect.element(panel.getByRole('textbox', { name: 'Value' })).not.toBeInTheDocument()
  await save(screen)

  await expect
    .poll(saved)
    .toEqual([[{ id: anyId, type: 'set_field', field: 'plan', value: { kind: 'clear' } }]])
})

test('an Enroll saves an eligible Automation from the suggestions', async () => {
  const { screen, saved } = await editing()

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Enroll in an automation' }).click()
  const panel = panelOf(screen, 'Enroll in an automation')
  await panel.getByRole('combobox', { name: 'Automation' }).click()
  await expect.element(screen.getByRole('option', { name: 'Nurture flow' })).toBeInTheDocument()
  await expect.element(screen.getByRole('option', { name: 'Welcome flow' })).not.toBeInTheDocument()
  await expect
    .element(screen.getByRole('option', { name: 'Birthday flow' }))
    .not.toBeInTheDocument()
  await expectAccessible()
  await screen.getByRole('option', { name: 'Nurture flow' }).click()
  await save(screen)

  await expect.poll(saved).toEqual([[TAG, { id: anyId, type: 'enroll', automationId: testId(6) }]])
})

test('an Enroll searches suggestions and keeps an archived target across searches', async () => {
  const old = { id: testId(9), name: 'Former automation' }
  const enroll: AutomationStep = { id: stepId(24), type: 'enroll', automationId: old.id }
  const params: { source: string | null; search: string | null }[] = []
  const answers = new Map<string | null, { id: string; name: string }[]>([
    [null, []],
    ['absent', []],
    ['nurt', [{ id: NURTURE.id, name: NURTURE.name }]],
  ])
  const targets = new Map<string, SavedEnrollmentTarget>([
    [old.id, { ...old, unavailableReason: 'archived' }],
    [NURTURE.id, { id: NURTURE.id, name: NURTURE.name, unavailableReason: null }],
  ])
  const { screen, saved } = await renderEditor(
    draftAutomation([enroll]),
    http.get<{ workspaceId: string; targetId: string }>(
      getSiteAutomationEnrollmentTargetsGetUrl(':workspaceId', ':targetId'),
      ({ params: { targetId } }) => HttpResponse.json(answerOf(targets, targetId)),
    ),
    http.get<{ workspaceId: string }>(
      getSiteAutomationEnrollmentTargetsListUrl(':workspaceId'),
      ({ request }) => {
        const query = new URL(request.url).searchParams
        params.push({ source: query.get('sourceAutomationId'), search: query.get('search') })
        return HttpResponse.json(pageOf(answerOf(answers, query.get('search'))))
      },
    ),
  )
  await nodeButton(screen, 'Enroll in an automation').click()
  const panel = panelOf(screen, 'Enroll in an automation')
  const choice = panel.getByRole('combobox', { name: 'Automation' })
  await expect.element(choice).toHaveValue(old.name)
  await expect.element(panel.getByText(/archived/)).toBeVisible()
  await choice.fill('absent')
  await expect.poll(() => params).toContainEqual({ source: THIS.id, search: 'absent' })
  await userEvent.keyboard('{Escape}')
  await expect.element(choice).toHaveValue(old.name)
  await choice.fill('nurt')
  await expect.element(screen.getByRole('option', { name: NURTURE.name })).toBeVisible()
  await userEvent.keyboard('{ArrowDown}{Enter}')
  await expect.element(choice).toHaveValue(NURTURE.name)
  await save(screen)
  await expect.poll(saved).toEqual([[{ ...enroll, automationId: NURTURE.id }]])
})

test('a Notify names Members and a text with merge tags, and saves the Step', async () => {
  const { screen, saved } = await editing()

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Notify the team' }).click()
  const panel = panelOf(screen, 'Notify the team')
  await panel.getByRole('combobox', { name: 'Members to notify' }).click()
  await screen.getByRole('option', { name: 'Ann (ann@example.com)' }).click()
  await panel.getByRole('textbox', { name: 'Text' }).fill('Call: ')
  await panel.getByRole('button', { name: 'Insert a merge tag' }).click()
  await screen.getByRole('menuitem', { name: 'first_name' }).click()
  await expectAccessible()
  await save(screen)

  await expect
    .poll(saved)
    .toEqual([
      [
        TAG,
        { id: anyId, type: 'notify', membershipIds: [testId(21)], text: 'Call: {{ first_name }}' },
      ],
    ])
})

test('a Notify without a Member shows its error on its node and in its panel, and is not saved', async () => {
  const { screen, saved } = await editing([])

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Notify the team' }).click()
  await save(screen)

  await expect.element(nodeButton(screen, 'Notify the team', 'is required')).toBeVisible()
  await expect
    .element(
      panelOf(screen, 'Notify the team')
        .getByText(/is required|at least one/i)
        .first(),
    )
    .toBeVisible()
  expect(saved()).toEqual([])
})

test('a Member who left is shown as one who left', async () => {
  const notify: AutomationStep = {
    id: stepId(30),
    type: 'notify',
    membershipIds: [testId(21), testId(99)],
    text: 'Hi',
  }
  const { screen } = await editing([notify])

  await nodeButton(screen, 'Notify the team').click()

  await expect.element(screen.getByText('Ann (ann@example.com)').first()).toBeInTheDocument()
  await expect.element(screen.getByText('A Member who left').first()).toBeInTheDocument()
})

test('a version holding the three kinds opens editable', async () => {
  const steps: AutomationStep[] = [
    { id: stepId(30), type: 'set_field', field: 'plan', value: { kind: 'clear' } },
    { id: stepId(31), type: 'enroll', automationId: testId(6) },
    { id: stepId(32), type: 'notify', membershipIds: [testId(21)], text: 'Hi' },
  ]
  const { screen } = await editing(steps)

  await expect.element(nodeButton(screen, 'Set a field')).toBeInTheDocument()
  await expect
    .element(
      screen.getByText('This version holds a step of a kind this editor does not know', {
        exact: false,
      }),
    )
    .not.toBeInTheDocument()
  await nodeButton(screen, 'Enroll in an automation').click()
  await expect
    .element(
      panelOf(screen, 'Enroll in an automation').getByRole('combobox', { name: 'Automation' }),
    )
    .toBeEnabled()
})

test("a refused save shows the server's error on the node and in its panel", async () => {
  const refusal = 'the number field does not read this value'
  const sent: unknown[] = []
  const { screen } = await editing([])
  worker.use(
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      recording(sent, () =>
        siteRefusal(400, {
          fields: { 'steps.steps[0]': refusal },
          form: 'The request is not valid.',
        }),
      ),
    ),
  )

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Set a field' }).click()
  const panel = panelOf(screen, 'Set a field')
  await panel.getByRole('combobox', { name: 'Custom field' }).click()
  await screen.getByRole('option', { name: 'Courses completed' }).click()
  await panel.getByRole('textbox', { name: 'Value' }).fill('3')
  await save(screen)

  await expect.element(nodeButton(screen, 'Set a field', refusal)).toBeVisible()
  await expect.element(panel.getByText(refusal)).toBeVisible()
})

// The HTTP steps that can come before a node are sources of its Set field and merge tags of its
// Notify (ADR 0161); one after it is not.
const COUPON: AutomationStep = {
  id: stepId(40),
  type: 'http',
  name: 'coupon',
  url: '',
  headers: [],
  body: '{}',
  secret: '',
  hasSecret: false,
}

test('a Set field offers the response of an HTTP step before it as a source and saves it', async () => {
  const { screen, saved } = await editing([COUPON])

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Set a field' }).click()
  const panel = panelOf(screen, 'Set a field')
  await panel.getByRole('combobox', { name: 'Custom field' }).click()
  await screen.getByRole('option', { name: 'Plan' }).click()
  await panel.getByRole('combobox', { name: 'Write' }).click()
  await screen.getByRole('option', { name: 'A property of the event' }).click()
  await panel.getByRole('combobox', { name: 'Source' }).click()
  await screen.getByRole('option', { name: 'The response of the HTTP step coupon' }).click()
  await panel.getByRole('textbox', { name: 'Event property' }).fill('code')
  await save(screen)

  await expect.poll(saved).toMatchObject([
    [
      expect.objectContaining({ id: COUPON.id, type: 'http', name: 'coupon' }),
      {
        type: 'set_field',
        value: { kind: 'property', subject: { kind: 'http', name: 'coupon' }, key: 'code' },
      },
    ],
  ])
})

test('a Notify offers the status of an HTTP step before it, and none of one after it', async () => {
  const { screen } = await editing([COUPON])

  await screen.getByRole('button', { name: 'Add a step before Call a URL' }).click()
  await screen.getByRole('menuitem', { name: 'Notify the team' }).click()
  await panelOf(screen, 'Notify the team')
    .getByRole('button', { name: 'Insert a merge tag' })
    .click()
  await expect.element(screen.getByRole('menuitem', { name: 'first_name' })).toBeVisible()
  await expect
    .element(screen.getByRole('menuitem', { name: 'http.coupon.status' }))
    .not.toBeInTheDocument()
  await screen.getByRole('menuitem', { name: 'first_name' }).click()

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Notify the team' }).click()
  await screen
    .getByRole('region', { name: 'Notify the team' })
    .getByRole('button', { name: 'Insert a merge tag' })
    .click()
  await expect.element(screen.getByRole('menuitem', { name: 'http.coupon.status' })).toBeVisible()
})

test('a Set field and a Notify offer the Event a Wait for event before them received', async () => {
  const purchase: AutomationStep = {
    id: stepId(50),
    type: 'wait_for_event',
    name: 'purchase',
    timeoutSeconds: 86_400,
    awaits: {
      kind: 'event',
      matchers: [{ selection: { kind: 'customer', action: 'order.created' } }],
    },
    arrived: { id: stepId(51), steps: [] },
    timedOut: { id: stepId(52), steps: [] },
  }
  const { screen, saved } = await editing([purchase])

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Set a field' }).click()
  const panel = panelOf(screen, 'Set a field')
  await panel.getByRole('combobox', { name: 'Custom field' }).click()
  await screen.getByRole('option', { name: 'Plan' }).click()
  await panel.getByRole('combobox', { name: 'Write' }).click()
  await screen.getByRole('option', { name: 'A property of the event' }).click()
  await panel.getByRole('combobox', { name: 'Source' }).click()
  await screen
    .getByRole('option', { name: 'The event the wait for event step purchase received' })
    .click()
  await panel.getByRole('textbox', { name: 'Event property' }).fill('plan')
  await save(screen)

  await expect.poll(saved).toMatchObject([
    [
      { type: 'wait_for_event' },
      {
        type: 'set_field',
        value: { kind: 'property', subject: { kind: 'awaited', name: 'purchase' }, key: 'plan' },
      },
    ],
  ])
})

test("a Set field reading a Wait for event's Event that a path skips shows the warning", async () => {
  const purchase: AutomationStep = {
    id: stepId(50),
    type: 'wait_for_event',
    name: 'purchase',
    timeoutSeconds: 86_400,
    awaits: {
      kind: 'event',
      matchers: [{ selection: { kind: 'customer', action: 'order.created' } }],
    },
    arrived: { id: stepId(51), steps: [] },
    timedOut: { id: stepId(52), steps: [] },
  }
  const split: AutomationStep = {
    id: stepId(53),
    type: 'split',
    conversionWindowDays: 7,
    paths: [
      { id: stepId(54), weight: 50, steps: [purchase] },
      { id: stepId(55), weight: 50, steps: [] },
    ],
  }
  const set: AutomationStep = {
    id: stepId(56),
    type: 'set_field',
    field: 'plan',
    value: { kind: 'property', subject: { kind: 'awaited', name: 'purchase' }, key: 'plan' },
  }
  const { screen } = await editing([split, set])

  await nodeButton(screen, 'Set a field').click()

  await expect.element(panelOf(screen, 'Set a field').getByText(/awaited\.purchase/)).toBeVisible()
})

test('a Record opt-out names a Channel and the Automation it leaves, and saves the Step', async () => {
  const { screen, saved } = await editing()

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Record opt-out' }).click()
  const panel = panelOf(screen, 'Record opt-out')
  await panel.getByRole('combobox', { name: 'Leaves' }).click()
  await screen.getByRole('option', { name: 'One automation' }).click()
  await panel.getByRole('combobox', { name: 'Automation' }).click()
  await screen.getByRole('option', { name: 'Nurture flow' }).click()
  await expectAccessible()
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      TAG,
      {
        id: anyId,
        type: 'record_opt_out',
        channel: 'email',
        sendingSource: { kind: 'automation', automationId: testId(6) },
      },
    ],
  ])
})

test('a Record opt-out of SMS leaves everything alone and a stored one opens as saved', async () => {
  const stored: AutomationStep = {
    id: stepId(13),
    type: 'record_opt_out',
    channel: 'sms',
    sendingSource: { kind: 'everything' },
  }
  const { screen } = await editing([stored])

  await nodeButton(screen, 'Record opt-out').click()
  const panel = panelOf(screen, 'Record opt-out')

  await expect.element(panel.getByRole('combobox', { name: 'Channel' })).toHaveValue('SMS')
  await expect.element(panel.getByRole('combobox', { name: 'Leaves' })).toHaveValue('Everything')
})

test('a Record opt-out names a Topic on email and saves the Step with it', async () => {
  const { screen, saved } = await editing()

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Record opt-out' }).click()
  const panel = panelOf(screen, 'Record opt-out')
  await panel.getByRole('combobox', { name: 'Leaves' }).click()
  await screen.getByRole('option', { name: 'One topic' }).click()
  await panel.getByRole('combobox', { name: 'Topic' }).click()
  await screen.getByRole('option', { name: 'Promotions' }).click()
  await expectAccessible()
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      TAG,
      {
        id: anyId,
        type: 'record_opt_out',
        channel: 'email',
        sendingSource: { kind: 'topic', topicId: testId(31) },
      },
    ],
  ])
})

test('a Record opt-out without its Topic names the field on its node, and is not saved', async () => {
  const { screen, saved } = await editing([])

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Record opt-out' }).click()
  const panel = panelOf(screen, 'Record opt-out')
  await panel.getByRole('combobox', { name: 'Leaves' }).click()
  await screen.getByRole('option', { name: 'One topic' }).click()
  await save(screen)

  await expect.element(nodeButton(screen, 'Record opt-out', 'Topic is required')).toBeVisible()
  expect(saved()).toEqual([])
})

test('a stored Record opt-out of an archived Topic shows its name', async () => {
  const stored: AutomationStep = {
    id: stepId(13),
    type: 'record_opt_out',
    channel: 'email',
    sendingSource: { kind: 'topic', topicId: testId(32) },
  }
  const { screen } = await renderEditor(
    draftAutomation([stored]),
    getSiteCustomFieldsListMockHandler(pageOf(CATALOGUE)),
    getSiteMembershipsListMockHandler([ANN]),
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), (info) =>
      HttpResponse.json(listing([THIS])(info)),
    ),
    getSiteTopicsGetMockHandler({ id: testId(32), name: 'Old promotions', archived: true }),
  )

  await nodeButton(screen, 'Record opt-out').click()

  await expect
    .element(panelOf(screen, 'Record opt-out').getByRole('combobox', { name: 'Topic' }))
    .toHaveValue('Old promotions (archived)')
})

test('a stored Record opt-out of an archived Automation shows its name', async () => {
  const stored: AutomationStep = {
    id: stepId(13),
    type: 'record_opt_out',
    channel: 'email',
    sendingSource: { kind: 'automation', automationId: testId(9) },
  }
  const { screen } = await renderEditor(
    draftAutomation([stored]),
    getSiteCustomFieldsListMockHandler(pageOf(CATALOGUE)),
    getSiteMembershipsListMockHandler([ANN]),
    http.get<{ workspaceId: string }>(getSiteAutomationsListUrl(':workspaceId'), (info) =>
      HttpResponse.json(
        listing(
          [THIS, NURTURE],
          [liveAutomation({ id: testId(9), name: 'Old flow', archivedAt: TIMESTAMPS.createdAt })],
        )(info),
      ),
    ),
    getSiteTopicChoicesListMockHandler(pageOf([PROMOTIONS])),
    getSiteTopicsGetMockHandler(PROMOTIONS),
  )

  await nodeButton(screen, 'Record opt-out').click()

  await expect
    .element(panelOf(screen, 'Record opt-out').getByRole('combobox', { name: 'Automation' }))
    .toHaveValue('Old flow (archived)')
})
