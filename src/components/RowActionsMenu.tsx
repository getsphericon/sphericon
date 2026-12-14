import { ActionIcon, Menu } from '@mantine/core'
import { IconDotsVertical } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

// RowActionsMenu is the three-dots button at the end of a table row; `children` are its
// Menu.Items (destructive ones last, behind a divider). The dropdown has a minimum
// width, so a menu of short words ("Edit", "Archive") does not hug its labels.
export function RowActionsMenu({ children }: { children: ReactNode }) {
  const { t } = useTranslation()

  return (
    <Menu position="bottom-end">
      <Menu.Target>
        <ActionIcon variant="subtle" color="gray" aria-label={t(($) => $.actions.more)}>
          <IconDotsVertical size={18} />
        </ActionIcon>
      </Menu.Target>
      <Menu.Dropdown miw={160}>{children}</Menu.Dropdown>
    </Menu>
  )
}
