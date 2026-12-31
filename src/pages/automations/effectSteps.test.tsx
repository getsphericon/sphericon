import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  AutomationStep,
  SavedEnrollmentTarget,
  SiteAutomationResource,
  SiteCustomFieldResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationEnrollmentTargetsListMockHandler,
  getSiteAutomationEnrollmentTargetsGetMockHandler,
} from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import {
  getSiteAutomationsListUrl,
  getSiteAutomationEnrollmentTargetsGetUrl,
  getSiteAutomationEnrollmentTargetsListUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteMembershipsListMockHandler } from '../../generated/site-orval/site-memberships/site-memberships.msw.ts'
import {
  getSiteTopicChoicesListMockHandler,
  getSiteTopicsGetMockHandler,
} from '../../generated/site-orval/site-topics/site-topics.msw.ts'
import { answerOf } from '../../test/answers.ts'
import {
  addAtEnd,
  draftAutomation,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  liveAutomation,
  page as pageOf,
  stepId,
  testId,
  TIMESTAMPS,
  UUID,
} from '../../test/payloads.ts'

// The canvas edits Set field, Enroll and Notify (ADR 0125): each is a node inserted on an edge, with
// its form in the side panel.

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

  const panel = await addAtEnd(screen, 'Notify the team')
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

// An HTTP step, whose response a Set field after it may read (ADR 0161).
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

  const panel = await addAtEnd(screen, 'Set a field')
  await panel.getByRole('combobox', { name: 'Custom field' }).click()
  await screen.getByRole('option', { name: 'Plan' }).click()
  await panel.getByRole('radio', { name: 'A property of the event' }).click()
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

test('a Record opt-out names a Channel and the Automation it leaves, and saves the Step', async () => {
  const { screen, saved } = await editing()

  const panel = await addAtEnd(screen, 'Record opt-out')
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
