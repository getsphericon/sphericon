import { expect, test } from 'vitest'
import type { Locator } from 'vitest/browser'

import type { AutomationStep, EventFilter } from '../../generated/site-orval/models.ts'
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

async function renderMatchers(target: 'Exit event 1' | 'Goal event' | 'Wait for event') {
  const waiting = target === 'Wait for event'
  const purchase = { selection: { kind: 'customer' as const, action: 'order.created' } }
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
  return renderEditor({
    ...automation,
    draft: automation.draft && {
      ...automation.draft,
      exitEvents:
        target === 'Exit event 1'
          ? []
          : [
              {
                selection: { kind: 'customer', action: 'order.cancelled' },
                filter: productFilter('X'),
              },
            ],
      goalEvent:
        target === 'Goal event'
          ? null
          : { selection: { kind: 'customer', action: 'order.paid' }, filter: productFilter('Y') },
    },
  })
}

// Edit one matcher per browser run while checking that saving it preserves both siblings.
test.each([
  { target: 'Exit event 1', sku: 'X', action: 'order.cancelled', button: 'Add exit event' },
  { target: 'Goal event', sku: 'Y', action: 'order.paid', button: 'Add goal event' },
] as const)(
  '$target can save and reopen its own list filter',
  async ({ target, sku, action, button }) => {
    const editor = await renderMatchers(target)
    const { screen } = editor
    const node = nodeButton(screen, 'Trigger')
    await node.click()
    await screen.getByRole('button', { name: button }).click()
    const matcher = screen.getByRole('group', { name: target })
    await matcher.getByRole('combobox', { name: 'Event', exact: true }).fill(action)
    const dialog = await saveAndReopenFilter(editor, { node, matcher }, sku)
    await expect.element(dialog.getByRole('textbox', { name: 'Value' })).toHaveValue(sku)
    await expectAccessible()
    await dialog.getByRole('button', { name: 'Done' }).click()
  },
)

test('Wait for event can save and reopen its own list filter', async () => {
  const editor = await renderMatchers('Wait for event')
  const node = nodeButton(editor.screen, 'Wait for event')
  await node.click()
  const matcher = panelOf(editor.screen, 'Wait for event').getByRole('group', { name: 'Event 1' })
  const dialog = await saveAndReopenFilter(editor, { node, matcher }, 'Z')
  await expect.element(dialog.getByRole('textbox', { name: 'Value' })).toHaveValue('Z')
  await expectAccessible()
  await dialog.getByRole('button', { name: 'Done' }).click()
})

async function saveAndReopenFilter(
  { screen, bodies }: Awaited<ReturnType<typeof renderEditor>>,
  { node, matcher }: { node: Locator; matcher: Locator },
  sku: string,
) {
  const dialog = screen.getByRole('dialog', { name: 'List element filter' })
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
        exitEvents: [
          {
            selection: { kind: 'customer', action: 'order.cancelled' },
            filter: productFilter('X'),
          },
        ],
        goalEvent: {
          selection: { kind: 'customer', action: 'order.paid' },
          filter: productFilter('Y'),
        },
        steps: {
          steps: [
            {
              awaits: {
                matchers: [
                  {
                    selection: { kind: 'customer', action: 'order.created' },
                    filter: productFilter('Z'),
                  },
                ],
              },
            },
          ],
        },
      },
    ])

  await node.click()
  await expectAccessible()
  await expect.element(matcher.getByLabelText('Event property name')).toHaveValue('products')
  await matcher.getByRole('button', { name: 'Element filter (1 test)', exact: true }).click()
  await expect.element(dialog.getByLabelText('Element property name')).toHaveValue('sku')
  return dialog
}
