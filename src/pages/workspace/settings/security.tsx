import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Route as securityRoute } from '../../../routes/workspaces/$workspaceId/settings/security.tsx'
import { can } from '../../../utils/permissions.ts'
import { JoinDomainsSection } from '../JoinDomainsSection.tsx'
import { SecondFactorRequirementSection } from '../SecondFactorRequirementSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// SecurityPage holds the Workspace's access policies: the Two-factor requirement every member
// sees (an Owner or Admin can change it), and the Join domains, shown only to who manages them.
export function SecurityPage() {
  const { t } = useTranslation()
  const { workspaceId } = securityRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.security)}>
      {(workspace) => (
        <Stack gap="xl">
          <SecondFactorRequirementSection workspace={workspace} />
          {can(workspace, 'join_domains:manage') ? (
            <JoinDomainsSection workspaceId={workspace.id} />
          ) : null}
        </Stack>
      )}
    </SettingsFrame>
  )
}
