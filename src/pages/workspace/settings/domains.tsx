import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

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
  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.domains)}>
      {(workspace) => (
        <Stack gap="xl">
          <SendingDomainsSection
            workspaceId={workspaceId}
            canEdit={can(workspace, 'sending_domains:manage')}
          />
          <TrackingDomainSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
