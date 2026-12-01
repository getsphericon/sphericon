import { ActionIcon, Menu, Tooltip } from '@mantine/core'
import { IconDotsVertical } from '@tabler/icons-react'
import type { ReactNode } from 'react'

// The actions of a resource page besides its Edit and its state actions: what is rare (an export
// of its data) and every destructive action, which never stands in view (docs/standards/ui.md,
// "Page header"). Three dots at the right of the title, after Edit, the same at every width. `label` names it for its resource ("Contact actions"), in its tooltip and for a
// screen reader. `children` are the Menu.Items, an irreversible one last and red.
export function ResourceActionsMenu({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Menu position="bottom-end" withArrow>
      <Menu.Target>
        <Tooltip withArrow label={label} events={{ hover: true, focus: true, touch: false }}>
          <ActionIcon variant="quiet" size="input-sm" aria-label={label}>
            <IconDotsVertical size={18} />
          </ActionIcon>
        </Tooltip>
      </Menu.Target>
      <Menu.Dropdown miw={160}>{children}</Menu.Dropdown>
    </Menu>
  )
}
