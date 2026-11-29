import { useTranslation } from 'react-i18next'

import { Route as route } from '../../../routes/workspaces/$workspaceId/settings/channels/sms.tsx'
import { IntegrationsSection } from '../IntegrationsSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function SmsSettingsPage() {
  const { workspaceId } = route.useParams()
  const { t } = useTranslation()
  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.integrations.channels.sms)}>
      {(workspace) => <IntegrationsSection workspace={workspace} channelFilter="sms" />}
    </SettingsFrame>
  )
}
