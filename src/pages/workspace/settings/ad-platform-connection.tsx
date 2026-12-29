import { Alert, Stack, Text } from '@mantine/core'
import { IconSpeakerphone } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ProviderLogo } from '../../../components/ProviderLogo.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import {
  getSiteConnectionsCatalogSuspenseQueryOptions,
  getSiteConnectionsGetSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms.tsx'
import { Route as connectionRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms_/$connectionId.tsx'
import { catalogEntry } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { AccountStanding } from './connection/AccountStanding.tsx'
import { ConnectionAccountSettings } from './connection/ConnectionAccountSettings.tsx'
import { ConnectionAuthentication } from './connection/ConnectionAuthentication.tsx'
import { ConnectionStatusIndicator } from './connection/ConnectionStatusIndicator.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// The page of a Connection to an Ad platform: its account, check, pause, name, uses and deletion,
// as a store's Connection has them.
export function AdPlatformConnectionPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.settings.connections.loadError)}
    >
      <ConnectionPage />
    </QueryBoundary>
  )
}

function ConnectionPage() {
  const { t } = useTranslation()
  const { workspaceId, connectionId } = connectionRoute.useParams()
  const navigate = useNavigate()
  const [{ data: connection }, { data: catalog }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsGetSuspenseQueryOptions(workspaceId, connectionId),
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
    ],
  })
  const provider = catalogEntry(catalog, connection.providerId)
  const trail = (
    <AnchorLink to={listRoute.to} params={{ workspaceId }}>
      {t(($) => $.settings.adPlatforms.title)}
    </AnchorLink>
  )
  const close = () => void navigate({ to: listRoute.to, params: { workspaceId } })
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={connection.name}
      trail={trail}
      logo={
        <ProviderLogo entry={provider} workspaceId={workspaceId} fallbackIcon={IconSpeakerphone} />
      }
      renderStatus={() => <ConnectionStatusIndicator connection={connection} />}
    >
      {(workspace) => {
        if (!provider?.adAudiences) {
          return <Alert>{t(($) => $.settings.store.connectionNotFound)}</Alert>
        }
        return (
          <Stack gap="xl">
            <Text>{provider.displayName}</Text>
            {connection.paused && <Alert>{t(($) => $.settings.adPlatforms.paused)}</Alert>}
            <AccountStanding
              standing={connection.standing}
              sendQuotaPermission={provider.sendQuotaPermission}
            />
            <ConnectionAuthentication
              connection={connection}
              entry={{ displayName: provider.displayName, setup: provider.setup }}
              oauthMethod={t(($) => $.settings.adPlatforms.oauthMethod)}
            />
            <ConnectionAccountSettings
              workspaceId={workspaceId}
              connection={connection}
              entry={provider}
              canManage={can(workspace, 'integrations:manage')}
              page="adPlatforms"
              onDelete={close}
            />
          </Stack>
        )
      }}
    </SettingsFrame>
  )
}
