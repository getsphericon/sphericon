import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  AutomationStep,
  BranchCondition,
  BranchUnknownPathInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationsCreateUnknownPathCheckUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteEventsActionsMockHandler } from '../../generated/site-orval/site-events/site-events.msw.ts'
import {
  addAtEnd,
  draftAutomation,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { eventActions, stepId, DEFAULT_STYLE, UUID, and, propertyIs } from '../../test/payloads.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'

// The canvas edits forks (ADR 0124): Branches and their paths, Splits and their weights, End.

const anyId = expect.stringMatching(UUID)

const TAG: AutomationStep = { id: stepId(12), type: 'apply_tag', tag: 'vip' }
const WAIT: AutomationStep = { id: stepId(13), type: 'wait', seconds: 60 }

const VIP: BranchCondition = and({ kind: 'tag', name: 'vip', operator: 'has' })
const OPENED: BranchCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [
    {
      kind: 'event',
      selection: { kind: 'system', action: 'email.opened', channels: ['email'] },
      operator: 'atLeast',
      times: 1,
    },
  ],
}

// A property test of the Event the Enrollment began with, as the builder writes it.
function planIs(value: string): BranchCondition {
  return and({ ...propertyIs('plan', value), of: { kind: 'trigger' as const } })
}

// Renders the editor over the stored steps, recording the body of every save. The server says a
// Branch needs an unknown path when one of its Conditions counts an open or tests the Enrollment's
// own message.
async function editing(steps: AutomationStep[]) {
  return renderEditor(
    draftAutomation(steps),
    http.post<{ workspaceId: string }, BranchUnknownPathInput>(
      getSiteAutomationsCreateUnknownPathCheckUrl(':workspaceId'),
      async ({ request }) => {
        const { conditions } = await request.json()
        return HttpResponse.json({
          needed: /email\.opened|stepMessage/.test(JSON.stringify(conditions)),
        })
      },
    ),
    getSiteEventsActionsMockHandler(eventActions(['email.opened'])),
  )
}

// Adds a rule to the panel's Condition, which holds one stored rule, and returns the added one.
async function addRule(panel: ReturnType<typeof panelOf>) {
  await panel.getByRole('button', { name: 'Add rule' }).click()
  return panel.getByRole('group', { name: 'Rule 2', exact: true })
}

// Gives the empty Condition of the path named (`Path 1`) the property test plan = value, in the
// builder.
async function setPlan(screen: Screen, name: string, value: string) {
  const path = panelOf(screen, 'Branch').getByRole('group', { name, exact: true })
  await path.getByRole('button', { name: 'Add rule' }).click()
  await path.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Event property' }).click()
  await path.getByLabelText('Event property name').fill('plan')
  await path.getByRole('textbox', { name: 'Value' }).fill(value)
}

test('a Branch added on the canvas, its paths added and reordered, saves the tree in that order', async () => {
  const { screen, saved } = await editing([TAG])

  await screen.getByRole('button', { name: 'Add a step before Apply tag' }).click()
  await screen.getByRole('menuitem', { name: 'Branch' }).click()
  await setPlan(screen, 'Path 1', 'pro')
  await panelOf(screen, 'Branch').getByRole('button', { name: 'Add path' }).click()
  await setPlan(screen, 'Path 2', 'free')
  await screen
    .getByRole('group', { name: 'Path 2', exact: true })
    .getByRole('button', { name: 'Move path up' })
    .click()
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        id: anyId,
        type: 'branch',
        paths: [
          { id: anyId, condition: planIs('free'), steps: [] },
          { id: anyId, condition: planIs('pro'), steps: [] },
        ],
        otherwise: { id: anyId, steps: [] },
      },
      TAG,
    ],
  ])
})

test('removing a Branch whose paths hold Steps asks first, naming how many go with it', async () => {
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [{ id: stepId(21), condition: VIP, steps: [WAIT, { ...TAG, id: stepId(14) }] }],
    otherwise: { id: stepId(22), steps: [] },
  }
  const { screen, saved } = await editing([branch, TAG])

  await screen
    .getByRole('group', { name: 'Branch', exact: true })
    .getByRole('button', { name: 'Remove step' })
    .click()
  await expect
    .element(screen.getByText('Removing this Branch also removes the 2 steps it holds'))
    .toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Remove', exact: true }).click()
  await save(screen)

  await expect.poll(saved).toEqual([[TAG]])
})

test('a Split whose weights do not sum to 100 shows the sum, on its node too, and is not saved', async () => {
  const split: AutomationStep = {
    id: stepId(20),
    type: 'split',
    conversionWindowDays: 7,
    paths: [
      { id: stepId(21), weight: 50, steps: [WAIT] },
      { id: stepId(22), weight: 50, steps: [] },
    ],
  }
  const { screen, saved } = await editing([split])

  await nodeButton(screen, 'Split').click()
  await expect
    .element(nodeButton(screen, 'Split').getByText(/The weights sum to/))
    .not.toBeInTheDocument()
  await screen.getByRole('textbox', { name: 'Path 1 weight' }).fill('30')
  await expect.element(screen.getByText('Total: 80%')).toBeVisible()
  // The node shows the error as it is edited, before any Save (ADR 0205).
  await expect
    .element(nodeButton(screen, 'Split').getByText('The weights sum to 80%, not 100%'))
    .toBeVisible()
  await save(screen)

  // On the Split's node, and in its panel.
  await expect
    .element(nodeButton(screen, 'Split').getByText('The weights sum to 80%, not 100%'))
    .toBeVisible()
  await expect
    .element(panelOf(screen, 'Split').getByText('The weights sum to 80%, not 100%'))
    .toBeVisible()
  await screen.getByRole('textbox', { name: 'Path 2 weight' }).fill('70')
  await save(screen)
  await expect.poll(saved).toEqual([
    [
      {
        ...split,
        paths: [
          { ...split.paths[0], weight: 30 },
          { ...split.paths[1], weight: 70 },
        ],
      },
    ],
  ])
})

test('a Save stopped on a fork whose panel is closed opens it, showing the error', async () => {
  const { screen, saved } = await editing([])

  await addAtEnd(screen, 'Branch')
  await screen.getByRole('button', { name: 'Close panel' }).click()
  await save(screen)

  await expect.element(screen.getByText('Path 1 needs a condition')).toBeVisible()
  await expect.element(panelOf(screen, 'Branch').getByText('This field is required')).toBeVisible()
  expect(saved()).toEqual([])
})

// A Branch path's Condition offers the message of each send Step an Enrollment may have passed when
// it reaches the Branch (ADR 0122), never one after it; testing it adds the unknown path.
test("a Branch path's Condition tests whether the message of a send Step before it was opened", async () => {
  const email: AutomationStep = {
    id: stepId(10),
    type: 'email',
    subject: 'Welcome',
    previewText: '',
    style: DEFAULT_STYLE,
    body: '<p></p>',
    integrationId: null,
    doc: null,
  }
  const sms: AutomationStep = {
    id: stepId(30),
    type: 'sms',
    text: 'Hi',
    linkTracking: true,
    integrationId: null,
  }
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [{ id: stepId(21), condition: VIP, steps: [] }],
    otherwise: { id: stepId(22), steps: [] },
  }
  const { screen, saved } = await editing([email, branch, sms])

  await nodeButton(screen, 'Branch').click()
  const panel = panelOf(screen, 'Branch')
  const added = await addRule(panel)
  await added.getByRole('combobox', { name: 'Field' }).click()
  await expect
    .element(screen.getByRole('option', { name: /^Message of .*SMS/ }))
    .not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'Message of 1. Send email: Welcome' }).click()
  await expect.element(panel.getByText(/clicks are a stronger signal/i)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: /^Unknown/ })).toBeVisible()
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      expect.objectContaining({ id: stepId(10), type: 'email', integrationId: null, doc: null }),
      {
        ...branch,
        paths: [
          {
            id: stepId(21),
            condition: {
              ...VIP,
              entries: [
                ...VIP.entries,
                { kind: 'stepMessage', step: stepId(10), engagement: 'opened' },
              ],
            },
            steps: [],
          },
        ],
        unknown: { id: anyId, steps: [] },
      },
      expect.objectContaining({ id: stepId(30), type: 'sms', integrationId: null }),
    ],
  ])
})

test('removing the last open test removes the unknown path, asking first while it holds Steps', async () => {
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [
      {
        id: stepId(21),
        condition: { ...VIP, entries: [...VIP.entries, ...OPENED.entries] },
        steps: [],
      },
    ],
    otherwise: { id: stepId(22), steps: [] },
    unknown: { id: stepId(23), steps: [WAIT] },
  }
  const { screen, saved } = await editing([branch])

  await nodeButton(screen, 'Branch').click()
  const panel = panelOf(screen, 'Branch')
  // The open test is the second rule, after the Tag's.
  await panel.getByRole('group', { name: 'Rule 2', exact: true }).getByTitle('Remove rule').click()
  await expect
    .element(screen.getByText('Removing it also removes the step it holds.', { exact: false }))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Remove', exact: true }).click()
  await expect.element(screen.getByRole('button', { name: /^Unknown/ })).not.toBeInTheDocument()
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        id: stepId(20),
        type: 'branch',
        paths: [{ id: stepId(21), condition: VIP, steps: [] }],
        otherwise: branch.otherwise,
      },
    ],
  ])
})

// A count cleared to be typed again leaves the Condition incomplete for a moment: the unknown path
// stays as it is meanwhile, its Steps and id with it, and nothing is asked.
test('retyping the count of an open test keeps the unknown path as it is', async () => {
  const openedTwice: BranchCondition = {
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'event',
        selection: { kind: 'system', action: 'email.opened', channels: ['email'] },
        operator: 'atLeast',
        times: 2,
      },
    ],
  }
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [{ id: stepId(21), condition: openedTwice, steps: [] }],
    otherwise: { id: stepId(22), steps: [] },
    unknown: { id: stepId(23), steps: [WAIT] },
  }
  const { screen, saved } = await editing([branch])

  await nodeButton(screen, 'Branch').click()
  const times = panelOf(screen, 'Branch').getByLabelText('Times')
  await times.fill('')
  await expect.element(screen.getByRole('button', { name: /^Unknown/ })).toBeVisible()
  await times.fill('3')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        ...branch,
        paths: [
          {
            id: stepId(21),
            condition: { ...openedTwice, entries: [{ ...openedTwice.entries[0], times: 3 }] },
            steps: [],
          },
        ],
      },
    ],
  ])
  expect(screen.getByText('needs no unknown path', { exact: false }).elements()).toEqual([])
})
