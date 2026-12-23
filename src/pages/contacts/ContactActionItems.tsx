import { DownloadTrigger, Menu } from '@mantine/core'
import { IconDownload, IconTrash } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { exportRefused } from '../../hooks/useContactExport.ts'
import type { ContactActions } from './useContactActions.ts'

// Export data, then Erase last and red behind a divider. `afterOthers` draws the divider when
// items precede these (a row's View and Edit), so Erase is always set apart.
export function ContactActionItems({
  actions,
  contactId,
  name,
  afterOthers = false,
}: {
  actions: ContactActions
  contactId: string
  name: string
  afterOthers?: boolean
}) {
  const { t } = useTranslation()
  return (
    <>
      {actions.canExport && (
        <DownloadTrigger data={async () => actions.exportFile(contactId)} onError={exportRefused}>
          {({ download }) => (
            <Menu.Item
              leftSection={<Icon icon={IconDownload} />}
              disabled={actions.exporting}
              onClick={download}
            >
              {t(($) => $.contacts.export)}
            </Menu.Item>
          )}
        </DownloadTrigger>
      )}
      {actions.canErase && (afterOthers || actions.canExport) && <Menu.Divider />}
      {actions.canErase && (
        <Menu.Item
          leftSection={<Icon icon={IconTrash} />}
          onClick={() => actions.erase(contactId, name)}
        >
          {t(($) => $.contacts.erase)}
        </Menu.Item>
      )}
    </>
  )
}
