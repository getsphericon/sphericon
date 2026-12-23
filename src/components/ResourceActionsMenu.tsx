import { Button, Menu } from '@mantine/core'
import { IconChevronDown } from '@tabler/icons-react'
import type { ReactNode } from 'react'

import { Icon } from './Icon.tsx'

// A standalone menu of a page's actions: the button shows the label. Beside a primary header
// action, the menu is a ResourceActionsChevron.
export function ResourceActionsMenu({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Menu position="bottom-end">
      <Menu.Target>
        <Button variant="default" rightSection={<Icon icon={IconChevronDown} />}>
          {label}
        </Button>
      </Menu.Target>
      <Menu.Dropdown miw={160}>{children}</Menu.Dropdown>
    </Menu>
  )
}
