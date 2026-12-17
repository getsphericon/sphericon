import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Route as trackingRoute } from '../../../routes/workspaces/$workspaceId/settings/tracking/index.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { TrackerConsentSetting, TrackerSetup } from './WebsiteTracking.tsx'

export function TrackingPage() {
  const { t } = useTranslation()
  const { workspaceId } = trackingRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.trackingInstall)}>
      {(workspace) => (
        <Stack gap="xl">
          <TrackerConsentSetting workspace={workspace} />
          <TrackerSetup workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
