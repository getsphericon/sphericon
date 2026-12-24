import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type { AutomationVersion } from '../../generated/site-orval/models.ts'
import { draftAutomation, nodeButton, renderEditor } from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'

// The panel of the Trigger of an Automation that ends on the events given.
async function renderEndings(endings: Pick<AutomationVersion, 'exitEvents' | 'goalEvent'>) {
  const automation = draftAutomation([])
  const { screen } = await renderEditor({
    ...automation,
    draft: automation.draft && { ...automation.draft, ...endings },
  })
  await nodeButton(screen, 'Trigger').click()
  return screen
}

const customer = (action: string) => ({ selection: { kind: 'customer' as const, action } })

// A removed event takes its button with it: a keyboard user would otherwise start again from the
// top of the page.
test('removing an exit event by keyboard moves the focus to the one in its place, the one now last, or Add', async () => {
  const screen = await renderEndings({
    exitEvents: ['a', 'b', 'c', 'd'].map((name) => customer(`order.${name}`)),
    goalEvent: null,
  })
  const exitEvent = (at: number) =>
    screen.getByRole('group', { name: `Exit event ${at}`, exact: true })
  const actionOf = (at: number) =>
    exitEvent(at).getByRole('combobox', { name: 'Event', exact: true })
  const removeOf = (at: number) =>
    exitEvent(at).getByRole('button', { name: 'Remove', exact: true })
  await expect.element(actionOf(4)).toHaveValue('order.d')
  await expectAccessible()

  // The first of a, b, c, d: b takes its place.
  removeOf(1).element().focus()
  await userEvent.keyboard('{Enter}')
  await expect.element(exitEvent(4)).not.toBeInTheDocument()
  await expect.element(actionOf(1)).toHaveValue('order.b')
  await expect.element(removeOf(1)).toHaveFocus()

  // The middle one of b, c, d: d takes its place.
  removeOf(2).element().focus()
  await userEvent.keyboard('{Enter}')
  await expect.element(exitEvent(3)).not.toBeInTheDocument()
  await expect.element(actionOf(2)).toHaveValue('order.d')
  await expect.element(removeOf(2)).toHaveFocus()

  // The last of b, d: b is now last.
  await userEvent.keyboard('{Enter}')
  await expect.element(exitEvent(2)).not.toBeInTheDocument()
  await expect.element(actionOf(1)).toHaveValue('order.b')
  await expect.element(removeOf(1)).toHaveFocus()

  await userEvent.keyboard('{Enter}')
  await expect.element(exitEvent(1)).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add exit event' })).toHaveFocus()
})

test('removing the goal event by keyboard moves the focus to its Add', async () => {
  const screen = await renderEndings({ exitEvents: [], goalEvent: customer('order.paid') })
  const goal = screen.getByRole('group', { name: 'Goal event', exact: true })
  const remove = goal.getByRole('button', { name: 'Remove', exact: true })
  await expect.element(remove).toBeVisible()

  remove.element().focus()
  await userEvent.keyboard('{Enter}')

  await expect.element(goal).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Add goal event' })).toHaveFocus()
})
