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
  return (
    <Menu position="bottom-end">
      <Menu.Target>
        {hasPrimaryAction ? (
          <Tooltip label={label}>
            <Button {...headerControl} px={8} aria-label={label}>
              {chevron}
            </Button>
          </Tooltip>
        ) : (
          <Button {...headerControl} rightSection={chevron}>
            {label}
          </Button>
        )}
      </Menu.Target>
      <Menu.Dropdown miw={160}>{children}</Menu.Dropdown>
    </Menu>
  )
}
