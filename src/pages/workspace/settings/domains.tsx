import { Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { AddButton } from '../../../components/PageHeader.tsx'
import { Route as route } from '../../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { can } from '../../../utils/permissions.ts'
import { SendingDomainsSection } from '../SendingDomainsSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { TrackingDomainSection } from './TrackingDomainSection.tsx'

// DomainsPage holds the DNS records a person adds at their registrar in one sitting (ADR 0220): the
// Sending domains, the sending identity whatever the Integration (ADR 0010), and the Tracking domain
// (ADR 0071). The two stay independent and are only shown together.
export function DomainsPage() {
  const { workspaceId } = route.useParams()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.nav.domains)}
      renderAdd={(workspace) =>
        can(workspace, 'sending_domains:manage') && (
          <AddButton label={t(($) => $.settings.sendingDomains.create)} onClick={open} />
        )
      }
    >
      {(workspace) => (
        <Stack gap="xl">
          <SendingDomainsSection
            workspaceId={workspaceId}
            create={{ opened, close }}
            canEdit={can(workspace, 'sending_domains:manage')}
          />
          <TrackingDomainSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
