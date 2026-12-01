import { Menu } from '@mantine/core'
import { useTranslation } from 'react-i18next'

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
        <Menu.Item disabled={actions.exporting} onClick={() => actions.exportData(contactId)}>
          {t(($) => $.contacts.export)}
        </Menu.Item>
      )}
      {actions.canErase && (afterOthers || actions.canExport) && <Menu.Divider />}
      {actions.canErase && (
        <Menu.Item color="red" onClick={() => actions.erase(contactId, name)}>
          {t(($) => $.contacts.erase)}
        </Menu.Item>
      )}
    </>
  )
}
