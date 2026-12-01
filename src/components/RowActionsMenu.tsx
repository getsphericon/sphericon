import { ActionIcon, Menu } from '@mantine/core'
import { IconDotsVertical } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

// RowActionsMenu is the three-dots button at the end of a table row; `children` are its
// Menu.Items (destructive ones last, colored red). A click here does not open the row: DataTable
// tells a click on a control or in a portal from one on the row. The dropdown has a minimum
// width, so a menu of short words ("Edit", "Archive") does not hug its labels.
export function RowActionsMenu({ children }: { children: ReactNode }) {
  const { t } = useTranslation()

  return (
    <Menu position="bottom-end" withinPortal>
      <Menu.Target>
        <ActionIcon variant="subtle" color="gray" aria-label={t(($) => $.actions.more)}>
          <IconDotsVertical size={18} />
        </ActionIcon>
      </Menu.Target>
      <Menu.Dropdown miw={160}>{children}</Menu.Dropdown>
    </Menu>
  )
}
