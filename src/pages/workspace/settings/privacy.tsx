import { Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Route as privacyRoute } from '../../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { can } from '../../../utils/permissions.ts'
import { PrivacyRequestsSection } from '../PrivacyRequestsSection.tsx'
import { ConfirmedOptInSection } from './ConfirmedOptInSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// Privacy requests and the Workspace's consent policy (ADR 0297). Every member opens the page: it
// shows them whether confirmed opt-in is on, and the requests only to those who handle them.
export function PrivacyPage() {
  const { t } = useTranslation()
  const { workspaceId } = privacyRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.privacy)}>
      {(workspace) => (
        <Stack gap="xl">
          <Stack gap="xs">
            <Title order={2}>{t(($) => $.settings.privacy.title)}</Title>
            {can(workspace, 'contacts:erase') ? (
              <PrivacyRequestsSection workspaceId={workspace.id} />
            ) : (
              <Text variant="description" size="sm" c="dimmed">
                {t(($) => $.settings.privacy.membersOnly)}
              </Text>
            )}
          </Stack>
          <ConfirmedOptInSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
