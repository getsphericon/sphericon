import { expect, test } from 'vitest'

import { emptyGroup } from '../../components/conditions/condition.ts'
import type {
  AutomationStep,
  AutomationVersion,
  BranchCondition,
  EventFilterInput,
} from '../../generated/site-orval/models.ts'
import { DEFAULT_STYLE, paragraphBlocks, stepId, testId } from '../../test/payloads.ts'
import { definitionOf, flowOf, holdsKept, pathInputOf, stepsBefore } from './definition.ts'
import type { EventFilterDraft, Flow, FlowStep, TriggerDraft } from './definition.ts'
import { flowSnapshot, sameName } from './submission.ts'

const ROOT = stepId(1)

// The draft a step opens with, or null for a step that has none.
const draftOf = (step: FlowStep) => ('draft' in step ? step.draft : null)

const STEPS: AutomationStep[] = [
  {
    id: stepId(11),
    type: 'email',
    subject: 'Hello',
    previewText: '',
    style: DEFAULT_STYLE,
    body: '<p></p>',
    integrationId: null,
    doc: null,
  },
  { id: stepId(12), type: 'wait', seconds: 3600 },
  { id: stepId(13), type: 'apply_tag', tag: 'vip' },
  { id: stepId(14), type: 'remove_tag', tag: 'lead' },
]

// STEPS as a Save sends them: an email step sends its content, never the body the server rendered
// from it (ADR 0218).
const STEP_INPUTS = [
  {
    id: stepId(11),
    type: 'email',
    subject: 'Hello',
    previewText: '',
    style: DEFAULT_STYLE,
    integrationId: null,
    doc: null,
  },
  ...STEPS.slice(1),
]

// A version on the event, with no exit and no goal event, holding the steps.
function version(steps: AutomationStep[], action = 'email.opened'): AutomationVersion {
  return {
    number: 1,
    trigger: {
      kind: 'event',
      selection: { kind: 'customer', action },
      entryPolicy: 'once',
      cooldownHours: 1,
      enrollmentKey: '',
    },
    exitEvents: [],
    goalEvent: null,
    steps: { id: ROOT, steps },
  }
}

// A flow whose Trigger is the draft given, over no steps.
function triggered(trigger: Partial<TriggerDraft>): Flow {
  const flow = flowOf(version([], 'paid'))
  return { ...flow, trigger: { ...flow.trigger, ...trigger } }
}

test('a stored version round-trips through the flow, each Step and the path keeping its id', () => {
  expect(definitionOf(flowOf(version(STEPS, 'message.clicked')))).toEqual({
    trigger: {
      sends: {
        kind: 'event',
        selection: { kind: 'system', action: 'message.clicked' },
        entryPolicy: 'once',
        cooldownHours: 1,
        enrollmentKey: '',
      },
    },
    filterIncomplete: false,
    exitEvents: [],
    goalEvent: null,
    steps: { sends: { id: ROOT, steps: STEP_INPUTS } },
  })
  expect(pathInputOf(flowOf(version(STEPS)))).toEqual({ id: ROOT, steps: STEP_INPUTS })
})

test('a send step opens as it is read and saves as its form holds it', () => {
  const steps: AutomationStep[] = [
    {
      id: stepId(11),
      type: 'telegram',
      text: 'Hi',
      buttons: [],
      linkPreview: false,
      integrationId: null,
      unsubscribeButton: '',
      imageUrl: '',
    },
    { id: stepId(12), type: 'sms', text: 'Hi', linkTracking: true, integrationId: testId(21) },
  ]
  const flow = flowOf(version(steps))

  expect(flow.path.steps.map(draftOf)).toEqual([
    {
      integrationId: null,
      text: 'Hi',
      unsubscribeButton: '',
      imageUrl: '',
      buttons: [],
      linkPreview: false,
    },
    { integrationId: testId(21), text: 'Hi', linkTracking: true },
  ])
  expect(pathInputOf(flow)?.steps).toEqual(steps)
})

const VIP: BranchCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'tag', name: 'vip', operator: 'has' }],
}

// A tree of every fork kind and an End (ADR 0124): a Branch with an unknown path, a Split nested in
// one of its paths, an End finishing another.
const TREE: AutomationStep[] = [
  {
    id: stepId(20),
    type: 'branch',
    paths: [
      {
        id: stepId(21),
        condition: VIP,
        steps: [
          {
            id: stepId(22),
            type: 'split',
            conversionWindowDays: 7,
            paths: [
              {
                id: stepId(23),
                weight: 30,
                steps: [{ id: stepId(24), type: 'wait', seconds: 60 }],
              },
              { id: stepId(25), weight: 70, steps: [] },
            ],
          },
        ],
      },
    ],
    otherwise: { id: stepId(26), steps: [{ id: stepId(27), type: 'end' }] },
    unknown: { id: stepId(28), steps: [] },
  },
  { id: stepId(29), type: 'apply_tag', tag: 'done' },
]

test('a version holding forks and an End round-trips, every Step and path keeping its id', () => {
  const flow = flowOf(version(TREE))

  expect(holdsKept(flow)).toBe(false)
  expect(pathInputOf(flow)).toEqual({ id: ROOT, steps: TREE })
  expect(definitionOf(flow).steps).toEqual({ sends: { id: ROOT, steps: TREE } })
})

// A stored Condition is saved back as read, whatever its leaves: the read shape of each leaf is
// the shape a request writes.
test("a Branch path's stored Condition of every leaf kind is saved back as read", () => {
  const condition: BranchCondition = {
    kind: 'group',
    combinator: 'or',
    not: true,
    entries: [
      {
        kind: 'event',
        selection: { kind: 'system', action: 'email.opened', channels: ['email'] },
        operator: 'atMost',
        times: 2,
        withinDays: 7,
      },
      { kind: 'birthday', test: { kind: 'withinLast', days: 3 } },
      {
        kind: 'customField',
        key: 'renews_at',
        test: { kind: 'moment', operator: 'before', day: '2026-01-01' },
      },
      {
        kind: 'attribute',
        attribute: 'email',
        test: { kind: 'text', operator: 'contains', value: '@x' },
      },
      {
        kind: 'engagementTracking',
        channel: 'email',
        test: { kind: 'text', operator: 'eq', value: 'granted' },
      },
      { kind: 'channelState', channel: 'telegram', operator: 'isNot', states: ['none'] },
      {
        kind: 'group',
        combinator: 'and',
        entries: [
          {
            kind: 'property',
            of: { kind: 'trigger' },
            key: 'total',
            test: { kind: 'number', operator: 'gt', value: 100 },
          },
        ],
      },
    ],
  }
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [{ id: stepId(21), condition, steps: [] }],
    otherwise: { id: stepId(22), steps: [] },
  }

  expect(pathInputOf(flowOf(version([branch])))).toEqual({ id: ROOT, steps: [branch] })
})

// A kind newer than the editor is kept as stored, at any depth: the version is shown, never saved,
// so nothing can drop it.
test('a Step of a kind the editor does not know, inside a fork path, keeps the version unsaved', () => {
  // A kind the contract may gain, read as the server would send it.
  const newer: AutomationStep = JSON.parse(
    JSON.stringify({ id: stepId(30), type: 'wait_for_reply' }),
  )
  const split: AutomationStep = {
    id: stepId(15),
    type: 'split',
    conversionWindowDays: 7,
    paths: [
      { id: stepId(16), weight: 30, steps: [newer] },
      { id: stepId(18), weight: 70, steps: [] },
    ],
  }

  const flow = flowOf(version([...STEPS, split]))

  expect(holdsKept(flow)).toBe(true)
  expect(pathInputOf(flow)).toBeNull()
})

// A Wait for event on an Event (ADR 0124, ADR 0180) round-trips: its name, timeout, matchers with
// their filters, Condition and both paths, each with its id.
test('a Wait for event round-trips with its matchers, Condition and paths', () => {
  const wait: AutomationStep = {
    id: stepId(40),
    type: 'wait_for_event',
    name: 'purchase',
    timeoutSeconds: 259_200,
    awaits: {
      kind: 'event',
      matchers: [
        {
          selection: { kind: 'customer', action: 'order.created' },
          filter: {
            kind: 'group',
            combinator: 'and',
            entries: [
              {
                kind: 'property',
                key: 'total',
                test: { kind: 'number', operator: 'gt', value: 100 },
              },
            ],
          },
        },
        { selection: { kind: 'customer', action: 'call.booked' } },
      ],
      condition: {
        kind: 'group',
        combinator: 'and',
        entries: [{ kind: 'tag', name: 'vip', operator: 'has' }],
      },
    },
    arrived: { id: stepId(41), steps: [{ id: stepId(43), type: 'apply_tag', tag: 'buyer' }] },
    timedOut: { id: stepId(42), steps: [] },
  }
  const plain: AutomationStep = {
    ...wait,
    id: stepId(44),
    name: 'reply',
    awaits: {
      kind: 'event',
      matchers: [{ selection: { kind: 'customer', action: 'call.booked' } }],
    },
    arrived: { id: stepId(45), steps: [] },
    timedOut: { id: stepId(46), steps: [] },
  }

  const flow = flowOf(version([wait, plain]))

  expect(holdsKept(flow)).toBe(false)
  expect(pathInputOf(flow)).toEqual({ id: ROOT, steps: [wait, plain] })
})

// A Wait for event on an open or click of a message (ADR 0124) round-trips with its send Step, its
// engagement and its unknown path, and so does one stored without the unknown path: a save keeps
// it, and Publish refuses it.
test('a Wait for event on an open or click round-trips, with its unknown path or without it', () => {
  const onOpen: AutomationStep = {
    id: stepId(44),
    type: 'wait_for_event',
    name: 'opened',
    timeoutSeconds: 3600,
    awaits: { kind: 'message', step: stepId(11), engagement: 'opened' },
    arrived: { id: stepId(45), steps: [] },
    timedOut: { id: stepId(46), steps: [] },
    unknown: { id: stepId(47), steps: [{ id: stepId(48), type: 'apply_tag', tag: 'untracked' }] },
  }
  const onClick: AutomationStep = {
    id: stepId(50),
    type: 'wait_for_event',
    name: 'clicked',
    timeoutSeconds: 7200,
    awaits: { kind: 'message', step: stepId(11), engagement: 'clicked' },
    arrived: { id: stepId(51), steps: [] },
    timedOut: { id: stepId(52), steps: [] },
  }

  const flow = flowOf(version([...STEPS, onOpen, onClick]))

  expect(holdsKept(flow)).toBe(false)
  expect(pathInputOf(flow)).toEqual({ id: ROOT, steps: [...STEP_INPUTS, onOpen, onClick] })
})

// A Wait until (ADR 0126) round-trips in each of its forms, every Step keeping its id.
test('a Wait until on a time of day or on a date round-trips', () => {
  const waits: AutomationStep[] = [
    {
      id: stepId(31),
      type: 'wait_until',
      until: { form: 'time_of_day', localTime: '09:00', weekdays: ['monday', 'friday'] },
    },
    {
      id: stepId(32),
      type: 'wait_until',
      until: {
        form: 'date',
        field: { kind: 'customField', key: 'trial_ends_at' },
        recurrence: 'once',
        offsetDays: -3,
        localTime: '10:00',
      },
    },
    {
      id: stepId(33),
      type: 'wait_until',
      until: {
        form: 'date',
        field: { kind: 'birthday' },
        recurrence: 'yearly',
        offsetDays: 0,
        localTime: '08:30',
      },
    },
  ]

  const flow = flowOf(version(waits))

  expect(holdsKept(flow)).toBe(false)
  expect(pathInputOf(flow)).toEqual({ id: ROOT, steps: waits })
})

// A Wait until whose moment is not set yet (no local time, no date) is never saved.
test('a Wait until without its local time or its date keeps the version unsaved', () => {
  const flow = flowOf(version([]))
  const pending: Flow = {
    ...flow,
    path: {
      ...flow.path,
      steps: [
        {
          id: stepId(31),
          kind: 'wait_until',
          draft: {
            form: 'time_of_day',
            timeOfDay: { localTime: '', weekdays: [] },
            date: { field: null, recurrence: 'yearly', days: 0, sign: 1, localTime: '' },
          },
        },
      ],
    },
  }

  expect(pathInputOf(pending)).toBeNull()
})

// A date Trigger (ADR 0126) round-trips, its offset read as days before or after the date.
test('a date Trigger round-trips, its offset as days before or after', () => {
  const stored: AutomationVersion = {
    ...version([]),
    trigger: {
      kind: 'date',
      field: { kind: 'customField', key: 'trial_ends_at' },
      recurrence: 'once',
      offsetDays: -3,
      localTime: '10:00',
    },
  }

  expect(flowOf(stored).trigger).toMatchObject({
    kind: 'date',
    date: {
      field: { kind: 'customField', key: 'trial_ends_at' },
      recurrence: 'once',
      days: 3,
      sign: -1,
      localTime: '10:00',
    },
  })
  expect(definitionOf(flowOf(stored))).toMatchObject({
    trigger: { sends: stored.trigger },
    filterIncomplete: false,
  })
})

// The server renders an email step's body from its content (ADR 0218): a Save sends the document,
// the style and the preview text as they were read, and never the body read beside them.
test('an email step saves its content, not the body it was read with', () => {
  const doc = paragraphBlocks('Hello')
  const stored: AutomationStep = {
    id: stepId(11),
    type: 'email',
    subject: 'Hi',
    previewText: 'A gift inside',
    style: DEFAULT_STYLE,
    body: '<p>built by the server</p>',
    doc,
    integrationId: null,
  }

  expect(pathInputOf(flowOf(version([stored])))?.steps).toEqual([
    {
      id: stepId(11),
      type: 'email',
      subject: 'Hi',
      previewText: 'A gift inside',
      style: DEFAULT_STYLE,
      doc,
      integrationId: null,
    },
  ])
})

test('a wait whose seconds are blank or fractional saves whole seconds', () => {
  const flow = flowOf(version([{ id: stepId(11), type: 'wait', seconds: 60 }]))
  const blank: Flow = {
    ...flow,
    path: { ...flow.path, steps: [{ id: stepId(11), kind: 'wait', draft: { seconds: null } }] },
  }
  const fractional: Flow = {
    ...flow,
    path: { ...flow.path, steps: [{ id: stepId(11), kind: 'wait', draft: { seconds: 90.7 } }] },
  }

  expect(pathInputOf(blank)?.steps).toEqual([{ id: stepId(11), type: 'wait', seconds: 0 }])
  expect(pathInputOf(fractional)?.steps).toEqual([{ id: stepId(11), type: 'wait', seconds: 90 }])
})

test('an HTTP step reads its secrets blank and resends them blank, which keeps them', () => {
  const stored: AutomationStep = {
    id: stepId(11),
    type: 'http',
    name: 'notify',
    body: '{"a":1}',
    url: '',
    headers: [
      { name: 'Authorization', value: '' },
      { name: 'X-Key', value: '' },
    ],
    secret: '',
    hasSecret: true,
  }
  const flow = flowOf(version([stored]))

  expect(flow.path.steps).toEqual([
    {
      id: stepId(11),
      kind: 'http',
      draft: {
        stored: true,
        name: 'notify',
        url: '',
        headers: stored.headers,
        body: '{"a":1}',
        secret: '',
      },
    },
  ])
  // The server keeps a URL, header value or secret resent blank, matched by the Step's id.
  expect(pathInputOf(flow)?.steps).toEqual([
    {
      id: stepId(11),
      type: 'http',
      name: 'notify',
      body: '{"a":1}',
      url: '',
      headers: stored.headers,
      secret: '',
    },
  ])
})

test('an HTTP step with a new URL, header values and secret sends them as typed', () => {
  const flow = flowOf(version([]))
  const draft = {
    stored: false,
    name: 'notify',
    url: ' https://hooks.example.com/x ',
    headers: [
      { name: 'Authorization', value: 'Bearer a:b' },
      { name: 'X-Kept', value: '' },
    ],
    body: '{}',
    secret: 'whsec_x',
  }
  const edited: Flow = {
    ...flow,
    path: { ...flow.path, steps: [{ id: stepId(11), kind: 'http', draft }] },
  }

  expect(pathInputOf(edited)?.steps).toEqual([
    {
      id: stepId(11),
      type: 'http',
      name: 'notify',
      body: '{}',
      url: ' https://hooks.example.com/x ',
      headers: draft.headers,
      secret: 'whsec_x',
    },
  ])
})

test('each email step keeps the Integration it names, and one that names none sends through the default', () => {
  const steps: AutomationStep[] = [
    {
      id: stepId(11),
      type: 'email',
      integrationId: testId(21),
      subject: 'A',
      previewText: '',
      style: DEFAULT_STYLE,
      body: '<p>1</p>',
      doc: null,
    },
    {
      id: stepId(12),
      type: 'email',
      subject: 'B',
      previewText: '',
      style: DEFAULT_STYLE,
      body: '<p>2</p>',
      integrationId: null,
      doc: null,
    },
  ]

  expect(pathInputOf(flowOf(version(steps)))).toEqual({
    id: ROOT,
    steps: [
      {
        id: stepId(11),
        type: 'email',
        integrationId: testId(21),
        subject: 'A',
        previewText: '',
        style: DEFAULT_STYLE,
        doc: null,
      },
      {
        id: stepId(12),
        type: 'email',
        subject: 'B',
        previewText: '',
        style: DEFAULT_STYLE,
        integrationId: null,
        doc: null,
      },
    ],
  })
})

test("the saved snapshot changes with the trigger, the steps or a step's Integration", () => {
  const saved = flowSnapshot(flowOf(version(STEPS, 'contact.created')))
  const throughRelay: AutomationStep[] = [
    {
      id: stepId(11),
      type: 'email',
      subject: 'Hello',
      previewText: '',
      style: DEFAULT_STYLE,
      body: '<p></p>',
      integrationId: testId(21),
      doc: null,
    },
    ...STEPS.slice(1),
  ]

  const retriggered = flowSnapshot(flowOf(version(STEPS, 'email.opened')))
  const shorter = flowSnapshot(flowOf(version(STEPS.slice(1), 'contact.created')))
  const relayed = flowSnapshot(flowOf(version(throughRelay, 'contact.created')))

  expect([retriggered, shorter, relayed].filter((other) => other === saved)).toEqual([])
})

test('a name typed is the stored one when only spaces around it differ', () => {
  expect(sameName('  Welcome ', 'Welcome')).toBe(true)
  expect(sameName('Welcome 2', 'Welcome')).toBe(false)
})

const PAID: EventFilterInput = {
  kind: 'group',
  combinator: 'and',
  entries: [
    { kind: 'property', key: 'status', test: { kind: 'text', operator: 'eq', value: 'paid' } },
  ],
}
const CANCELLED: EventFilterInput = {
  ...PAID,
  entries: [
    { kind: 'property', key: 'status', test: { kind: 'text', operator: 'eq', value: 'cancelled' } },
  ],
}
// A filter still being typed: its property test has no key yet.
const BLANK_KEY: EventFilterDraft = {
  ...PAID,
  entries: [{ kind: 'property', test: { kind: 'text', operator: 'eq', value: 'paid' } }],
}

test("the Trigger's filter, Entry policy, cooldown and Enrollment key round-trip", () => {
  const stored: AutomationVersion = {
    ...version([], 'order.completed'),
    trigger: {
      kind: 'event',
      selection: { kind: 'customer', action: 'order.completed' },
      filter: PAID,
      entryPolicy: 'again',
      cooldownHours: 2,
      enrollmentKey: 'order_id',
    },
  }

  expect(flowOf(stored).trigger).toMatchObject({
    filter: PAID,
    entryPolicy: 'again',
    cooldownHours: 2,
    enrollmentKey: 'order_id',
  })
  expect(definitionOf(flowOf(stored))).toMatchObject({
    trigger: { sends: stored.trigger },
    filterIncomplete: false,
  })
})

test('a Trigger with no filter or a blank cooldown leaves them to the server', () => {
  const { trigger } = definitionOf(
    triggered({ filter: emptyGroup, cooldownHours: null, enrollmentKey: '  ' }),
  )

  expect(trigger).toEqual({
    sends: {
      kind: 'event',
      selection: { kind: 'customer', action: 'paid' },
      entryPolicy: 'once',
      enrollmentKey: '  ',
    },
  })
})

test('a filter still being typed is flagged and left out of the saved Trigger', () => {
  const saved = definitionOf(triggered({ filter: BLANK_KEY }))

  expect(saved.filterIncomplete).toBe(true)
  expect(saved.trigger).toEqual({
    sends: {
      kind: 'event',
      selection: { kind: 'customer', action: 'paid' },
      entryPolicy: 'once',
      cooldownHours: 1,
      enrollmentKey: '',
    },
  })
})

test('the exit and goal events round-trip as matchers', () => {
  const stored: AutomationVersion = {
    ...version(STEPS, 'order.placed'),
    exitEvents: [
      { selection: { kind: 'customer', action: 'account_closed' } },
      { selection: { kind: 'customer', action: 'order.closed' }, filter: CANCELLED },
    ],
    goalEvent: { selection: { kind: 'customer', action: 'order.closed' }, filter: PAID },
  }

  expect(flowOf(stored).trigger).toMatchObject({
    exits: [
      { action: 'account_closed', filter: emptyGroup },
      { action: 'order.closed', filter: CANCELLED },
    ],
    goal: { action: 'order.closed', filter: PAID },
  })
  expect(definitionOf(flowOf(stored))).toMatchObject({
    exitEvents: stored.exitEvents,
    goalEvent: stored.goalEvent,
  })
})

test('an exit with a blank action is dropped, and a goal with one is none', () => {
  const flow = triggered({
    exits: [
      { action: ' refunded ', filter: emptyGroup },
      { action: '  ', filter: emptyGroup },
    ],
    goal: { action: ' ', filter: emptyGroup },
  })

  expect(definitionOf(flow)).toMatchObject({
    exitEvents: [{ selection: { kind: 'customer', action: ' refunded ' } }],
    goalEvent: null,
  })
})

test("an exit's or the goal's filter still being typed is flagged and left out of what is saved", () => {
  const exitTyping = triggered({ exits: [{ action: 'order.closed', filter: BLANK_KEY }] })
  const goalTyping = triggered({ goal: { action: 'order.closed', filter: BLANK_KEY } })

  expect(definitionOf(exitTyping)).toMatchObject({
    filterIncomplete: true,
    exitEvents: [{ selection: { kind: 'customer', action: 'order.closed' } }],
  })
  expect(definitionOf(goalTyping)).toMatchObject({
    filterIncomplete: true,
    goalEvent: { selection: { kind: 'customer', action: 'order.closed' } },
  })
})

// A Trigger switched to a date saves the date alone: the Event's action, its filter (complete or
// half-typed), its Entry policy, cooldown and Enrollment key stay in the draft, unsent.
test('a Trigger switched to a date saves no Event matcher or entry settings', () => {
  const saved = definitionOf(
    triggered({
      kind: 'date',
      filter: BLANK_KEY,
      entryPolicy: 'again',
      cooldownHours: 2,
      enrollmentKey: 'order_id',
      date: {
        field: { kind: 'birthday' },
        recurrence: 'yearly',
        days: 0,
        sign: -1,
        localTime: '10:00',
      },
    }),
  )

  expect(saved.filterIncomplete).toBe(false)
  expect(saved.trigger).toEqual({
    sends: {
      kind: 'date',
      field: { kind: 'birthday' },
      recurrence: 'yearly',
      offsetDays: 0,
      localTime: '10:00',
    },
  })
})

// A tag step of the id, and a Branch of the id with one listed path and otherwise.
function tagOf(id: number): AutomationStep {
  return { id: stepId(id), type: 'apply_tag', tag: 'x' }
}
function forkOf(id: number, listed: AutomationStep[], otherwise: AutomationStep[]): AutomationStep {
  return {
    id: stepId(id),
    type: 'branch',
    paths: [{ id: stepId(id + 100), condition: VIP, steps: listed }],
    otherwise: { id: stepId(id + 200), steps: otherwise },
  }
}

// The Steps a Branch may test the message of are those an Enrollment may have passed on its way
// there (ADR 0122): before the Branch in its path and in every path around it, the Steps of a fork it
// passed included; never its own paths', one after it, or one of another path of a fork it stands in.
test('the Steps before a Step are those an Enrollment may have passed when it reaches it', () => {
  const flow = flowOf(
    version([
      tagOf(40),
      forkOf(41, [tagOf(42)], [tagOf(43)]),
      forkOf(44, [tagOf(45)], [tagOf(46), forkOf(47, [tagOf(48)], [])]),
      tagOf(49),
    ]),
  )
  const ids = (target: number) => stepsBefore(flow.path, stepId(target)).map((step) => step.id)

  expect(ids(47)).toEqual([40, 41, 42, 43, 44, 46].map((id) => stepId(id)))
  expect(ids(48)).toEqual([40, 41, 42, 43, 44, 46, 47].map((id) => stepId(id)))
  expect(ids(49)).toEqual([40, 41, 42, 43, 44, 45, 46, 47, 48].map((id) => stepId(id)))
  expect(ids(40)).toEqual([])
  expect(stepsBefore(flow.path, stepId(99))).toEqual([])
})

// A Set field, an Enroll and a Notify (ADR 0125) are edited steps: they open as drafts, hold no kept
// Step, and save as they were stored, whatever the kind of write a Set field holds.
test('a Set field, an Enroll and a Notify round-trip, each kind of write as stored', () => {
  const steps: AutomationStep[] = [
    { id: stepId(21), type: 'set_field', field: 'plan', value: { kind: 'literal', value: 'pro' } },
    { id: stepId(22), type: 'set_field', field: 'plan', value: { kind: 'clear' } },
    {
      id: stepId(23),
      type: 'set_field',
      field: 'plan',
      value: { kind: 'property', subject: { kind: 'trigger' }, key: 'tier' },
    },
    { id: stepId(24), type: 'enroll', automationId: testId(7) },
    { id: stepId(25), type: 'notify', membershipIds: [testId(3)], text: 'Hi {{ first_name }}' },
  ]

  const flow = flowOf(version(steps))

  expect(holdsKept(flow)).toBe(false)
  expect(pathInputOf(flow)).toEqual({ id: ROOT, steps })
})
