import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Route as identityRoute } from '../../../routes/workspaces/$workspaceId/settings/tracking/identity.tsx'
import { can } from '../../../utils/permissions.ts'
import { IdentitySecretSection } from './IdentitySecretSection.tsx'
import { LinkIdentitySection } from './LinkIdentitySection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// TrackingIdentityPage holds how the tracker learns who a visitor is: the Identity secret a signed-in
// page proves an identify with (ADR 0171), for those who hold tokens:manage, and the Link identity
// tokens a tracked link carries to the Workspace's own sites (ADR 0160).
export function TrackingIdentityPage() {
  const { t } = useTranslation()
  const { workspaceId } = identityRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.trackingIdentity)}>
      {(workspace) => (
        <Stack gap="xl">
          {can(workspace, 'tokens:manage') && <IdentitySecretSection workspaceId={workspace.id} />}
          <LinkIdentitySection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
