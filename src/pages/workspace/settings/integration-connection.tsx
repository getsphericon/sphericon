import { Alert, Badge, Stack, Text } from '@mantine/core'
import { useQuery, useQueryClient, useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { connectionSends } from '../../../components/sending-setup/senderLink.ts'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import type {
  ConnectionDetails,
  SiteProviderCatalogEntry,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogSuspenseQueryOptions,
  getSiteConnectionsGetSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListQueryOptions } from '../../../generated/site-orval/site-data-sources/site-data-sources.ts'
import { useUnlistedSenders } from '../../../hooks/useServiceConnections.ts'
import { useStillHere } from '../../../hooks/useStillHere.ts'
import { Route as integrationsRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations.tsx'
import { Route as connectionRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations_/$providerId_/connections/$connectionId.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { catalogEntry } from '../../../utils/catalogEntry.ts'
import { dataSourceLink } from '../../../utils/dataSourceLink.ts'
import { can } from '../../../utils/permissions.ts'
import { AccountStanding } from './connection/AccountStanding.tsx'
import { ConnectionAccountSettings } from './connection/ConnectionAccountSettings.tsx'
import { ConnectionAuthentication } from './connection/ConnectionAuthentication.tsx'
import { ConnectionStatusIndicator } from './connection/ConnectionStatusIndicator.tsx'
import { ConnectionBlocks } from './ConnectionBlocks.tsx'
import { DataSourceLogo } from './DataSourceLogo.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// The page of a Connection that does not send, whatever it is for (ADR 0422): its account, then what
// it is used for.
export function IntegrationConnectionPage() {
  const { connectionId } = connectionRoute.useParams()
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.settings.connections.loadError)}
      renderError={(error) => (hasErrorStatus(error, [404]) ? <NotFoundPage /> : undefined)}
    >
      <IntegrationConnection key={connectionId} />
    </QueryBoundary>
  )
}

/** How often the account is asked again while a job applies a setting of it. */
const APPLYING_REFETCH_MS = 2000

function IntegrationConnection() {
  const { t } = useTranslation()
  const { workspaceId, providerId, connectionId } = connectionRoute.useParams()
  const navigate = connectionRoute.useNavigate()
  const stillHere = useStillHere()
  const [{ data: connection }, { data: catalog }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsGetSuspenseQueryOptions(workspaceId, connectionId, {
        query: {
          // The count of the subscribers changes until the job of their setting ends.
          refetchInterval: (query) =>
            query.state.data?.subscribers?.applying ? APPLYING_REFETCH_MS : false,
        },
      }),
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
    ],
  })
  // The catalog may no longer list the Provider: the account is still looked after here.
  const provider = catalogEntry(catalog, connection.providerId)
  const senders = useUnlistedSenders(workspaceId, provider)
  const queryClient = useQueryClient()
  const servicesOptions = getSiteDataSourcesListQueryOptions(workspaceId)
  useQuery({ ...servicesOptions, enabled: provider === undefined })
  if (connection.providerId !== providerId || connectionSends(connection, { provider, senders })) {
    return <NotFoundPage />
  }
  const service = dataSourceLink(workspaceId, providerId)
  // A service the catalog does not list has a page only while something of it is connected. The
  // services in use were read again after the deletion, before this runs (src/queryClient.ts).
  const leave = () => {
    if (!stillHere()) {
      return
    }
    const inUse = queryClient
      .getQueryData(servicesOptions.queryKey)
      ?.some((summary) => summary.providerId === providerId)
    void navigate(
      provider || inUse ? service : { to: integrationsRoute.to, params: { workspaceId } },
    )
  }
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={connection.name}
      trail={[
        <AnchorLink key="list" to={integrationsRoute.to} params={{ workspaceId }}>
          {t(($) => $.settings.outsideServices.title)}
        </AnchorLink>,
        <AnchorLink key="service" {...service}>
          {provider?.displayName ?? providerId}
        </AnchorLink>,
      ]}
      logo={<DataSourceLogo entry={provider} workspaceId={workspaceId} />}
      renderStatus={() => (
        <>
          <ConnectionStatusIndicator connection={connection} />
          {connection.managed && (
            <Badge variant="light">{t(($) => $.settings.connections.managed)}</Badge>
          )}
        </>
      )}
      renderAdd={(workspace) => (
        <ConnectionAccountSettings
          workspaceId={workspaceId}
          connection={connection}
          entry={provider}
          canManage={can(workspace, 'integrations:manage')}
          onDelete={leave}
        />
      )}
    >
      {(workspace) => (
        <Stack gap="xl">
          <AccountStanding
            standing={connection.standing}
            sendQuotaPermission={provider?.sendQuotaPermission}
          />
          {connection.paused && <PausedNotice connection={connection} provider={provider} />}
          <ConnectionAuthentication connection={connection} entry={provider} />
          <ConnectionBlocks
            workspace={workspace}
            connection={connection}
            provider={provider}
            canManage={can(workspace, 'integrations:manage')}
          />
        </Stack>
      )}
    </SettingsFrame>
  )
}

function PausedNotice({
  connection,
  provider,
}: {
  connection: ConnectionDetails
  provider: SiteProviderCatalogEntry | undefined
}) {
  const { t } = useTranslation()
  return (
    <Alert>
      <Stack gap="xs">
        <Text>{t(($) => $.settings.store.connectionPaused)}</Text>
        {connection.waitingDeliveries > 0 && (
          <Text>
            {t(($) => $.settings.store.waitingDeliveries, { count: connection.waitingDeliveries })}
          </Text>
        )}
        {provider?.adAudiences && <Text>{t(($) => $.settings.connections.pausedAdAudiences)}</Text>}
      </Stack>
    </Alert>
  )
}
