import { expect, test } from 'vitest'

import type { SiteUpdateAutomationInput } from '../../generated/site-orval/models.ts'
import { automationVersion, stepId } from '../../test/payloads.ts'
import { siteFields } from '../../test/siteRefusal.ts'
import { flowOf } from './definition.ts'
import { TRIGGER_NODE_ID } from './flowLayout.ts'
import { atDraftRows, refusedNodes, withoutRefusedField } from './refusedNodes.ts'
import type { NodeRefusal } from './refusedNodes.ts'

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
        doc: [{ id: 'block-1', type: 'heading', props: { level: 9 }, content: [] }],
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
    status: 400,
    fields: siteFields(errors),
  }
}

// Each node a refusal is placed on, with the message it shows of the node and under its fields.
function placed(error: unknown, sent: unknown = SENT) {
  const nodes = refusedNodes(error, sent)
  return nodes && [...nodes].map(([node, { message, fields }]) => [node, message, fields])
}

test('a refusal of a Step as a whole lands on the Step at its location', () => {
  const nodes = placed(refusal({ 'steps.steps[1]': ['heading level 9 is not allowed'] }))

  expect(nodes).toEqual([[stepId(12), 'heading level 9 is not allowed', {}]])
})

// An Email block has an id and a type of its own, and is no node of the canvas: only a Step is.
test("a refusal inside an email's document lands on the email Step, not on a block of it", () => {
  const nodes = placed(refusal({ 'steps.steps[1].doc[0].props.level': ['not allowed'] }))

  expect(nodes).toEqual([[stepId(12), null, { 'doc[0].props.level': ['not allowed'] }]])
})

test("a refusal of the Trigger as a whole lands on the Trigger's node, and one of its date's fields under that field", () => {
  const whole = placed(refusal({ trigger: ['no Custom field "trial_ends_at"'] }))
  const fields = placed(
    refusal({ 'trigger.localTime': ['must match HH:MM'], 'trigger.offsetDays': ['too far'] }),
  )

  expect(whole).toEqual([[TRIGGER_NODE_ID, 'no Custom field "trial_ends_at"', {}]])
  expect(fields).toEqual([
    [TRIGGER_NODE_ID, null, { localTime: ['must match HH:MM'], days: ['too far'] }],
  ])
})

// An Event Trigger's controls are no form's fields, but they take a message by the name of their
// part of the body, as do its exit events and its goal, which the body holds beside the Trigger.
test("a refusal of an Event Trigger's part, an exit or the goal lands under the control of that part", () => {
  const sent = {
    ...SENT,
    trigger: { kind: 'event', selection: { kind: 'customer', action: 'paid' } },
  }
  const nodes = placed(
    refusal({
      'trigger.cooldownHours': ['too long'],
      'trigger.selection.action': ['the event is empty'],
      'exitEvents[1].selection.action': ['infrastructure'],
      'goalEvent.filter': ['the filter: no key'],
    }),
    sent,
  )

  expect(nodes).toEqual([
    [
      TRIGGER_NODE_ID,
      null,
      {
        cooldownHours: ['too long'],
        'selection.action': ['the event is empty'],
        'exitEvents[1].selection.action': ['infrastructure'],
        'goalEvent.filter': ['the filter: no key'],
      },
    ],
  ])
})

test("a refusal of a field inside a Step lands under that field of the Step's form, and one inside a fork on the deepest Step", () => {
  const inWait = placed(refusal({ 'steps.steps[2].until.offsetDays': ['must be at most 365'] }))
  const inFork = placed(refusal({ 'steps.steps[3].paths[0].steps[0].tag': ['too long'] }))
  const ofPath = placed(refusal({ 'steps.steps[3].paths[0].condition': ['tests nothing'] }))

  expect(inWait).toEqual([[stepId(22), null, { days: ['must be at most 365'] }]])
  expect(inFork).toEqual([[stepId(32), null, { tag: ['too long'] }]])
  expect(ofPath).toEqual([[stepId(30), null, { 'paths[0].condition': ['tests nothing'] }]])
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
  const nodes = placed(
    refusal({
      'steps.steps[0].value.key': ['blank'],
      'steps.steps[0].field': ['unknown'],
      'steps.steps[1].awaits.matchers[0].selection.action': ['blank'],
      'steps.steps[1].timeoutSeconds': ['too short'],
    }),
    sent,
  )

  expect(nodes).toEqual([
    [stepId(2), null, { key: ['blank'], field: ['unknown'] }],
    [stepId(3), null, { 'matchers[0].selection.action': ['blank'], timeoutSeconds: ['too short'] }],
  ])
})

test('a refusal of two nodes places each its own messages, in the order listed', () => {
  const nodes = placed(
    refusal({
      'trigger.localTime': ['must match HH:MM', 'a second message'],
      'steps.steps[2].until.offsetDays': ['must be at most 365'],
    }),
  )

  expect(nodes).toEqual([
    [TRIGGER_NODE_ID, null, { localTime: ['must match HH:MM\na second message'] }],
    [stepId(22), null, { days: ['must be at most 365'] }],
  ])
})

// The page then shows it as it shows any refusal.
test('a refusal that lists no field, or one no node holds, is placed on none', () => {
  const unlisted = placed({ status: 400, fields: {}, form: 'Refused' })
  const empty = placed(refusal({}))
  const name = placed(refusal({ name: ['too long'] }))
  const mixed = placed(refusal({ 'steps.steps[1]': ['refused'], name: ['too long'] }))

  expect(unlisted).toBeNull()
  expect(empty).toBeNull()
  expect(name).toBeNull()
  expect(mixed).toBeNull()
})

// An edit drops the messages it makes stale: the field's own, those about parts of it or the part
// it belongs to, and the node's; the messages about other fields stay.
const REFUSED: NodeRefusal = {
  error: new Error('refused'),
  message: 'about the node',
  fields: { name: ['taken'], url: ['not a url'], 'headers[0].value': ['blank'] },
}

test("an edit of a field drops that field's refusal and the node's, and leaves the other fields'", () => {
  const left = withoutRefusedField(REFUSED, 'url')

  expect(left?.message).toBeNull()
  expect(left?.fields).toEqual({ name: ['taken'], 'headers[0].value': ['blank'] })
})

test('an edit of a part drops the refusals of the field it is of, and of the parts of the field', () => {
  const ofList = withoutRefusedField(REFUSED, 'headers')
  const ofPart = withoutRefusedField(
    { ...REFUSED, fields: { headers: ['bad'] } },
    'headers[0].value',
  )

  expect(ofList?.fields).toEqual({ name: ['taken'], url: ['not a url'] })
  expect(ofPart).toBeNull()
})

test('an edit of the node as a whole, or of its last refused field, leaves no refusal', () => {
  const whole = withoutRefusedField(REFUSED, null)
  const last = withoutRefusedField({ ...REFUSED, message: null, fields: { url: ['no'] } }, 'url')

  expect(whole).toBeNull()
  expect(last).toBeNull()
})

function refusedAt(name: string): NodeRefusal {
  return {
    error: new Error('refused'),
    message: null,
    fields: { [name]: ['recorded in the history'] },
  }
}

// A blank row is never sent, so the server counts the rows without it.
test('a refusal of an exit or an awaited Event below a blank row lands at the row it is about', () => {
  const matchers = ['', 'paid'].map((action) => ({
    selection: { kind: 'customer' as const, action },
  }))
  const flow = flowOf({
    ...automationVersion([
      {
        id: stepId(40),
        type: 'wait_for_event',
        name: 'purchase',
        timeoutSeconds: 86_400,
        awaits: { kind: 'event', matchers },
        arrived: { id: stepId(41), steps: [] },
        timedOut: { id: stepId(42), steps: [] },
      },
    ]),
    exitEvents: matchers,
  })
  const nodes = atDraftRows(
    new Map([
      [TRIGGER_NODE_ID, refusedAt('exitEvents[0].selection.action')],
      [stepId(40), refusedAt('matchers[0].selection.action')],
    ]),
    flow,
  )

  expect([...nodes].map(([node, { fields }]) => [node, fields])).toEqual([
    [TRIGGER_NODE_ID, { 'exitEvents[1].selection.action': ['recorded in the history'] }],
    [stepId(40), { 'matchers[1].selection.action': ['recorded in the history'] }],
  ])
})
