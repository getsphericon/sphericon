import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Route as securityRoute } from '../../../routes/workspaces/$workspaceId/settings/security.tsx'
import { SecondFactorRequirementSection } from '../SecondFactorRequirementSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// SecurityPage holds the Two-factor requirement every member sees (an Owner or Admin can change
// it). The Join domains are on the Team page's Access tab (ADR 0317).
export function SecurityPage() {
  const { t } = useTranslation()
  const { workspaceId } = securityRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.security)}>
      {(workspace) => (
        <Stack gap="xl">
          <SecondFactorRequirementSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
