import { omit } from 'es-toolkit'
import { http } from 'msw'
import { expect, test } from 'vitest'

import type {
  AutomationStep,
  EmailStep,
  WaitForEventCondition,
  RevisionInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationsPublishUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import {
  draftAutomation,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { stepId, DEFAULT_STYLE } from '../../test/payloads.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'

// The canvas edits a Wait for event (ADR 0124): a fork with its `arrived` and `timedOut` paths, and
// its unknown path when it waits for an open or click of a message, whose panel holds its name (ADR
// 0136), timeout and what it awaits: Events (ADR 0180) with a Condition, or the message of a send
// Step before it.

const UUID = /^[\da-f]{8}-[\da-f]{4}-4[\da-f]{3}-[89ab][\da-f]{3}-[\da-f]{12}$/
const anyId = expect.stringMatching(UUID)

const TAG: AutomationStep = { id: stepId(12), type: 'apply_tag', tag: 'vip' }
const WAIT: AutomationStep = { id: stepId(13), type: 'wait', seconds: 60 }

// A property test of the Event the Enrollment began with, as the builder writes it.
const PRO: WaitForEventCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'property',
      of: { kind: 'trigger' },
      key: 'plan',
      test: { kind: 'text', operator: 'eq', value: 'pro' },
    },
  ],
}

// A stored Wait for event on order.created, a day long, its `arrived` path holding the Steps.
function purchase(arrived: AutomationStep[] = []): AutomationStep {
  return {
    id: stepId(20),
    type: 'wait_for_event',
    name: 'purchase',
    timeoutSeconds: 86_400,
    awaits: {
      kind: 'event',
      matchers: [{ selection: { kind: 'customer', action: 'order.created' } }],
    },
    arrived: { id: stepId(21), steps: arrived },
    timedOut: { id: stepId(22), steps: [] },
  }
}

// Renders the editor over the stored steps.
async function editing(steps: AutomationStep[]) {
  return renderEditor(draftAutomation(steps))
}

test('a Wait for event inserted on the canvas, its Event, timeout and Condition set, saves the Step', async () => {
  const { screen, saved } = await editing([TAG])

  await screen.getByRole('button', { name: 'Add a step before Apply tag' }).click()
  await screen.getByRole('menuitem', { name: 'Wait for event' }).click()
  const panel = panelOf(screen, 'Wait for event')
  await panel.getByRole('textbox', { name: 'Name' }).fill('opened')
  await panel.getByRole('textbox', { name: 'Timeout (seconds)' }).fill('259200')
  await panel.getByRole('combobox', { name: 'Event' }).fill('email.opened')
  await expect.element(panel.getByText(/clicks are a stronger signal/i)).toBeVisible()
  await expectAccessible()
  await panel
    .getByRole('group', { name: 'Condition' })
    .getByRole('button', { name: 'Add rule' })
    .click()
  await panel.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Event property' }).click()
  await panel.getByLabelText('Event property name').fill('plan')
  await panel.getByRole('textbox', { name: 'Value' }).fill('pro')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        id: anyId,
        type: 'wait_for_event',
        name: 'opened',
        timeoutSeconds: 259_200,
        awaits: {
          kind: 'event',
          matchers: [{ selection: { kind: 'system', action: 'email.opened' } }],
          condition: PRO,
        },
        arrived: { id: anyId, steps: [] },
        timedOut: { id: anyId, steps: [] },
      },
      TAG,
    ],
  ])
})

test('a blank key of the filter of an awaited Event is required at its input once a Save was tried', async () => {
  const { screen, saved } = await editing([TAG])
  await screen.getByRole('button', { name: 'Add a step before Apply tag' }).click()
  await screen.getByRole('menuitem', { name: 'Wait for event' }).click()
  const awaited = panelOf(screen, 'Wait for event').getByRole('group', { name: 'Event 1' })
  await awaited.getByRole('combobox', { name: 'Event', exact: true }).fill('order.created')
  await awaited.getByRole('button', { name: 'Add rule' }).click()
  const key = awaited.getByLabelText('Event property name')
  await expect.element(key).not.toHaveAccessibleDescription('This field is required')

  await save(screen)

  await expect.element(key).toHaveAccessibleDescription('This field is required')
  expect(saved()).toEqual([])
})

test('the name is locked once the Wait for event is first saved, with the reason', async () => {
  const { screen, saved } = await editing([])

  await screen.getByRole('button', { name: 'Add a step at the end' }).click()
  await screen.getByRole('menuitem', { name: 'Wait for event' }).click()
  const panel = panelOf(screen, 'Wait for event')
  await expect.element(panel.getByRole('textbox', { name: 'Name' })).toBeEnabled()
  await panel.getByRole('textbox', { name: 'Name' }).fill('purchase')
  await panel.getByRole('combobox', { name: 'Event' }).fill('order.created')
  await save(screen)
  await expect.poll(saved).toEqual([
    [
      expect.objectContaining({
        type: 'wait_for_event',
        name: 'purchase',
        awaits: {
          kind: 'event',
          matchers: [{ selection: { kind: 'customer', action: 'order.created' } }],
        },
      }),
    ],
  ])

  await expect.element(panel.getByRole('textbox', { name: 'Name' })).toBeDisabled()
  await expect
    .element(panel.getByText('The name is fixed once the step is saved', { exact: false }))
    .toBeVisible()
})

test('removing a Wait for event whose paths hold Steps asks first, naming how many go with it', async () => {
  const { screen, saved } = await editing([purchase([WAIT, { ...TAG, id: stepId(14) }]), TAG])

  await screen
    .getByRole('group', { name: 'Wait for event', exact: true })
    .getByRole('button', { name: 'Remove step' })
    .click()
  await expect
    .element(screen.getByText('Removing this Wait for event also removes the 2 steps it holds'))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Remove', exact: true }).click()
  await save(screen)

  await expect.poll(saved).toEqual([[TAG]])
})

const WELCOME: EmailStep = {
  id: stepId(30),
  type: 'email',
  subject: 'Welcome',
  previewText: '',
  style: DEFAULT_STYLE,
  body: '<p></p>',
  integrationId: null,
  doc: null,
}
const NUDGE: AutomationStep = {
  id: stepId(31),
  type: 'sms',
  text: 'Hi',
  linkTracking: false,
  integrationId: null,
}
const LATER: EmailStep = {
  id: stepId(32),
  type: 'email',
  subject: 'Later',
  previewText: '',
  style: DEFAULT_STYLE,
  body: '<p></p>',
  integrationId: null,
  doc: null,
}

// The email steps as a Save sends them: the document, never the body read beside it (ADR 0216).
const WELCOME_SENT = omit(WELCOME, ['body'])
const LATER_SENT = omit(LATER, ['body'])

// A stored Wait for event on an open of the welcome email, its unknown path holding the Steps.
function opened(unknown: AutomationStep[] | null = []): AutomationStep {
  return {
    id: stepId(20),
    type: 'wait_for_event',
    name: 'opened',
    timeoutSeconds: 86_400,
    awaits: { kind: 'message', step: WELCOME.id, engagement: 'opened' },
    arrived: { id: stepId(21), steps: [] },
    timedOut: { id: stepId(22), steps: [] },
    ...(unknown === null ? {} : { unknown: { id: stepId(23), steps: unknown } }),
  }
}

// The send Step picker offers the send Steps an Enrollment may have passed when it reaches the wait
// (ADR 0122): never one inside the wait's own paths or one after it.
test('switching to an open or click adds the unknown path and picks a send Step before the wait', async () => {
  const { screen, saved } = await editing([WELCOME, purchase([NUDGE]), LATER])

  await nodeButton(screen, 'Wait for event').click()
  const panel = panelOf(screen, 'Wait for event')
  await panel.getByText('An open or click').click()
  await expect.element(screen.getByRole('button', { name: /^Unknown/ })).toBeVisible()
  await panel.getByRole('combobox', { name: 'Message', exact: true }).click()
  await expect.element(screen.getByRole('option', { name: '1. Send email: Welcome' })).toBeVisible()
  await expect.element(screen.getByRole('option', { name: /SMS/ })).not.toBeInTheDocument()
  await expect.element(screen.getByRole('option', { name: /Later/ })).not.toBeInTheDocument()
  await screen.getByRole('option', { name: '1. Send email: Welcome' }).click()
  const warning = panel.getByText(/clicks are a stronger signal/i)
  await expect.element(warning).toBeVisible()
  await panel.getByText('Clicked').click()
  await expect.element(warning).not.toBeInTheDocument()
  await save(screen)

  const stored = purchase([NUDGE])
  await expect.poll(saved).toEqual([
    [
      WELCOME_SENT,
      {
        ...stored,
        awaits: { kind: 'message', step: WELCOME.id, engagement: 'clicked' },
        unknown: { id: anyId, steps: [] },
      },
      LATER_SENT,
    ],
  ])
})

test('switching back to an Event with Steps in the unknown path asks first, naming how many go', async () => {
  const { screen, saved } = await editing([WELCOME, opened([WAIT, TAG])])

  await nodeButton(screen, 'Wait for event').click()
  await panelOf(screen, 'Wait for event').getByText('An event', { exact: true }).click()
  await expect
    .element(
      screen.getByText(
        'An event is never unknown, so this wait needs no unknown path. Removing it also removes the 2 steps it holds.',
      ),
    )
    .toBeVisible()
  await screen.getByRole('button', { name: 'Remove', exact: true }).click()
  await panelOf(screen, 'Wait for event')
    .getByRole('combobox', { name: 'Event' })
    .fill('order.created')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      WELCOME_SENT,
      {
        id: stepId(20),
        type: 'wait_for_event',
        name: 'opened',
        timeoutSeconds: 86_400,
        awaits: {
          kind: 'event',
          matchers: [{ selection: { kind: 'customer', action: 'order.created' } }],
        },
        arrived: { id: stepId(21), steps: [] },
        timedOut: { id: stepId(22), steps: [] },
      },
    ],
  ])
})

// One stored without its unknown path switches to an Event as well: no path goes with it.
test('a wait for an open stored without its unknown path switches to an Event', async () => {
  const { screen, saved } = await editing([WELCOME, opened(null)])

  await nodeButton(screen, 'Wait for event').click()
  await panelOf(screen, 'Wait for event').getByText('An event', { exact: true }).click()
  await panelOf(screen, 'Wait for event')
    .getByRole('combobox', { name: 'Event' })
    .fill('order.created')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      WELCOME_SENT,
      {
        id: stepId(20),
        type: 'wait_for_event',
        name: 'opened',
        timeoutSeconds: 86_400,
        awaits: {
          kind: 'event',
          matchers: [{ selection: { kind: 'customer', action: 'order.created' } }],
        },
        arrived: { id: stepId(21), steps: [] },
        timedOut: { id: stepId(22), steps: [] },
      },
    ],
  ])
})

// A save keeps a wait for an open stored without its unknown path; Publish refuses it, and the
// editor shows the refusal.
test("Publish's refusal of a wait for an open without its unknown path shows in the editor", async () => {
  const refusal = `step ${stepId(20)} (wait_for_event): a wait for an open or a click needs an unknown path, taken when the app cannot know whether one happened`
  const { screen } = await editing([WELCOME, opened(null)])
  worker.use(
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      () => siteRefusal(400, { fields: {}, form: refusal }),
    ),
  )

  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, 'Publish this automation?')

  await expect.element(screen.getByText(refusal)).toBeVisible()
})
