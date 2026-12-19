import { Alert, Badge, Stack, Text } from '@mantine/core'
import { useQuery, useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DetailsBadge } from '../../../components/DetailsBadge.tsx'
import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import {
  ProviderAbout,
  SendingProviderLogo,
} from '../../../components/sending-setup/ProviderHeader.tsx'
import { SenderSetupSections } from '../../../components/sending-setup/SenderSetupSections.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import { StatusLine } from '../../../components/StatusLine.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsGetOptions,
  siteIntegrationsListOptions,
  siteSendingSetupRepairStatusOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { Route as repairRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/repair.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { can } from '../../../utils/permissions.ts'
import { accountSenders } from './accountSenders.ts'
import { ConnectionActions } from './ConnectionActions.tsx'
import { SendingAccountAccess } from './SendingAccountAccess.tsx'
import type { SendingAccountSectionProps } from './SendingAccountSection.tsx'
import { SendingAccountSenders } from './SendingAccountSenders.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { SingleSenderSettings } from './SingleSenderSettings.tsx'
import { useAccountAccess } from './useAccountAccess.ts'
import type { AccountAccess } from './useAccountAccess.ts'

// The account's one status: paused wins, since nothing sends through it then, and otherwise what the
// access check says.
function AccountStatus({
  access,
  paused,
  refused,
}: {
  access: AccountAccess
  paused: boolean
  refused: boolean
}) {
  const { t } = useTranslation()
  const { state, report, checking } = access
  if (paused) {
    return (
      <Badge variant="light" color="yellow">
        {t(($) => $.settings.connections.paused)}
      </Badge>
    )
  }
  // Only the first check has no status to keep; a check again keeps the last one on screen.
  if (checking && !report) {
    return (
      <Badge variant="light" color="gray">
        {t(($) => $.settings.sendingProviders.account.checking)}
      </Badge>
    )
  }
  const statuses = {
    working: { color: 'green', label: t(($) => $.settings.sendingProviders.account.accessWorks) },
    refused: { color: 'red', label: t(($) => $.settings.sendingProviders.account.accessRefused) },
    unconfirmed: {
      color: 'yellow',
      label: t(($) => $.settings.sendingProviders.account.accessUnconfirmed),
    },
    unchecked: refused
      ? { color: 'red', label: t(($) => $.settings.sendingProviders.authorizationRefused) }
      : { color: 'gray', label: t(($) => $.settings.sendingProviders.authorizationConfigured) },
  }
  return (
    <DetailsBadge
      variant="light"
      color={statuses[state].color}
      details={
        state === 'unconfirmed'
          ? [t(($) => $.settings.sendingProviders.account.accessUnconfirmedHint)]
          : []
      }
    >
      {statuses[state].label}
    </DetailsBadge>
  )
}

function SendingAccount() {
  const { workspaceId, connectionId } = Route.useParams()
  const navigate = Route.useNavigate()
  const { t } = useTranslation()
  const kind = useResourceKind('sendingProvider')
  const path = { workspaceId }
  const [{ data: connection }, { data: catalog }, { data: senders }] = useSuspenseQueries({
    queries: [
      siteConnectionsGetOptions({ path: { ...path, id: connectionId } }),
      siteConnectionsCatalogOptions({ path }),
      siteIntegrationsListOptions({ path }),
    ],
  })
  const provider = catalog.find((entry) => entry.providerId === connection.providerId)
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={connection.name}
      kind={kind}
      logo={provider && <SendingProviderLogo provider={provider} workspaceId={workspaceId} />}
      renderAdd={(workspace) => (
        <ConnectionActions
          workspaceId={workspaceId}
          connection={connection}
          canManage={can(workspace, 'integrations:manage')}
          accessOnPage
          menuLabel={t(($) => $.settings.sendingProviders.account.actions)}
          onDelete={() => void navigate({ to: listRoute.to, params: path })}
        />
      )}
    >
      {(workspace) => (
        <AccountSections
          workspace={workspace}
          connection={connection}
          provider={provider}
          senders={accountSenders(senders, connection.id)}
        />
      )}
    </SettingsFrame>
  )
}

// The sections under the header, each a component over the account (SendingAccountSectionProps): a
// new part of the setup adds one here.
export function AccountSections({
  workspace,
  connection,
  provider,
  senders,
  onAddSender,
  onOpenSender,
}: Omit<SendingAccountSectionProps, 'canManage'> & {
  senders: SiteIntegrationResource[]
  // PROTOTYPE: add and open a sender in the prototype's modals.
  onAddSender?: () => void
  onOpenSender?: (record: SiteIntegrationResource) => void
}) {
  const { t } = useTranslation()
  const canManage = can(workspace, 'integrations:manage')
  const section = { workspace, connection, provider, canManage }
  const bots = senders.flatMap((sender) =>
    sender.config.kind === 'connectedTelegram'
      ? [{ sender, username: sender.config.username }]
      : [],
  )
  const active = bots.find(({ sender }) => sender.enabled)?.sender
  const access = useAccountAccess({
    connection,
    workspaceId: workspace.id,
    canCheck: canManage,
    bot: active,
  })
  const hookState = access.report?.features.find(
    ({ capability }) => capability === 'telegramBot',
  )?.hookState
  const refused = senders.some((record) => record.authorizationRefused)
  return (
    <Stack gap="xl">
      <StatusLine
        status={<AccountStatus access={access} paused={connection.paused} refused={refused} />}
      >
        {bots.length > 0 ? (
          bots.map(({ sender, username }) => (
            <Text key={sender.id} size="sm">
              {`@${username}`}
            </Text>
          ))
        ) : (
          <Text size="sm">
            {t(($) => $.settings.sendingProviders.account.usedBy, { count: senders.length })}
          </Text>
        )}
        {connection.managed && <Text size="sm">{t(($) => $.settings.connections.managed)}</Text>}
      </StatusLine>
      {provider && <ProviderAbout workspaceId={workspace.id} provider={provider} />}
      <SendingAccountAccess {...section} access={access} refused={refused} />
      {canManage && !connection.paused && (
        <QueryBoundary fallback={null} errorTitle={t(($) => $.settings.integrations.loadError)}>
          <SenderRepairLink
            workspaceId={workspace.id}
            connectionId={connection.id}
            provider={provider?.displayName ?? connection.providerId}
          />
        </QueryBoundary>
      )}
      {bots.length > 0 ? (
        bots.map(({ sender }) => (
          <SingleSenderSettings
            hookState={sender.enabled && !access.checking ? hookState : undefined}
            key={sender.id}
            workspaceId={workspace.id}
            sender={sender}
            canManage={canManage}
          />
        ))
      ) : (
        <>
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.settings.integrations.loadError)}
          >
            <SenderSetupSections workspace={workspace} senders={senders} />
          </QueryBoundary>
          <SendingAccountSenders {...section} onAdd={onAddSender} onOpen={onOpenSender} />
        </>
      )}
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

function SenderRepairLink({
  workspaceId,
  connectionId,
  provider,
}: {
  workspaceId: string
  connectionId: string
  provider: string
}) {
  const { t } = useTranslation()
  const path = { workspaceId, id: connectionId }
  const status = useQuery({
    ...siteSendingSetupRepairStatusOptions({ path }),
    throwOnError: true,
  })
  if (!status.data?.required) {
    return null
  }
  return (
    <Alert title={t(($) => $.settings.sendingProviders.senderSetupRepair.title)}>
      <ButtonLink to={repairRoute.to} params={{ workspaceId, connectionId }}>
        {t(($) => $.settings.sendingProviders.senderSetupRepair.action, { provider })}
      </ButtonLink>
    </Alert>
  )
}
