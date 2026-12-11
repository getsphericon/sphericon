import { Menu } from '@mantine/core'
import { expect, test } from 'vitest'

import { expectAccessible } from '../test/expectAccessible.ts'
import { renderWithProviders } from '../test/renderWithProviders.tsx'
import { ResourceActionsChevron } from './ResourceActionsChevron.tsx'
import { ResourceActionsMenu } from './ResourceActionsMenu.tsx'

// The chevron beside a primary action names its menu in a tooltip, and the menu button's own
// attributes (aria-haspopup, aria-expanded, aria-controls) stay on the button, not on the tooltip.
test('the compact chevron is a menu button that says whether its menu is open', async () => {
  const screen = await renderWithProviders(
    <ResourceActionsChevron label="Rule actions">
      <Menu.Item>{'Delete'}</Menu.Item>
    </ResourceActionsChevron>,
  )

  const chevron = screen.getByRole('button', { name: 'Rule actions' })
  await expect.element(chevron).toHaveAttribute('aria-haspopup', 'menu')
  await expect.element(chevron).toHaveAttribute('aria-expanded', 'false')

  await chevron.hover()
  await expect.element(screen.getByRole('tooltip')).toHaveTextContent('Rule actions')

  await chevron.click()
  await expect.element(chevron).toHaveAttribute('aria-expanded', 'true')
  const menu = screen.getByRole('menu')
  await expect.element(menu).toHaveAccessibleName('Rule actions')
  await expect.element(screen.getByRole('menuitem', { name: 'Delete' })).toBeVisible()
  await expectAccessible()
})

test('the standalone menu button shows its label and says whether its menu is open', async () => {
  const screen = await renderWithProviders(
    <ResourceActionsMenu label="Message actions">
      <Menu.Item>{'Delete'}</Menu.Item>
    </ResourceActionsMenu>,
  )

  const button = screen.getByRole('button', { name: 'Message actions' })
  await expect.element(button).toHaveAttribute('aria-expanded', 'false')
  await button.click()
  await expect.element(button).toHaveAttribute('aria-expanded', 'true')
  await expect.element(screen.getByRole('menuitem', { name: 'Delete' })).toBeVisible()
})
