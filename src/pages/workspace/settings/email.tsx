import { Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { AddButton } from '../../../components/PageHeader.tsx'
import { Route as route } from '../../../routes/workspaces/$workspaceId/settings/email.tsx'
import { can } from '../../../utils/permissions.ts'
import { IntegrationsSection } from '../IntegrationsSection.tsx'
import { ConfirmedOptInSection } from './ConfirmedOptInSection.tsx'
import { DomainsNote } from './DomainsNote.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// The Channel's providers open the page: their Add is in the page's header and they draw no title
// under it; the sections below keep their own headers. The Sending domains are on Domains (ADR 0220),
// which the page links to.
export function EmailSettingsPage() {
  const { workspaceId } = route.useParams()
  const { inbound } = route.useSearch()
  const navigate = route.useNavigate()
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
            inbound={{
              id: inbound,
              onChange: (id) => void navigate({ search: { inbound: id }, replace: true }),
            }}
          />
          <DomainsNote workspaceId={workspaceId} note={t(($) => $.settings.domainsNote.sending)} />
          <ConfirmedOptInSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
