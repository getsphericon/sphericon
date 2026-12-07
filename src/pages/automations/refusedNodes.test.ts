import { expect, test } from 'vitest'

import type { UpdateAutomationInput } from '../../generated/site/types.gen.ts'
import { stepId } from '../../test/payloads.ts'
import { TRIGGER_NODE_ID } from './flowLayout.ts'
import { refusedNodes } from './refusedNodes.ts'

// A Save's body: a date Trigger, then a Wait, an email, a Wait until on a date and a Branch whose
// path holds a Tag, each Step sent with its id.
const SENT: UpdateAutomationInput = {
  revision: 1,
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
        integrationId: null,
        doc: {
          type: 'doc',
          content: [
            {
              type: 'container',
              content: [
                { type: 'heading', attrs: { level: 9 }, content: [{ type: 'text', text: 'Hi' }] },
              ],
            },
          ],
        },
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

// A 422 that lists these messages by location in the body sent.
function refusal(errors: Record<string, string[]>) {
  return { status: 422, title: 'Unprocessable Entity', detail: 'Refused', errors }
}

// Each node a refusal is placed on, with the message it shows.
function placed(error: unknown) {
  const nodes = refusedNodes(error, SENT)
  return nodes && [...nodes].map(([node, { message }]) => [node, message])
}

test('a refusal of a Step lands on the Step at its location', () => {
  expect(placed(refusal({ 'steps.steps[1]': ['heading level 9 is not allowed'] }))).toEqual([
    [stepId(12), 'heading level 9 is not allowed'],
  ])
})

test("a refusal of the Trigger or of one of its fields lands on the Trigger's node", () => {
  expect(placed(refusal({ trigger: ['no Custom field "trial_ends_at"'] }))).toEqual([
    [TRIGGER_NODE_ID, 'no Custom field "trial_ends_at"'],
  ])
  expect(placed(refusal({ 'trigger.localTime': ['must match HH:MM'] }))).toEqual([
    [TRIGGER_NODE_ID, 'must match HH:MM'],
  ])
})

test('a refusal of a field inside a Step lands on that Step, and one inside a fork on the deepest Step', () => {
  expect(placed(refusal({ 'steps.steps[2].until.offsetDays': ['must be at most 365'] }))).toEqual([
    [stepId(22), 'must be at most 365'],
  ])
  expect(placed(refusal({ 'steps.steps[3].paths[0].steps[0].tag': ['too long'] }))).toEqual([
    [stepId(32), 'too long'],
  ])
})

test('a refusal of two nodes places each its own first message, in the order listed', () => {
  expect(
    placed(
      refusal({
        'trigger.localTime': ['must match HH:MM', 'a second message'],
        'steps.steps[2].until.offsetDays': ['must be at most 365'],
      }),
    ),
  ).toEqual([
    [TRIGGER_NODE_ID, 'must match HH:MM'],
    [stepId(22), 'must be at most 365'],
  ])
})

// The page then shows it as it shows any refusal.
test('a refusal that lists no field, or one no node holds, is placed on none', () => {
  expect(placed({ status: 422, detail: 'Refused' })).toBeNull()
  expect(placed(refusal({}))).toBeNull()
  expect(placed(refusal({ name: ['too long'] }))).toBeNull()
  expect(placed(refusal({ 'steps.steps[1]': ['refused'], name: ['too long'] }))).toBeNull()
})
