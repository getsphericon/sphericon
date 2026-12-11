import { Button, Menu, Tooltip } from '@mantine/core'
import { IconChevronDown } from '@tabler/icons-react'
import type { ReactNode } from 'react'

import { headerControl } from './headerControl.ts'

// The menu of a page's actions beside its primary header action: only the chevron is visible, and
// the label names it in a tooltip. A menu that stands alone names its actions: ResourceActionsMenu.
export function ResourceActionsChevron({
  label,
  children,
}: {
  label: string
  children: ReactNode
}) {
  // The Tooltip wraps Menu.Target, not the Button: Menu.Target puts the menu button's attributes
  // (aria-haspopup, aria-expanded, aria-controls, id) on its child, and a Tooltip there would pass
  // them to its floating label instead of the Button.
  return (
    <Menu position="bottom-end">
      <Tooltip label={label}>
        <Menu.Target>
          <Button {...headerControl} px={8} aria-label={label}>
            <IconChevronDown size={14} aria-hidden />
          </Button>
        </Menu.Target>
      </Tooltip>
      <Menu.Dropdown miw={160}>{children}</Menu.Dropdown>
    </Menu>
  )
}
