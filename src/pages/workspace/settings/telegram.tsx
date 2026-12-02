import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { AddButton } from '../../../components/PageHeader.tsx'
import { Route as route } from '../../../routes/workspaces/$workspaceId/settings/channels/telegram.tsx'
import { can } from '../../../utils/permissions.ts'
import { IntegrationsSection } from '../IntegrationsSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// The page is the Channel's list of providers alone: its Add is in the page's header, and the list
// draws no title of its own under it.
export function TelegramSettingsPage() {
  const { workspaceId } = route.useParams()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.integrations.channels.telegram)}
      renderAdd={(workspace) =>
        can(workspace, 'integrations:manage') && (
          <AddButton label={t(($) => $.settings.integrations.add)} onClick={open} />
        )
      }
    >
      {(workspace) => (
        <IntegrationsSection
          workspace={workspace}
          channelFilter="telegram"
          create={{ opened, close }}
        />
      )}
    </SettingsFrame>
  )
}
