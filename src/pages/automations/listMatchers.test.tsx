import { expect, test } from 'vitest'

import type { AutomationStep, EventFilter } from '../../generated/site/types.gen.ts'
import {
  draftAutomation,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { stepId } from '../../test/payloads.ts'

function productFilter(sku: string): EventFilter {
  return {
    kind: 'group',
    combinator: 'and',
    entries: [
      {
        kind: 'property',
        key: 'products',
        test: {
          kind: 'list',
          filter: {
            kind: 'group',
            combinator: 'and',
            entries: [
              { kind: 'property', key: 'sku', test: { kind: 'text', operator: 'eq', value: sku } },
            ],
          },
        },
      },
    ],
  }
}

test('exit, goal, and Wait for event can save and reopen their own list filters', async () => {
  const wait: AutomationStep = {
    id: stepId(20),
    type: 'wait_for_event',
    name: 'purchase',
    timeoutSeconds: 86_400,
    awaits: { kind: 'event', matchers: [{ action: 'order.created' }] },
    arrived: { id: stepId(21), steps: [] },
    timedOut: { id: stepId(22), steps: [] },
  }
  const { screen, bodies } = await renderEditor(draftAutomation([wait]))

  await nodeButton(screen, 'Trigger').click()
  await screen.getByRole('button', { name: 'Add exit event' }).click()
  await screen.getByRole('button', { name: 'Add goal event' }).click()
  const exit = screen.getByRole('group', { name: 'Exit event 1' })
  const goal = screen.getByRole('group', { name: 'Goal event' })
  const awaited = panelOf(screen, 'Wait for event').getByRole('group', { name: 'Event 1' })
  const dialog = screen.getByRole('dialog', { name: 'List element filter' })

  await exit.getByRole('combobox', { name: 'Event', exact: true }).fill('order.cancelled')
  await goal.getByRole('combobox', { name: 'Event', exact: true }).fill('order.paid')
  const authorFilter = async (matcher: typeof exit, sku: string) => {
    await matcher.getByRole('button', { name: 'Add rule' }).click()
    await matcher.getByLabelText('Event property name').fill('products')
    await matcher.getByRole('combobox', { name: 'Operator' }).click()
    await screen.getByRole('option', { name: 'has an element matching' }).click()
    await matcher.getByRole('button', { name: 'Edit element filter' }).click()
    await dialog.getByRole('button', { name: 'Add rule' }).click()
    await dialog.getByLabelText('Element property name').fill('sku')
    await dialog.getByRole('textbox', { name: 'Value' }).fill(sku)
    await dialog.getByRole('button', { name: 'Done' }).click()
  }
  await authorFilter(exit, 'X')
  await authorFilter(goal, 'Y')
  await nodeButton(screen, 'Wait for event').click()
  await authorFilter(awaited, 'Z')
  await save(screen)

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        exitEvents: [{ action: 'order.cancelled', filter: productFilter('X') }],
        goalEvent: { action: 'order.paid', filter: productFilter('Y') },
        steps: {
          steps: [
            { awaits: { matchers: [{ action: 'order.created', filter: productFilter('Z') }] } },
          ],
        },
      },
    ])

  await nodeButton(screen, 'Trigger').click()
  await expectAccessible()
  const reopenFilter = async (matcher: typeof exit, sku: string) => {
    await expect.element(matcher.getByLabelText('Event property name')).toHaveValue('products')
    await matcher.getByRole('button', { name: 'Element filter (1 test)', exact: true }).click()
    await expect.element(dialog.getByLabelText('Element property name')).toHaveValue('sku')
    await expect.element(dialog.getByRole('textbox', { name: 'Value' })).toHaveValue(sku)
    await expectAccessible()
    await dialog.getByRole('button', { name: 'Done' }).click()
  }
  await reopenFilter(exit, 'X')
  await reopenFilter(goal, 'Y')
  await nodeButton(screen, 'Wait for event').click()
  await reopenFilter(awaited, 'Z')
})
