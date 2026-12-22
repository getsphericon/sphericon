import { Stack } from '@mantine/core'
import { Outlet } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { can } from '../../../utils/permissions.ts'
import { ApiKeysSection } from '../ApiKeysSection.tsx'
import { PersonalTokensSection } from '../PersonalTokensSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// ApiKeysPage holds two sections of equal weight (ADR 0220): the Workspace's API tokens, for
// systems, and the Personal tokens, a member's own credentials for their scripts (ADR 0061). Each
// has its own header and Add and says whose its tokens are and when they end, so the page's header
// holds no Add.
export function ApiKeysPage() {
  const { t } = useTranslation()
  const { workspaceId } = apiKeysRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.apiKeys)}>
      {(workspace) => (
        <Stack gap="xl">
          <ApiKeysSection workspaceId={workspace.id} canManage={can(workspace, 'tokens:manage')} />
          <PersonalTokensSection workspace={workspace} />
          <Outlet />
        </Stack>
      )}
    </SettingsFrame>
  )
}
