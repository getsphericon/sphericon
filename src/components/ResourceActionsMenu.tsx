import { Button, Menu, Tooltip } from '@mantine/core'
import { IconChevronDown } from '@tabler/icons-react'
import type { ReactNode } from 'react'

import { headerControl } from './headerControl.ts'

// A standalone menu names its actions. Beside a primary header action, only the chevron is visible.
export function ResourceActionsMenu({
  label,
  hasPrimaryAction = false,
  children,
}: {
  label: string
  hasPrimaryAction?: boolean
  children: ReactNode
}) {
  const chevron = <IconChevronDown size={14} aria-hidden />
  if (!hasPrimaryAction) {
    return (
      <Menu position="bottom-end">
        <Menu.Target>
          <Button {...headerControl} rightSection={chevron}>
            {label}
          </Button>
        </Menu.Target>
        <Menu.Dropdown miw={160}>{children}</Menu.Dropdown>
      </Menu>
    )
  }
  // The Tooltip wraps Menu.Target, not the Button: Menu.Target puts the menu button's attributes
  // (aria-haspopup, aria-expanded, aria-controls, id) on its child, and a Tooltip there would pass
  // them to its floating label instead of the Button.
  return (
    <Menu position="bottom-end">
      <Tooltip label={label}>
        <Menu.Target>
          <Button {...headerControl} px={8} aria-label={label}>
            {chevron}
          </Button>
        </Menu.Target>
      </Tooltip>
      <Menu.Dropdown miw={160}>{children}</Menu.Dropdown>
    </Menu>
  )
}
