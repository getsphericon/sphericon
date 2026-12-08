import { Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { AddButton } from '../../../components/PageHeader.tsx'
import { Route as route } from '../../../routes/workspaces/$workspaceId/settings/channels/email.tsx'
import { can } from '../../../utils/permissions.ts'
import { IntegrationsSection } from '../IntegrationsSection.tsx'
import { SendingDomainsSection } from '../SendingDomainsSection.tsx'
import { ConfirmedOptInSection } from './ConfirmedOptInSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// The Channel's providers open the page: their Add is in the page's header and they draw no title
// under it; the sections below keep their own headers.
export function EmailSettingsPage() {
  const { workspaceId } = route.useParams()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.integrations.channels.email)}
      renderAdd={(workspace) =>
        can(workspace, 'integrations:manage') && (
          <AddButton label={t(($) => $.settings.integrations.add)} onClick={open} />
        )
      }
    >
      {(workspace) => (
        <Stack gap="xl">
          <IntegrationsSection
            workspace={workspace}
            channelFilter="email"
            create={{ opened, close }}
          />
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
