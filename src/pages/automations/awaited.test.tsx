import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  AutomationStep,
  BranchCondition,
  WaitForEventStep,
} from '../../generated/site-orval/models.ts'
import {
  draftAutomation,
  eventTrigger,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { stepId } from '../../test/payloads.ts'

// The editor helps an author use the Event a Wait for event arrived on (ADR 0136): the merge tag
// picker and the Branch's Condition builder offer `awaited.<name>` for the Wait for events that can
// come before the Step, and a Step reading a name not every path before it passes is warned of.

// A stored Wait for event on order.created, its `arrived` path holding the Steps.
function purchase(arrived: AutomationStep[] = []): WaitForEventStep {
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

// An SMS as stored, which a save sends as it was read.
function sms(id: number, text: string): AutomationStep {
  return { id: stepId(id), type: 'sms', text, linkTracking: true, integrationId: null }
}

const VIP: BranchCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'tag', name: 'vip', operator: 'has' }],
}

// A Branch on the Contact's Tag, its listed path holding the Steps given.
function branch(listed: AutomationStep[] = []): AutomationStep {
  return {
    id: stepId(40),
    type: 'branch',
    paths: [{ id: stepId(41), condition: VIP, steps: listed }],
    otherwise: { id: stepId(42), steps: [] },
  }
}

// Renders the editor over the stored steps, recording the body of every save.
async function editing(steps: AutomationStep[]) {
  return renderEditor(draftAutomation(steps, { trigger: eventTrigger('signed_up') }))
}

test('the merge tag picker offers awaited.purchase after the Wait for event purchase, and not before it', async () => {
  const { screen } = await editing([sms(10, 'Hi'), purchase([sms(30, 'Thanks')])])

  await nodeButton(screen, 'Send SMS', 'Hi').click()
  await panelOf(screen, 'Send SMS').getByText('Insert a merge tag').click()
  await expect.element(screen.getByRole('menuitem', { name: 'event.action' })).toBeVisible()
  await expectAccessible()
  await expect
    .element(screen.getByRole('menuitem', { name: 'awaited.purchase.action' }))
    .not.toBeInTheDocument()
  await userEvent.keyboard('{Escape}')

  await nodeButton(screen, 'Send SMS', 'Thanks').click()
  await panelOf(screen, 'Send SMS').getByText('Insert a merge tag').click()
  await expect
    .element(screen.getByRole('menuitem', { name: 'awaited.purchase.action' }))
    .toBeVisible()
})

test("a property of the awaited Event is inserted by the Wait for event's name and saved", async () => {
  const { screen, saved } = await editing([purchase([sms(30, '')])])

  await nodeButton(screen, 'Send SMS').click()
  const panel = panelOf(screen, 'Send SMS')
  await panel.getByRole('button', { name: 'Insert event property' }).click()
  await screen.getByRole('combobox', { name: 'Event', exact: true }).click()
  await screen.getByRole('option', { name: 'awaited.purchase' }).click()
  await screen.getByRole('textbox', { name: 'Property name' }).fill('product')
  // Enter inserts, as the Insert button does.
  await userEvent.keyboard('{Enter}')
  await save(screen)

  await expect.poll(saved).toEqual([
    [
      {
        ...purchase(),
        arrived: {
          id: stepId(21),
          steps: [sms(30, '{{ awaited.purchase.properties.product }}')],
        },
      },
    ],
  ])
})

test('a Step using awaited.purchase after a Branch path that skips the wait is warned of, and saves', async () => {
  const text = 'Your {{ awaited.purchase.properties.product }}'
  const { screen, saved } = await editing([branch([purchase()]), sms(50, text)])

  await expect.element(screen.getByText('Not every path passes awaited.purchase')).toBeVisible()
  await nodeButton(screen, 'Send SMS').click()
  await expect
    .element(
      panelOf(screen, 'Send SMS').getByText(
        'Not every path to this step passes the step that keeps awaited.purchase.',
        { exact: false },
      ),
    )
    .toBeVisible()
  await save(screen)

  await expect.poll(saved).toEqual([[branch([purchase()]), sms(50, text)]])
})

test('a Step using awaited.purchase after the wait on every path is not warned of', async () => {
  const { screen } = await editing([
    purchase([sms(30, '{{ awaited.purchase.action }}')]),
    sms(50, 'Your {{ awaited.purchase.properties.product }}'),
  ])

  await nodeButton(screen, 'Send SMS', 'Your').click()
  await expect.element(panelOf(screen, 'Send SMS')).toBeVisible()
  await expect.element(screen.getByText('Not every path', { exact: false })).not.toBeInTheDocument()
})

test("the Branch's builder offers a test of the awaited Event by the Wait for event's name, and saves it", async () => {
  const { screen, saved } = await editing([purchase(), branch()])

  await nodeButton(screen, 'Branch').click()
  const panel = panelOf(screen, 'Branch')
  await panel.getByRole('button', { name: 'Add rule' }).click()
  // The rule just added follows the stored one.
  const added = panel.getByRole('group', { name: 'Rule 2', exact: true })
  await added.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Property of awaited.purchase' }).click()
  await added.getByLabelText('Event property name').fill('plan')
  await added.getByRole('textbox', { name: 'Value' }).fill('gold')
  await save(screen)

  const tested: BranchCondition = {
    ...VIP,
    entries: [
      ...VIP.entries,
      {
        kind: 'property',
        of: { kind: 'awaited', name: 'purchase' },
        key: 'plan',
        test: { kind: 'text', operator: 'eq', value: 'gold' },
      },
    ],
  }
  await expect.poll(saved).toEqual([
    [
      purchase(),
      {
        ...branch(),
        paths: [{ id: stepId(41), condition: tested, steps: [] }],
      },
    ],
  ])
})

test('a later Wait for event saves and reopens a list test on the saved purchase', async () => {
  const review = {
    ...purchase(),
    id: stepId(60),
    name: 'review',
    awaits: {
      kind: 'event',
      matchers: [{ selection: { kind: 'customer', action: 'review.posted' } }],
    },
    arrived: { id: stepId(61), steps: [] },
    timedOut: { id: stepId(62), steps: [] },
  } satisfies AutomationStep
  const { screen, saved } = await editing([purchase(), review])

  await nodeButton(screen, 'Wait for event').last().click()
  const condition = panelOf(screen, 'Wait for event').getByRole('group', {
    name: 'Condition',
    exact: true,
  })
  await condition.getByRole('button', { name: 'Add rule' }).click()
  await condition.getByRole('combobox', { name: 'Field' }).click()
  await screen.getByRole('option', { name: 'Property of awaited.purchase' }).click()
  await condition.getByLabelText('Event property name').fill('products')
  await condition.getByRole('switch', { name: 'Negate group' }).click()
  await condition.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'has an element matching' }).click()
  await condition.getByRole('button', { name: 'Edit element filter' }).click()
  const dialog = screen.getByRole('dialog', { name: 'List element filter' })
  await dialog.getByRole('button', { name: 'Add rule' }).click()
  await dialog.getByLabelText('Element property name').fill('sku')
  await dialog.getByRole('textbox', { name: 'Value' }).fill('Y')
  await dialog.getByRole('switch', { name: 'Negate group' }).click()
  await dialog.getByRole('button', { name: 'Done' }).click()
  await save(screen)

  const edited = (value: string): AutomationStep => ({
    ...review,
    awaits: {
      ...review.awaits,
      condition: {
        kind: 'group',
        combinator: 'and',
        not: true,
        entries: [
          {
            kind: 'property',
            of: { kind: 'awaited', name: 'purchase' },
            key: 'products',
            test: {
              kind: 'list',
              filter: {
                kind: 'group',
                combinator: 'and',
                not: true,
                entries: [
                  { kind: 'property', key: 'sku', test: { kind: 'text', operator: 'eq', value } },
                ],
              },
            },
          },
        ],
      },
    },
  })
  await expect.poll(saved).toEqual([[purchase(), edited('Y')]])
  await screen.unmount()

  const reopened = await editing([purchase(), edited('Y')])
  await nodeButton(reopened.screen, 'Wait for event').last().click()
  await panelOf(reopened.screen, 'Wait for event')
    .getByRole('group', { name: 'Condition', exact: true })
    .getByRole('button', { name: 'Element filter (1 test)', exact: true })
    .click()
  const element = reopened.screen.getByRole('dialog', { name: 'List element filter' })
  await expect.element(element.getByRole('textbox', { name: 'Value' })).toHaveValue('Y')
  await expect.element(element.getByRole('switch', { name: 'Negate group' })).toBeChecked()
  await expectAccessible()
  await element.getByRole('textbox', { name: 'Value' }).fill('Z')
  await element.getByRole('button', { name: 'Done' }).click()
  await save(reopened.screen)

  await expect.poll(reopened.saved).toEqual([[purchase(), edited('Z')]])
})
