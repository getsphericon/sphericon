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

async function openMatcher(target: string) {
  const waiting = target === 'Wait for event'
  const purchase = { action: 'order.created' }
  const wait: AutomationStep = {
    id: stepId(20),
    type: 'wait_for_event',
    name: 'purchase',
    timeoutSeconds: 86_400,
    awaits: {
      kind: 'event',
      matchers: [waiting ? purchase : { ...purchase, filter: productFilter('Z') }],
    },
    arrived: { id: stepId(21), steps: [] },
    timedOut: { id: stepId(22), steps: [] },
  }
  const automation = draftAutomation([wait])
  const { screen, bodies } = await renderEditor({
    ...automation,
    draft: automation.draft && {
      ...automation.draft,
      exitEvents:
        target === 'Exit event 1'
          ? []
          : [{ action: 'order.cancelled', filter: productFilter('X') }],
      goalEvent:
        target === 'Goal event' ? null : { action: 'order.paid', filter: productFilter('Y') },
    },
  })

  const node = nodeButton(screen, waiting ? 'Wait for event' : 'Trigger')
  await node.click()
  const matcher = waiting
    ? panelOf(screen, 'Wait for event').getByRole('group', { name: 'Event 1' })
    : screen.getByRole('group', { name: target })
  const dialog = screen.getByRole('dialog', { name: 'List element filter' })
  if (!waiting) {
    const exit = target === 'Exit event 1'
    await screen.getByRole('button', { name: exit ? 'Add exit event' : 'Add goal event' }).click()
    await matcher
      .getByRole('combobox', { name: 'Event', exact: true })
      .fill(exit ? 'order.cancelled' : 'order.paid')
  }
  return { screen, bodies, node, matcher, dialog }
}

// Edit one matcher per browser run while checking that saving it preserves both siblings.
test.each([
  { target: 'Exit event 1', sku: 'X' },
  { target: 'Goal event', sku: 'Y' },
  { target: 'Wait for event', sku: 'Z' },
])('$target can save and reopen its own list filter', async ({ target, sku }) => {
  const { screen, bodies, node, matcher, dialog } = await openMatcher(target)
  await matcher.getByRole('button', { name: 'Add rule' }).click()
  await matcher.getByLabelText('Event property name').fill('products')
  await matcher.getByRole('combobox', { name: 'Operator' }).click()
  await screen.getByRole('option', { name: 'has an element matching' }).click()
  await matcher.getByRole('button', { name: 'Edit element filter' }).click()
  await dialog.getByRole('button', { name: 'Add rule' }).click()
  await dialog.getByLabelText('Element property name').fill('sku')
  await dialog.getByRole('textbox', { name: 'Value' }).fill(sku)
  await dialog.getByRole('button', { name: 'Done' }).click()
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

  await node.click()
  await expectAccessible()
  await expect.element(matcher.getByLabelText('Event property name')).toHaveValue('products')
  await matcher.getByRole('button', { name: 'Element filter (1 test)', exact: true }).click()
  await expect.element(dialog.getByLabelText('Element property name')).toHaveValue('sku')
  await expect.element(dialog.getByRole('textbox', { name: 'Value' })).toHaveValue(sku)
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Done' }).click()
})
