import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAutomationReportsGet,
  handleSiteAutomationsPublish,
  handleSiteAutomationsUnknownPath,
  handleSiteAutomationsUpdate,
  handleSiteEventsActions,
} from '../../generated/site/msw.gen.ts'
import type {
  AutomationReport,
  AutomationStep,
  BranchCondition,
  SiteUpdateAutomationInput,
} from '../../generated/site/types.gen.ts'
import { draftAutomation, nodeButton, renderEditor, save } from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { eventActions, NO_AUTOMATION_REPORT, stepId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { confirmPublish } from '../../test/publishConfirmation.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { worker } from '../../test/worker.ts'

// The canvas edits forks (ADR 0124): Branches and their paths, Splits and their weights, End.

const UUID = /^[\da-f]{8}-[\da-f]{4}-4[\da-f]{3}-[89ab][\da-f]{3}-[\da-f]{12}$/
const anyId = expect.stringMatching(UUID)

const TAG: AutomationStep = { id: stepId(12), type: 'apply_tag', tag: 'vip' }
const WAIT: AutomationStep = { id: stepId(13), type: 'wait', seconds: 60 }

const VIP: BranchCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'tag', name: 'vip', operator: 'has' }],
}
const OPENED: BranchCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'event', action: 'email.opened', operator: 'atLeast', times: 1 }],
}

// A property test of the Event the Enrollment began with, as the builder writes it.
function planIs(value: string): BranchCondition {
  return {
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'property',
        of: { kind: 'trigger' },
        key: 'plan',
        test: { kind: 'text', operator: 'eq', value },
      },
    ],
  }
}

// Renders the editor over the stored steps and the Automation's report, recording the body of
// every save. The server says a Branch needs an unknown path when one of its Conditions counts an
// open or tests the Enrollment's own message.
async function editing(steps: AutomationStep[], report: AutomationReport = NO_AUTOMATION_REPORT) {
  return renderEditor(
    draftAutomation(steps),
    handleSiteAutomationReportsGet({ body: report }),
    handleSiteAutomationsUnknownPath(async ({ request }) => {
      const { conditions } = await request.json()
      return HttpResponse.json({
        needed: /email\.opened|stepMessage/.test(JSON.stringify(conditions)),
      })
    }),
    handleSiteEventsActions({ body: eventActions(['email.opened']) }),
  )
}

// Gives the nth path's Condition (0 first) the property test plan = value, in the builder.
async function setPlan(screen: Screen, nth: number, value: string) {
  const panel = screen.getByRole('region', { name: 'Branch' })
  // A path of the Branch has no name of its own: its builder's controls are picked by its place.
  await panel.getByRole('button', { name: /Rule/ }).nth(nth).click()
  await panel.getByRole('combobox', { name: 'Field' }).nth(nth).click()
  await screen.getByRole('option', { name: 'Event property' }).click()
  await panel.getByLabelText('Event property name').nth(nth).fill('plan')
  await panel.getByRole('textbox', { name: 'Value' }).nth(nth).fill(value)
}

test('a Branch added on the canvas, its paths added and reordered, saves the tree in that order', async () => {
  const { screen, saved } = await editing([TAG])

  // The insertion points have no name of their own: the first is before the Step.
  await screen.getByRole('button', { name: 'Add a step here' }).first().click()
  await screen.getByRole('menuitem', { name: 'Branch' }).click()
  await setPlan(screen, 0, 'pro')
  await screen
    .getByRole('region', { name: 'Branch' })
    .getByRole('button', { name: 'Add path' })
    .click()
  await setPlan(screen, 1, 'free')
  // A path has no name of its own: this moves the second path up.
  await screen.getByRole('button', { name: 'Move path up' }).nth(1).click()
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

test("a Step inserted into a fork's empty path goes there", async () => {
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [{ id: stepId(21), condition: VIP, steps: [WAIT] }],
    otherwise: { id: stepId(22), steps: [] },
  }
  const { screen, saved } = await editing([branch, TAG])
  await expect.element(screen.getByRole('button', { name: /^Otherwise/ })).toBeVisible()

  // An insertion point has no name of its own, so it is picked in the canvas's order: the root's
  // first, path 1's two, then `otherwise`'s one.
  await screen.getByRole('button', { name: 'Add a step here' }).nth(3).click()
  await screen.getByRole('menuitem', { name: 'End' }).click()
  await save(screen)

  await expect
    .poll(saved)
    .toEqual([
      [{ ...branch, otherwise: { id: stepId(22), steps: [{ id: anyId, type: 'end' }] } }, TAG],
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

  // A node's buttons sit in no named container: the first Remove step is the Branch's.
  await screen.getByRole('button', { name: 'Remove step' }).first().click()
  await expect
    .element(screen.getByText('Removing this Branch also removes the 2 steps it holds'))
    .toBeVisible()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Remove', exact: true }).click()
  await save(screen)

  await expect.poll(saved).toEqual([[TAG]])
})

test('removing an empty path asks nothing', async () => {
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [
      { id: stepId(21), condition: VIP, steps: [WAIT] },
      { id: stepId(23), condition: VIP, steps: [] },
    ],
    otherwise: { id: stepId(22), steps: [] },
  }
  const { screen, saved } = await editing([branch])

  await nodeButton(screen, 'Branch').click()
  // A path has no name of its own: this removes the second, the empty one.
  await screen.getByRole('button', { name: 'Remove path' }).nth(1).click()
  await save(screen)

  await expect.poll(saved).toEqual([[{ ...branch, paths: [branch.paths[0]] }]])
  await expect.element(screen.getByRole('dialog', { name: 'Remove path' })).not.toBeInTheDocument()
})

test('a Split whose weights do not sum to 100 shows the sum, on its node too, and is not saved', async () => {
  const split: AutomationStep = {
    id: stepId(20),
    type: 'split',
    paths: [
      { id: stepId(21), weight: 50, steps: [WAIT] },
      { id: stepId(22), weight: 50, steps: [] },
    ],
  }
  const { screen, saved } = await editing([split])

  await nodeButton(screen, 'Split').click()
  await screen.getByRole('textbox', { name: 'Path 1 weight' }).fill('30')
  await expect.element(screen.getByText('Total: 80%')).toBeVisible()
  await save(screen)

  // On the Split's node, and in its panel.
  await expect
    .element(nodeButton(screen, 'Split').getByText('The weights sum to 80%, not 100%'))
    .toBeVisible()
  await expect
    .element(
      screen.getByRole('region', { name: 'Split' }).getByText('The weights sum to 80%, not 100%'),
    )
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

test("a Branch path's Condition tests a property of the Event the Enrollment began with", async () => {
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [{ id: stepId(21), condition: VIP, steps: [] }],
    otherwise: { id: stepId(22), steps: [] },
  }
  const { screen, saved } = await editing([branch])

  await nodeButton(screen, 'Branch').click()
  const panel = screen.getByRole('region', { name: 'Branch' })
  await panel.getByRole('button', { name: /Rule/ }).click()
  // A rule of the builder has no name of its own: the one just added is the last.
  await panel.getByRole('combobox', { name: 'Field' }).last().click()
  await screen.getByRole('option', { name: 'Event property' }).click()
  await panel.getByLabelText('Event property name').fill('plan')
  // A rule of the builder has no name of its own: the one just added is the last.
  await panel.getByRole('textbox', { name: 'Value' }).last().fill('pro')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        ...branch,
        paths: [
          {
            id: stepId(21),
            condition: { ...VIP, entries: [...VIP.entries, ...planIs('pro').entries] },
            steps: [],
          },
        ],
      },
    ],
  ])
})

test('a Save stopped on a fork whose panel is closed opens it, showing the error', async () => {
  const { screen, saved } = await editing([])

  await screen.getByRole('button', { name: 'Add a step here' }).click()
  await screen.getByRole('menuitem', { name: 'Branch' }).click()
  await screen.getByRole('button', { name: 'Close panel' }).click()
  await save(screen)

  await expect.element(screen.getByText('Path 1 needs a condition')).toBeVisible()
  await expect
    .element(screen.getByRole('region', { name: 'Branch' }).getByText('This field is required'))
    .toBeVisible()
  expect(saved()).toEqual([])
})

// The next Save is answered as a write over a change the editor had not seen, so the page offers to
// save over it; returns the bodies that Save and any later one sent.
function conflictOnNextSave() {
  const bodies: SiteUpdateAutomationInput[] = []
  worker.use(
    handleSiteAutomationsUpdate(async ({ request }) => {
      bodies.push(await request.json())
      return problem(409, { title: 'Changed', code: 'revision_changed' })
    }),
  )
  return () => bodies.map((body) => body.steps?.steps)
}

test('"Save mine over it" does not send a Split whose weights miss 100, opening it', async () => {
  const split: AutomationStep = {
    id: stepId(20),
    type: 'split',
    paths: [
      { id: stepId(21), weight: 50, steps: [] },
      { id: stepId(22), weight: 50, steps: [] },
    ],
  }
  const { screen } = await editing([split])
  const sent = conflictOnNextSave()
  await nodeButton(screen, 'Split').click()
  await screen.getByRole('textbox', { name: 'Path 1 weight' }).fill('40')
  await screen.getByRole('textbox', { name: 'Path 2 weight' }).fill('60')
  await save(screen)
  await expect.element(screen.getByRole('button', { name: 'Save mine over it' })).toBeVisible()

  await screen.getByRole('textbox', { name: 'Path 2 weight' }).fill('50')
  await screen.getByRole('button', { name: 'Close panel' }).click()

  await screen.getByRole('button', { name: 'Save mine over it' }).click()

  await expect.element(screen.getByRole('region', { name: 'Split' })).toBeVisible()
  await expect
    .element(nodeButton(screen, 'Split').getByText('The weights sum to 90%, not 100%'))
    .toBeVisible()
  await expect
    .element(
      screen.getByRole('region', { name: 'Split' }).getByText('The weights sum to 90%, not 100%'),
    )
    .toBeVisible()
  const requests = sent()
  expect(requests).toEqual([
    [
      {
        ...split,
        paths: [
          { id: stepId(21), weight: 40, steps: [] },
          { id: stepId(22), weight: 60, steps: [] },
        ],
      },
    ],
  ])
})

test('an open test added to a Condition adds the unknown path', async () => {
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [{ id: stepId(21), condition: VIP, steps: [] }],
    otherwise: { id: stepId(22), steps: [] },
  }
  const { screen, saved } = await editing([branch])

  await nodeButton(screen, 'Branch').click()
  const panel = screen.getByRole('region', { name: 'Branch' })
  await panel.getByRole('button', { name: /Rule/ }).click()
  // A rule of the builder has no name of its own: the one just added is the last.
  await panel.getByRole('combobox', { name: 'Field' }).last().click()
  await screen.getByRole('option', { name: 'Opened an email' }).click()
  await expect.element(screen.getByRole('button', { name: /^Unknown/ })).toBeVisible()
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        ...branch,
        paths: [
          {
            id: stepId(21),
            condition: { ...VIP, entries: [...VIP.entries, ...OPENED.entries] },
            steps: [],
          },
        ],
        unknown: { id: anyId, steps: [] },
      },
    ],
  ])
})

// A Branch path's Condition offers the message of each send Step an Enrollment may have passed when
// it reaches the Branch (ADR 0122), never one after it; testing it adds the unknown path.
test("a Branch path's Condition tests whether the message of a send Step before it was opened", async () => {
  const email: AutomationStep = {
    id: stepId(10),
    type: 'email',
    subject: 'Welcome',
    body: '<p></p>',
  }
  const sms: AutomationStep = { id: stepId(30), type: 'sms', text: 'Hi', linkTracking: true }
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [{ id: stepId(21), condition: VIP, steps: [] }],
    otherwise: { id: stepId(22), steps: [] },
  }
  const { screen, saved } = await editing([email, branch, sms])

  await nodeButton(screen, 'Branch').click()
  const panel = screen.getByRole('region', { name: 'Branch' })
  await panel.getByRole('button', { name: /Rule/ }).click()
  // A rule of the builder has no name of its own: the one just added is the last.
  await panel.getByRole('combobox', { name: 'Field' }).last().click()
  await expect
    .element(screen.getByRole('option', { name: /^Message of .*SMS/ }))
    .not.toBeInTheDocument()
  await screen.getByRole('option', { name: 'Message of 1. Send email: Welcome' }).click()
  await expect.element(panel.getByText(/clicks are a stronger signal/i)).toBeVisible()
  await expect.element(screen.getByRole('button', { name: /^Unknown/ })).toBeVisible()
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      expect.objectContaining({ id: stepId(10), type: 'email' }),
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
      expect.objectContaining({ id: stepId(30), type: 'sms' }),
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
  const panel = screen.getByRole('region', { name: 'Branch' })
  // A rule of the builder has no name of its own: the open test is the last.
  await panel.getByTitle('Remove rule').last().click()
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

// Publish arms a Branch by the same rule the editor follows; when it refuses one (an unknown path
// missing or not needed), the editor shows the refusal, which names the Step.
test("Publish's refusal of a Branch's unknown path shows in the editor", async () => {
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [{ id: stepId(21), condition: VIP, steps: [] }],
    otherwise: { id: stepId(22), steps: [] },
  }
  const refusal = `step ${stepId(20)} (branch): a branch whose conditions count an open or a click, or test a message of the enrollment, needs an unknown path`
  const { screen } = await editing([branch])
  worker.use(handleSiteAutomationsPublish(() => problem(422, { detail: refusal })))

  await screen.getByRole('button', { name: 'Publish' }).click()
  await confirmPublish(screen, 'Publish this automation?')

  await expect.element(screen.getByText(refusal)).toBeVisible()
})

// A count cleared to be typed again leaves the Condition incomplete for a moment: the unknown path
// stays as it is meanwhile, its Steps and id with it, and nothing is asked.
test('retyping the count of an open test keeps the unknown path as it is', async () => {
  const openedTwice: BranchCondition = {
    kind: 'group',
    combinator: 'and',
    entries: [{ kind: 'event', action: 'email.opened', operator: 'atLeast', times: 2 }],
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
  const times = screen.getByRole('region', { name: 'Branch' }).getByLabelText('Times')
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

test('each path of a fork shows the Enrollments that took it and those that reached the goal', async () => {
  const branch: AutomationStep = {
    id: stepId(20),
    type: 'branch',
    paths: [{ id: stepId(21), condition: OPENED, steps: [] }],
    otherwise: { id: stepId(22), steps: [] },
    unknown: { id: stepId(23), steps: [] },
  }
  const split: AutomationStep = {
    id: stepId(30),
    type: 'split',
    paths: [
      { id: stepId(31), weight: 50, steps: [] },
      { id: stepId(32), weight: 50, steps: [] },
    ],
  }
  // The report orders its paths by the versions that had them, never as the canvas draws them; it
  // leaves out a path no Enrollment took (otherwise here) and keeps one since removed.
  const { screen } = await editing([branch, split], {
    ...NO_AUTOMATION_REPORT,
    paths: [
      { stepId: split.id, pathId: stepId(32), enrollments: 40, goalReached: 4 },
      { stepId: branch.id, pathId: stepId(23), enrollments: 3, goalReached: 0 },
      { stepId: branch.id, pathId: stepId(29), enrollments: 9, goalReached: 9 },
      { stepId: branch.id, pathId: stepId(21), enrollments: 120, goalReached: 30 },
      { stepId: split.id, pathId: stepId(31), enrollments: 1500, goalReached: 210 },
    ],
  })

  const head = (name: RegExp) => screen.getByRole('button', { name })
  await expect.element(head(/^Path 1(?! ·)/)).toMatchTextContent('120 took it · 30 reached goal')
  await expect.element(head(/^Otherwise/)).toMatchTextContent('0 took it · 0 reached goal')
  await expect.element(head(/^Unknown/)).toMatchTextContent('3 took it · 0 reached goal')
  await expect.element(head(/^Path 1 · 50%/)).toMatchTextContent('1,500 took it · 210 reached goal')
  await expect.element(head(/^Path 2 · 50%/)).toMatchTextContent('40 took it · 4 reached goal')
})
