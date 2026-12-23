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
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import type { StatusType } from '../../../components/StatusIndicator.tsx'
import type {
  ConnectionDetails,
  SiteIntegrationResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetSuspenseQueryOptions,
  getSiteConnectionsCatalogSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { Route as sendingProvidersRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as providerRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { catalogEntry } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { accountSenders } from './accountSenders.ts'
import { AccountStanding } from './AccountStanding.tsx'
import { ConnectionActions } from './ConnectionActions.tsx'
import { ConnectionLimit } from './ConnectionLimit.tsx'
import { SendingAccountAccess } from './SendingAccountAccess.tsx'
import type { SendingAccountSectionProps } from './SendingAccountSection.tsx'
import { SendingAccountSenders } from './SendingAccountSenders.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { useAccountAccess } from './useAccountAccess.ts'
import type { AccountAccess } from './useAccountAccess.ts'

type AccountPage = Pick<SendingAccountSectionProps, 'workspace'> & {
  connection: ConnectionDetails
  senders: SiteIntegrationResource[]
}

// The page's access check. The header's status and the sections under it both read it: one query, so
// one check.
function usePageAccess({ workspace, connection, senders }: AccountPage) {
  return useAccountAccess({
    connection,
    workspaceId: workspace.id,
    canCheck: can(workspace, 'integrations:manage'),
    bot: senders.find((sender) => sender.channel === 'telegram' && sender.enabled),
  })
}

// The account's one status, with why in a popover (docs/standards/ui.md, "Status and its details"):
// paused wins, since nothing sends through it then, and otherwise what the access check says.
function AccountStatus(page: AccountPage) {
  const { t } = useTranslation()
  const access = usePageAccess(page)
  const { state, checking } = access
  const { paused, needsAttention, standing } = page.connection
  const refused = standing.refusedAt !== null
  if (paused) {
    return (
      <StatusIndicator
        type="stopped"
        details={[t(($) => $.settings.sendingProviders.account.pausedDetails)]}
      >
        {t(($) => $.settings.connections.paused)}
      </StatusIndicator>
    )
  }
  if (checking && access.report === undefined) {
    return (
      <StatusIndicator type="inProgress">
        {t(($) => $.settings.sendingProviders.account.checking)}
      </StatusIndicator>
    )
  }
  const statuses: Record<
    AccountAccess['state'],
    { type: StatusType; label: string; details: string | undefined }
  > = {
    // The server decides what needs attention (ADR 0305): a working access is green only without it.
    working: needsAttention
      ? {
          type: 'warning',
          label: t(($) => $.settings.sendingProviders.account.needsAttention),
          details: t(($) => $.settings.sendingProviders.account.needsAttentionDetails),
        }
      : {
          type: 'success',
          label: t(($) => $.settings.sendingProviders.account.accessWorks),
          details: undefined,
        },
    refused: {
      type: 'error',
      label: t(($) => $.settings.sendingProviders.account.accessRefused),
      details: t(($) => $.settings.sendingProviders.account.accessRefusedStored),
    },
    unconfirmed: {
      type: 'warning',
      label: t(($) => $.settings.sendingProviders.account.accessUnconfirmed),
      details: t(($) => $.settings.sendingProviders.account.accessUnconfirmedHint),
    },
    unchecked: refused
      ? {
          type: 'error',
          label: t(($) => $.settings.sendingProviders.authorizationRefused),
          details: t(($) => $.settings.sendingProviders.account.accessRefusedStored),
        }
      : {
          type: 'info',
          label: t(($) => $.settings.sendingProviders.authorizationConfigured),
          details: t(($) => $.settings.sendingProviders.account.accessConfigured),
        },
  }
  const status = statuses[state]
  return (
    <StatusIndicator type={status.type} details={[status.details]}>
      {status.label}
    </StatusIndicator>
  )
}

// An account's page, edited in place, with its senders as modals over it (ADR 0319).
function SendingAccount() {
  const { workspaceId, providerId, accountId } = Route.useParams()
  const navigate = Route.useNavigate()
  const { t } = useTranslation()
  const path = { workspaceId }
  const [{ data: connection }, { data: catalog }, { data: senders }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsGetSuspenseQueryOptions(
        { ...path, connectionId: accountId }.workspaceId,
        accountId,
      ),
      getSiteConnectionsCatalogSuspenseQueryOptions(path.workspaceId),
      getSiteIntegrationsListSuspenseQueryOptions(path.workspaceId),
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
        renderStatus={(workspace) => (
          <>
            <AccountStatus workspace={workspace} connection={connection} senders={ownSenders} />
            {connection.managed && (
              <Badge variant="light">{t(($) => $.settings.connections.managed)}</Badge>
            )}
          </>
        )}
        renderAdd={(workspace) => (
          <ConnectionActions
            workspaceId={workspaceId}
            connection={connection}
            canManage={can(workspace, 'integrations:manage')}
            accessOnPage
            menuLabel={t(($) => $.settings.sendingProviders.account.actions)}
            onDelete={() =>
              void navigate({ to: providerRoute.to, params: { workspaceId, providerId } })
            }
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
  const access = usePageAccess({ workspace, connection, senders })
  return (
    <Stack gap="lg">
      <AccountStanding standing={connection.standing} />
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
      <SendingAccountSenders {...section} access={access} />
    </Stack>
  )
}

export function SendingAccountPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<TableSkeleton />}
      errorTitle={t(($) => $.settings.integrations.loadError)}
      renderError={(error) => (hasErrorStatus(error, [404]) ? <NotFoundPage /> : undefined)}
    >
      <SendingAccount />
    </QueryBoundary>
  )
}
