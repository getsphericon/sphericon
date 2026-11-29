import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Route as route } from '../../../routes/workspaces/$workspaceId/settings/channels/email.tsx'
import { can } from '../../../utils/permissions.ts'
import { IntegrationsSection } from '../IntegrationsSection.tsx'
import { SendingDomainsSection } from '../SendingDomainsSection.tsx'
import { ConfirmedOptInSection } from './ConfirmedOptInSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function EmailSettingsPage() {
  const { workspaceId } = route.useParams()
  const { t } = useTranslation()
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.integrations.channels.email)}
    >
      {(workspace) => (
        <Stack gap="xl">
          <IntegrationsSection workspace={workspace} channelFilter="email" />
          <SendingDomainsSection
            workspaceId={workspaceId}
            canEdit={can(workspace, 'sending_domains:manage')}
          />
          <ConfirmedOptInSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
