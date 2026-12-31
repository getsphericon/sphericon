import { Badge, Stack } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import {
  ProviderAbout,
  SendingProviderLogo,
} from '../../../components/sending-setup/ProviderHeader.tsx'
import { SenderSetupSections } from '../../../components/sending-setup/SenderSetupSections.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import type {
  ConnectionDetails,
  SiteIntegrationResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetSuspenseQueryOptions,
  getSiteConnectionsCatalogSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { useStillHere } from '../../../hooks/useStillHere.ts'
import { Route as sendingProvidersRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as providerRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { catalogEntry } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { accountSenders } from './accountSenders.ts'
import { AccountStanding } from './connection/AccountStanding.tsx'
import { ConnectionActions } from './connection/ConnectionActions.tsx'
import { ConnectionStatusIndicator } from './connection/ConnectionStatusIndicator.tsx'
import { useAccountAccess } from './connection/useAccountAccess.ts'
import { ConnectionLimit } from './ConnectionLimit.tsx'
import { SendingAccountAccess } from './SendingAccountAccess.tsx'
import type { SendingAccountSectionProps } from './SendingAccountSection.tsx'
import { SendingAccountSenders } from './SendingAccountSenders.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

type AccountPage = Pick<SendingAccountSectionProps, 'workspace'> & {
  connection: ConnectionDetails
  senders: SiteIntegrationResource[]
}

// An account's page, edited in place, with its senders as modals over it (ADR 0319).
function SendingAccount() {
  const { workspaceId, providerId, accountId } = Route.useParams()
  const navigate = Route.useNavigate()
  const stillHere = useStillHere()
  const { t } = useTranslation()
  const [{ data: connection }, { data: catalog }, { data: senders }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsGetSuspenseQueryOptions(workspaceId, accountId),
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
      getSiteIntegrationsListSuspenseQueryOptions(workspaceId),
    ],
  })
  const provider = catalogEntry(catalog, connection.providerId)
  const ownSenders = accountSenders(senders, connection.id)
  return (
    <>
      <SettingsFrame
        workspaceId={workspaceId}
        title={connection.name}
        trail={[
          <AnchorLink key="list" to={sendingProvidersRoute.to} params={{ workspaceId }}>
            {t(($) => $.settings.sendingProviders.title)}
          </AnchorLink>,
          <AnchorLink key="provider" to={providerRoute.to} params={{ workspaceId, providerId }}>
            {provider?.displayName ?? providerId}
          </AnchorLink>,
        ]}
        logo={provider && <SendingProviderLogo provider={provider} workspaceId={workspaceId} />}
        renderStatus={() => (
          <>
            <ConnectionStatusIndicator connection={connection} />
            {connection.managed && (
              <Badge variant="light">{t(($) => $.settings.connections.managed)}</Badge>
            )}
          </>
        )}
        renderAdd={(workspace) => (
          <ConnectionActions
            workspaceId={workspaceId}
            connection={connection}
            senders={ownSenders}
            canManage={can(workspace, 'integrations:manage')}
            canCheck={connection.canCheck}
            accessOnPage
            menuLabel={t(($) => $.settings.sendingProviders.account.actions)}
            onDelete={() => {
              if (stillHere()) {
                void navigate({ to: providerRoute.to, params: { workspaceId, providerId } })
              }
            }}
          />
        )}
      >
        {(workspace) => (
          <AccountSections
            workspace={workspace}
            connection={connection}
            provider={provider}
            senders={ownSenders}
          />
        )}
      </SettingsFrame>
      <Outlet />
    </>
  )
}

// The sections under the header, each a component over the account (SendingAccountSectionProps): a
// new part of the setup adds one here.
function AccountSections({
  workspace,
  connection,
  provider,
  senders,
}: AccountPage & Pick<SendingAccountSectionProps, 'provider'>) {
  const { t } = useTranslation()
  const canManage = can(workspace, 'integrations:manage')
  const section = { workspace, connection, provider, canManage }
  const access = useAccountAccess({
    connection,
    workspaceId: workspace.id,
    canCheck: canManage && connection.canCheck,
    senders,
  })
  return (
    <Stack gap="lg">
      <AccountStanding
        standing={connection.standing}
        sendQuotaPermission={provider?.sendQuotaPermission}
      />
      <ConnectionLimit workspaceId={workspace.id} connection={connection} canManage={canManage} />
      {provider && <ProviderAbout provider={provider} />}
      <SendingAccountAccess {...section} access={access} />
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.integrations.loadError)}
      >
        <SenderSetupSections
          workspace={workspace}
          senders={senders}
          steps={provider?.setupSteps ?? []}
        />
      </QueryBoundary>
      <SendingAccountSenders {...section} access={access} senders={senders} />
    </Stack>
  )
}

export function SendingAccountPage() {
  const { accountId } = Route.useParams()
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<TableSkeleton />}
      errorTitle={t(($) => $.settings.integrations.loadError)}
      renderError={(error) => (hasErrorStatus(error, [404]) ? <NotFoundPage /> : undefined)}
    >
      <SendingAccount key={accountId} />
    </QueryBoundary>
  )
}
