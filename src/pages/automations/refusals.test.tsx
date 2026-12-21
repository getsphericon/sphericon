import { http } from 'msw'
import { expect, test } from 'vitest'

import type {
  AutomationStep,
  AutomationVersion,
  SiteAutomationResource,
  SiteUpdateAutomationInput,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationsUpdateUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import {
  draftAutomation,
  eventTrigger,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { DEFAULT_STYLE, paragraphBlocks, stepId } from '../../test/payloads.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { siteFields, siteRefusal } from '../../test/siteRefusal.ts'

// A refused Save's messages placed on the nodes' panels (ADR 0203): which of them an edit makes
// stale, and what a control with no field of its own shows.

// A Save the server refuses at the fields named, by their location in the body.
function refusing(errors: Record<string, string[]>) {
  return http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
    getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
    () => siteRefusal(400, { fields: siteFields(errors), form: 'The request is not valid.' }),
  )
}

// The Automation with the exit and goal events of its draft given.
function withEnds(
  automation: SiteAutomationResource,
  ends: Pick<AutomationVersion, 'exitEvents' | 'goalEvent'>,
): SiteAutomationResource {
  return { ...automation, draft: automation.draft && { ...automation.draft, ...ends } }
}

// A Wait for event on the actions.
function awaiting(...actions: string[]): AutomationStep {
  return {
    id: stepId(40),
    type: 'wait_for_event',
    name: 'purchase',
    timeoutSeconds: 86_400,
    awaits: {
      kind: 'event',
      matchers: actions.map((action) => ({ selection: { kind: 'customer', action } })),
    },
    arrived: { id: stepId(41), steps: [] },
    timedOut: { id: stepId(42), steps: [] },
  }
}

async function closePanel(screen: Screen) {
  await screen.getByRole('button', { name: 'Close panel' }).click()
}

const EMAIL: AutomationStep = {
  id: stepId(11),
  type: 'email',
  subject: 'Hi',
  previewText: '',
  style: DEFAULT_STYLE,
  body: '<p>Hello</p>',
  doc: paragraphBlocks('Hello'),
  integrationId: null,
}

// The dialog of the message is closed, so no field of the form shows what is wrong inside it: the
// node says it, in its panel, each time the panel opens.
test.each([
  [
    'a block of the document',
    'steps.steps[0].doc[0].props.level',
    'heading level 9 is not allowed',
  ],
  ['the style', 'steps.steps[0].style.accentColor', 'accent color is not a color'],
])(
  "a refusal of an email's message in %s is the node's alert in its panel",
  async (_, at, refusal) => {
    const { screen } = await renderEditor(
      draftAutomation([EMAIL], { trigger: eventTrigger('message.clicked') }),
      refusing({ [at]: [refusal] }),
    )

    await save(screen)

    await expect.element(panelOf(screen, 'Send email').getByText(refusal)).toBeVisible()
    await expect.element(nodeButton(screen, 'Send email', refusal)).toBeVisible()
    await expectAccessible()
    await closePanel(screen)
    await nodeButton(screen, 'Send email').click()
    await expect.element(panelOf(screen, 'Send email').getByText(refusal)).toBeVisible()
  },
)

const HOOK: AutomationStep = {
  id: stepId(11),
  type: 'http',
  name: 'hook',
  body: '{}',
  url: '',
  headers: [],
  secret: '',
  hasSecret: false,
}

// Fixing one of two refused fields drops its message alone: the other is still there when the panel
// opens again.
test("an edit of one refused field leaves the node's other refusals", async () => {
  const nameRefusal = 'the name "hook" is step 2\'s'
  const urlRefusal = 'http step url must be an http(s) url'
  const { screen } = await renderEditor(
    draftAutomation([HOOK], { trigger: eventTrigger('message.clicked') }),
    refusing({ 'steps.steps[0].name': [nameRefusal], 'steps.steps[0].url': [urlRefusal] }),
  )

  await save(screen)
  const panel = panelOf(screen, 'Call a URL')
  await expect
    .element(panel.getByRole('textbox', { name: 'URL' }))
    .toHaveAccessibleDescription(urlRefusal)
  await expectAccessible()
  await panel.getByRole('textbox', { name: 'URL' }).fill('https://hooks.example.com/x')
  await closePanel(screen)
  await nodeButton(screen, 'Call a URL').click()

  await expect
    .element(panelOf(screen, 'Call a URL').getByRole('textbox', { name: 'Name' }))
    .toHaveAccessibleDescription(/is step 2's/)
  await expect
    .element(panelOf(screen, 'Call a URL').getByRole('textbox', { name: 'URL' }))
    .not.toHaveAccessibleDescription(urlRefusal)
})

const SPLIT: AutomationStep = {
  id: stepId(20),
  type: 'split',
  conversionWindowDays: 7,
  paths: [
    { id: stepId(21), weight: 50, steps: [] },
    { id: stepId(22), weight: 50, steps: [] },
  ],
}

// A fork's weight corrected after its refusal drops the refusal: the node loses its badge and the
// panel opens clean.
test("a Split's weight edited after its refusal drops it from the node and from the panel", async () => {
  const refusal = 'path 2: a weight is at least 1, this one is 0'
  const { screen } = await renderEditor(
    draftAutomation([SPLIT], { trigger: eventTrigger('message.clicked') }),
    refusing({ 'steps.steps[0].paths[1].weight': [refusal] }),
  )

  await save(screen)
  await expect.element(nodeButton(screen, 'Split', refusal)).toBeVisible()
  await expect
    .element(panelOf(screen, 'Split').getByRole('textbox', { name: 'Path 2 weight' }))
    .toHaveAccessibleDescription(refusal)
  await expectAccessible()
  await panelOf(screen, 'Split').getByRole('textbox', { name: 'Path 2 weight' }).fill('60')

  await expect.element(nodeButton(screen, 'Split').getByText(refusal)).not.toBeInTheDocument()
  await closePanel(screen)
  await nodeButton(screen, 'Split').click()
  await expect
    .element(panelOf(screen, 'Split').getByRole('textbox', { name: 'Path 2 weight' }))
    .not.toHaveAccessibleDescription(refusal)
})

const THREE_PATHS: AutomationStep = {
  ...SPLIT,
  paths: [
    { id: stepId(21), weight: 40, steps: [] },
    { id: stepId(22), weight: 30, steps: [] },
    { id: stepId(23), weight: 30, steps: [] },
  ],
}

// Which path a message is about is its place in the list: a path removed leaves it about another
// path, so the node's refusal goes.
test("a Split's path removed after a refusal leaves no refusal on another path", async () => {
  const refusal = 'path 1: a weight is at least 1, this one is 0'
  const { screen } = await renderEditor(
    draftAutomation([THREE_PATHS], { trigger: eventTrigger('message.clicked') }),
    refusing({ 'steps.steps[0].paths[0].weight': [refusal] }),
  )

  await save(screen)
  await expect.element(nodeButton(screen, 'Split', refusal)).toBeVisible()
  await expectAccessible()
  await panelOf(screen, 'Split')
    .getByRole('group', { name: 'Path 1' })
    .getByRole('button', { name: 'Remove path' })
    .click()

  await expect.element(nodeButton(screen, 'Split').getByText(refusal)).not.toBeInTheDocument()
  await expect
    .element(panelOf(screen, 'Split').getByRole('textbox', { name: 'Path 1 weight' }))
    .not.toHaveAccessibleDescription(refusal)
})

// The Trigger's controls take the messages of their own: they are no form's fields.
test('a refusal of the Trigger event, an exit and the goal shows at their controls', async () => {
  const { screen } = await renderEditor(
    withEnds(draftAutomation([], { trigger: eventTrigger('') }), {
      exitEvents: [
        { selection: { kind: 'customer', action: 'unsubscribed' } },
        { selection: { kind: 'customer', action: 'paid' } },
      ],
      goalEvent: { selection: { kind: 'customer', action: 'purchase' } },
    }),
    refusing({
      'trigger.selection.action': ['the event is empty'],
      'exitEvents[1].selection.action': ['"paid" is recorded in the Contact\'s history'],
      'goalEvent.filter': ['the filter: a property test needs a key'],
    }),
  )

  await save(screen)

  const panel = panelOf(screen, 'Trigger')
  await expect.element(panel.getByText('the event is empty')).toBeVisible()
  await expect
    .element(panel.getByRole('group', { name: 'Exit event 2' }).getByText(/is recorded in the/))
    .toBeVisible()
  await expect.element(panel.getByText('the filter: a property test needs a key')).toBeVisible()
  await expect
    .element(panel.getByRole('group', { name: 'Exit event 1' }).getByText(/is recorded in the/))
    .not.toBeInTheDocument()
  await expectAccessible()
})

// An exit of a date Trigger is no part of the date's form, so its refusal is not the form's to
// place or to say elsewhere.
test("a refusal of a date Trigger's exit shows at the exit", async () => {
  const { screen } = await renderEditor(
    withEnds(
      draftAutomation([], {
        trigger: {
          kind: 'date',
          field: { kind: 'birthday' },
          recurrence: 'yearly',
          offsetDays: 0,
          localTime: '10:00',
        },
      }),
      { exitEvents: [{ selection: { kind: 'customer', action: 'paid' } }], goalEvent: null },
    ),
    refusing({ 'exitEvents[0].selection.action': ['the event is recorded in the history'] }),
  )

  await save(screen)

  await expect
    .element(
      panelOf(screen, 'Trigger')
        .getByRole('group', { name: 'Exit event 1' })
        .getByText('the event is recorded in the history'),
    )
    .toBeVisible()
  await expectAccessible()
})

// An awaited Event's refusal is the row's, said once: not under the list too.
test('a refusal of an awaited Event and of the Condition shows at their controls', async () => {
  const refusal = 'an awaited event: "message.sent" is not a customer action'
  const { screen } = await renderEditor(
    draftAutomation([awaiting('paid', 'message.sent')], {
      trigger: eventTrigger('message.clicked'),
    }),
    refusing({
      'steps.steps[0].awaits.matchers[1].selection.action': [refusal],
      'steps.steps[0].awaits.condition': ['the condition: it tests nothing'],
    }),
  )

  await save(screen)

  const panel = panelOf(screen, 'Wait for event')
  await expect
    .element(panel.getByRole('group', { name: 'Event 2' }).getByText(refusal))
    .toBeVisible()
  await expect.element(panel.getByText(refusal)).toBeVisible()
  await expect
    .element(
      panel
        .getByRole('group', { name: 'Condition' })
        .getByText('the condition: it tests nothing')
        .first(),
    )
    .toBeVisible()
  await expectAccessible()
})

// A blank row is never sent, so the server counts the rows without it.
test('a refusal of an awaited Event below a blank row shows at the row it is about', async () => {
  const refusal = 'an awaited event: "message.sent" is not a customer action'
  const { screen } = await renderEditor(
    draftAutomation([awaiting('paid', 'message.sent')], {
      trigger: eventTrigger('message.clicked'),
    }),
    refusing({ 'steps.steps[0].awaits.matchers[0].selection.action': [refusal] }),
  )
  await nodeButton(screen, 'Wait for event').click()
  const panel = panelOf(screen, 'Wait for event')
  await panel
    .getByRole('group', { name: 'Event 1' })
    .getByRole('combobox', { name: 'Event', exact: true })
    .fill('')

  await save(screen)

  await expect
    .element(panel.getByRole('group', { name: 'Event 2' }).getByText(refusal))
    .toBeVisible()
  await expectAccessible()
})

test('a refusal of an exit event below a blank row shows at the row it is about', async () => {
  const refusal = 'the event is recorded in the history'
  const { screen } = await renderEditor(
    withEnds(draftAutomation([], { trigger: eventTrigger('message.clicked') }), {
      exitEvents: [
        { selection: { kind: 'customer', action: 'unsubscribed' } },
        { selection: { kind: 'customer', action: 'paid' } },
      ],
      goalEvent: null,
    }),
    refusing({ 'exitEvents[0].selection.action': [refusal] }),
  )
  await nodeButton(screen, 'Trigger').click()
  const panel = panelOf(screen, 'Trigger')
  await panel
    .getByRole('group', { name: 'Exit event 1' })
    .getByRole('combobox', { name: 'Event', exact: true })
    .fill('')

  await save(screen)

  await expect
    .element(panel.getByRole('group', { name: 'Exit event 2' }).getByText(refusal))
    .toBeVisible()
  await expectAccessible()
})
