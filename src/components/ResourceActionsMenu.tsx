import { Button, Menu } from '@mantine/core'
import { IconChevronDown } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

// The actions of a resource page that are not its Edit or a state action (an export, an erasure):
// one menu at the right of the title, the same at every width (docs/standards/ui.md, "Page
// header"). It reads "Actions" and is named for its resource ("Contact actions"), so a screen
// reader tells it from a table's Actions menu on the same page. `children` are the Menu.Items, an
// irreversible one last and red.
export function ResourceActionsMenu({ label, children }: { label: string; children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <Menu position="bottom-end" withArrow>
      <Menu.Target>
        <Button variant="default" rightSection={<IconChevronDown size={14} />} aria-label={label}>
          {t(($) => $.actions.menu)}
        </Button>
      </Menu.Target>
      <Menu.Dropdown miw={160}>{children}</Menu.Dropdown>
    </Menu>
  )
}
