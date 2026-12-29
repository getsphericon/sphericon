import { Alert, Stack, Text } from '@mantine/core'
import { IconSpeakerphone } from '@tabler/icons-react'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ProviderLogo } from '../../../components/ProviderLogo.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { ProviderSetup } from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogSuspenseQueryOptions,
  getSiteConnectionsGetSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms.tsx'
import { Route as connectionRoute } from '../../../routes/workspaces/$workspaceId/settings/ad-platforms_/$connectionId.tsx'
import { catalogEntry } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { AccountStanding } from './AccountStanding.tsx'
import { ConnectionStatusIndicator } from './ConnectionStatusIndicator.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { ConnectionAuthentication, StoreSettings } from './StoreConnectionDetails.tsx'
import { hasConnectionAccount } from './useAccountAccess.ts'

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
        const oauth = provider.setup === ProviderSetup.oauth
        const hasAccount = hasConnectionAccount(connection, oauth)
        return (
          <Stack gap="xl">
            <Text>{provider.displayName}</Text>
            {connection.paused && <Alert>{t(($) => $.settings.adPlatforms.paused)}</Alert>}
            <AccountStanding
              standing={connection.standing}
              sendQuotaPermission={provider.sendQuotaPermission}
            />
            {hasAccount && (
              <ConnectionAuthentication
                store={connection}
                provider={{ displayName: provider.displayName }}
                oauth={oauth || Boolean(connection.oauthMetadata)}
                oauthMethod={t(($) => $.settings.adPlatforms.oauthMethod)}
              />
            )}
            <StoreSettings
              workspaceId={workspaceId}
              store={connection}
              canManage={can(workspace, 'integrations:manage')}
              oauth={oauth}
              hasAccount={hasAccount}
              accountSchema={provider.accountSchema}
              page="adPlatforms"
              onDelete={close}
            />
          </Stack>
        )
      }}
    </SettingsFrame>
  )
}
