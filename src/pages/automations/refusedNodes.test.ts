import { expect, test } from 'vitest'

import type { SiteUpdateAutomationInput } from '../../generated/site/types.gen.ts'
import { stepId } from '../../test/payloads.ts'
import { fieldProblems } from '../../test/problem.ts'
import { TRIGGER_NODE_ID } from './flowLayout.ts'
import { refusedNodes } from './refusedNodes.ts'

// A Save's body: a date Trigger, then a Wait, an email, a Wait until on a date and a Branch whose
// path holds a Tag, each Step sent with its id.
const SENT: SiteUpdateAutomationInput = {
  name: 'Trial flow',
  trigger: {
    kind: 'date',
    field: { kind: 'customField', key: 'trial_ends_at' },
    recurrence: 'once',
    offsetDays: 0,
    localTime: '10:00',
  },
  exitEvents: [],
  goalEvent: null,
  steps: {
    id: stepId(1),
    steps: [
      { id: stepId(11), type: 'wait', seconds: 60 },
      {
        id: stepId(12),
        type: 'email',
        subject: 'Hi',
        previewText: '',
        integrationId: null,
        doc: [{ type: 'heading', props: { level: 9 }, content: [] }],
      },
      {
        id: stepId(22),
        type: 'wait_until',
        until: {
          form: 'date',
          field: { kind: 'customField', key: 'trial_ends_at' },
          recurrence: 'once',
          offsetDays: 400,
          localTime: '10:00',
        },
      },
      {
        id: stepId(30),
        type: 'branch',
        paths: [
          {
            id: stepId(31),
            condition: {
              kind: 'group',
              combinator: 'and',
              entries: [{ kind: 'tag', name: 'vip', operator: 'has' }],
            },
            steps: [{ id: stepId(32), type: 'apply_tag', tag: 'buyer' }],
          },
        ],
        otherwise: { id: stepId(33), steps: [] },
      },
    ],
  },
}

// A 400 that lists these messages by location in the body sent.
function refusal(errors: Record<string, string[]>) {
  return {
    code: 'invalid_request',
    status: 400,
    title: 'Bad Request',
    detail: 'Refused',
    errors: fieldProblems(errors),
  }
}

// Each node a refusal is placed on, with the message it shows of the node and under its fields.
function placed(error: unknown) {
  const nodes = refusedNodes(error, SENT)
  return nodes && [...nodes].map(([node, { message, fields }]) => [node, message, fields])
}

test('a refusal of a Step as a whole lands on the Step at its location', () => {
  expect(placed(refusal({ 'steps.steps[1]': ['heading level 9 is not allowed'] }))).toEqual([
    [stepId(12), 'heading level 9 is not allowed', {}],
  ])
})

test("a refusal of the Trigger as a whole lands on the Trigger's node, and one of its date's fields under that field", () => {
  expect(placed(refusal({ trigger: ['no Custom field "trial_ends_at"'] }))).toEqual([
    [TRIGGER_NODE_ID, 'no Custom field "trial_ends_at"', {}],
  ])
  expect(
    placed(
      refusal({ 'trigger.localTime': ['must match HH:MM'], 'trigger.offsetDays': ['too far'] }),
    ),
  ).toEqual([[TRIGGER_NODE_ID, null, { localTime: ['must match HH:MM'], days: ['too far'] }]])
})

test("a refusal of an Event Trigger's part is the node's, since its controls are no form's", () => {
  const sent = { ...SENT, trigger: { kind: 'event', action: 'paid' } }
  const nodes = refusedNodes(refusal({ 'trigger.cooldownHours': ['too long'] }), sent)

  expect(nodes && [...nodes.values()].map(({ message, fields }) => [message, fields])).toEqual([
    ['too long', {}],
  ])
})

test("a refusal of a field inside a Step lands under that field of the Step's form, and one inside a fork on the deepest Step", () => {
  expect(placed(refusal({ 'steps.steps[2].until.offsetDays': ['must be at most 365'] }))).toEqual([
    [stepId(22), null, { days: ['must be at most 365'] }],
  ])
  expect(placed(refusal({ 'steps.steps[3].paths[0].steps[0].tag': ['too long'] }))).toEqual([
    [stepId(32), null, { tag: ['too long'] }],
  ])
  expect(placed(refusal({ 'steps.steps[3].paths[0].condition': ['tests nothing'] }))).toEqual([
    [stepId(30), null, { 'paths[0].condition': ['tests nothing'] }],
  ])
})

test("a Wait for event's awaited part and a Set field's write are the form's own names", () => {
  const sent = {
    steps: {
      id: stepId(1),
      steps: [
        { id: stepId(2), type: 'set_field', field: 'plan', value: { kind: 'property', key: 'x' } },
        { id: stepId(3), type: 'wait_for_event', name: 'paid', awaits: { matchers: [{}] } },
      ],
    },
  }
  const nodes = refusedNodes(
    refusal({
      'steps.steps[0].value.key': ['blank'],
      'steps.steps[0].field': ['unknown'],
      'steps.steps[1].awaits.matchers[0].action': ['blank'],
      'steps.steps[1].timeoutSeconds': ['too short'],
    }),
    sent,
  )

  expect(nodes && [...nodes].map(([node, { fields }]) => [node, fields])).toEqual([
    [stepId(2), { key: ['blank'], field: ['unknown'] }],
    [stepId(3), { 'matchers[0].action': ['blank'], timeoutSeconds: ['too short'] }],
  ])
})

test('a refusal of two nodes places each its own messages, in the order listed', () => {
  expect(
    placed(
      refusal({
        'trigger.localTime': ['must match HH:MM', 'a second message'],
        'steps.steps[2].until.offsetDays': ['must be at most 365'],
      }),
    ),
  ).toEqual([
    [TRIGGER_NODE_ID, null, { localTime: ['must match HH:MM', 'a second message'] }],
    [stepId(22), null, { days: ['must be at most 365'] }],
  ])
})

// The page then shows it as it shows any refusal.
test('a refusal that lists no field, or one no node holds, is placed on none', () => {
  expect(placed({ status: 400, detail: 'Refused' })).toBeNull()
  expect(placed(refusal({}))).toBeNull()
  expect(placed(refusal({ name: ['too long'] }))).toBeNull()
  expect(placed(refusal({ 'steps.steps[1]': ['refused'], name: ['too long'] }))).toBeNull()
})
