import { Alert } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteIntegrationsGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/integrations/$integrationId/credentials.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { channelRoutes } from '../../../utils/channelRoutes.ts'
import { can } from '../../../utils/permissions.ts'
import { CredentialsModal } from '../CredentialsModal.tsx'
import { hasCredentials } from '../integrationForm.ts'
import { SettingsFrame } from './SettingsFrame.tsx'

function Credentials() {
  const { workspaceId, integrationId } = Route.useParams()
  const navigate = Route.useNavigate()
  const { data: integration } = useSuspenseQuery(
    siteIntegrationsGetOptions({ path: { workspaceId, id: integrationId } }),
  )
  if (!hasCredentials(integration)) {
    return <NotFoundPage />
  }
  return (
    <CredentialsModal
      workspaceId={workspaceId}
      integration={integration}
      onClose={() =>
        void navigate({
          to: channelRoutes[integration.channel],
          params: { workspaceId },
          replace: true,
        })
      }
    />
  )
}

export function IntegrationCredentialsPage() {
  const { workspaceId } = Route.useParams()
  const { t } = useTranslation()
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.integrations.credentials.open)}
    >
      {(workspace) =>
        can(workspace, 'integrations:manage') ? (
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.settings.integrations.loadError)}
            renderError={(error) => (hasErrorStatus(error, [404]) ? <NotFoundPage /> : undefined)}
          >
            <Credentials />
          </QueryBoundary>
        ) : (
          <Alert>{t(($) => $.settings.integrations.credentials.forbidden)}</Alert>
        )
      }
    </SettingsFrame>
  )
}
