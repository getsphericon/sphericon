import { useTranslation } from 'react-i18next'

import { Route as route } from '../../../routes/workspaces/$workspaceId/settings/channels/telegram.tsx'
import { IntegrationsSection } from '../IntegrationsSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function TelegramSettingsPage() {
  const { workspaceId } = route.useParams()
  const { t } = useTranslation()
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.integrations.channels.telegram)}
    >
      {(workspace) => <IntegrationsSection workspace={workspace} channelFilter="telegram" />}
    </SettingsFrame>
  )
}
