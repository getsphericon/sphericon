import { Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { ConsentStatementSection } from '../../../components/workspace-settings/ConsentStatementSection.tsx'
import { Route as privacyRoute } from '../../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { can } from '../../../utils/permissions.ts'
import { PrivacyRequestsSection } from '../PrivacyRequestsSection.tsx'
import { ConfirmationEmailSection } from './ConfirmationEmailSection.tsx'
import { EngagementTrackingDefaultSection } from './EngagementTrackingDefaultSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { VerifiedAddressSection } from './VerifiedAddressSection.tsx'
import { VisitorRetentionSection } from './VisitorRetentionSection.tsx'

// The Workspace's consent policy and its Privacy requests (ADR 0297, ADR 0423). Every member opens
// the page: it shows them the policy as it is, and the requests only to those who handle them.
export function PrivacyPage() {
  const { t } = useTranslation()
  const { workspaceId } = privacyRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.privacy)}>
      {(workspace) => (
        <Stack gap="xl">
          <ConsentStatementSection workspace={workspace} />
          <VerifiedAddressSection workspace={workspace} />
          {can(workspace, 'workspace:update') ? (
            <ConfirmationEmailSection workspaceId={workspace.id} />
          ) : null}
          <EngagementTrackingDefaultSection workspace={workspace} />
          <VisitorRetentionSection workspace={workspace} />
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
        </Stack>
      )}
    </SettingsFrame>
  )
}
