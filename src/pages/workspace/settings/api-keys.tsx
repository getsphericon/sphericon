import { Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { AddButton } from '../../../components/PageHeader.tsx'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { can } from '../../../utils/permissions.ts'
import { ApiKeysSection } from '../ApiKeysSection.tsx'
import { PersonalTokensSection } from '../PersonalTokensSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// ApiKeysPage holds the Workspace's API tokens, for systems, and apart from them the Personal
// tokens, a member's own credentials for their scripts (ADR 0061). The API tokens open the page:
// their Add is in the page's header and they draw no title under it; the Personal tokens below
// keep their own section header.
export function ApiKeysPage() {
  const { t } = useTranslation()
  const { workspaceId } = apiKeysRoute.useParams()
  const [opened, { open, close }] = useDisclosure(false)

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.nav.apiKeys)}
      renderAdd={(workspace) =>
        can(workspace, 'tokens:manage') && (
          <AddButton label={t(($) => $.settings.tokens.add)} onClick={open} />
        )
      }
    >
      {(workspace) => (
        <Stack gap="xl">
          <ApiKeysSection
            workspaceId={workspace.id}
            canManage={can(workspace, 'tokens:manage')}
            create={{ opened, close }}
          />
          <PersonalTokensSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
