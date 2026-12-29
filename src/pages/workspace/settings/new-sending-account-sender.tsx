import { Alert, DataList, SegmentedControl, Stack, Modal } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import { GenericSenderForm } from '../../../components/sending-setup/GenericSenderForm.tsx'
import { useSenderChannelTitles } from '../../../components/sending-setup/useChannelLabels.ts'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type {
  ConnectionSenderBlocker,
  IntegrationChannel,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetSuspenseQueryOptions,
  getSiteConnectionsCatalogSuspenseQueryOptions,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { catalogEntry } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { accountSenders, offeredSenderChannels } from './accountSenders.ts'
import { ConnectionCheckReport } from './connection/ConnectionCheckReport.tsx'
import { useAccountAccess } from './connection/useAccountAccess.ts'

// Add sender: a modal over the account's page, at an address of its own (ADR 0319). Saving or
// closing goes back to the account.
export function NewSenderModal() {
  const { t } = useTranslation()
  const { workspaceId, providerId, accountId } = Route.useParams()
  const navigate = Route.useNavigate()
  // Past the form's leave guard: the modal has asked (ADR 0372).
  const toAccount = () =>
    void navigate({
      to: accountRoute.to,
      params: { workspaceId, providerId, accountId },
      ignoreBlocker: true,
    })
  return (
    <Modal
      opened
      onClose={toAccount}
      size="lg"
      title={t(($) => $.settings.sendingProviders.addSender)}
    >
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.integrations.loadError)}
        renderError={(error) => (hasErrorStatus(error, [403, 404]) ? <NotFoundPage /> : undefined)}
      >
        <NewSender workspaceId={workspaceId} accountId={accountId} onClose={toAccount} />
      </QueryBoundary>
    </Modal>
  )
}

function NewSender({
  workspaceId,
  accountId,
  onClose,
}: {
  workspaceId: string
  accountId: string
  onClose: () => void
}) {
  const { t } = useTranslation()
  const channelLabels = useSenderChannelTitles()
  const [{ data: connection }, { data: catalog }, { data: senders }, { data: workspace }] =
    useSuspenseQueries({
      queries: [
        getSiteConnectionsGetSuspenseQueryOptions(workspaceId, accountId),
        getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
        getSiteIntegrationsListSuspenseQueryOptions(workspaceId),
        workspaceOptions(workspaceId),
      ],
    })
  const provider = catalogEntry(catalog, connection.providerId)
  const canManage = can(workspace, 'integrations:manage')
  const rows = accountSenders(senders, accountId)
  const { report, checking } = useAccountAccess({
    connection,
    workspaceId,
    canCheck: canManage && connection.canCheck,
    senders: rows,
  })
  const channels = offeredSenderChannels(connection, report)
  const blockedWords: Record<ConnectionSenderBlocker, string> = {
    paused: t(($) => $.settings.sendingProviders.account.senderBlocked.paused),
    hasSender: t(($) => $.settings.sendingProviders.account.senderBlocked.hasSender),
    providerUnavailable: t(
      ($) => $.settings.sendingProviders.account.senderBlocked.providerUnavailable,
    ),
  }
  const [picked, setPicked] = useState<IntegrationChannel | undefined>(undefined)
  const channel = channels.find((item) => item === picked) ?? channels[0]
  // A reason of the server's is known without waiting for the check.
  const blockedBy = connection.senderBlockedBy
  if (canManage && blockedBy === null && checking && !report) {
    return <BlockSkeleton />
  }
  if (!canManage || channel === undefined || provider === undefined) {
    // The server offers Channels and the check took each one away: its findings are the reason.
    const takenByCheck = connection.senderChannels.length > 0 && channels.length === 0
    return (
      <Stack align="start">
        {canManage && takenByCheck && report ? (
          <DataList aria-live="polite">
            <ConnectionCheckReport report={report} source={provider?.dataSource} />
          </DataList>
        ) : (
          <Alert>
            {canManage
              ? blockedWords[blockedBy ?? 'providerUnavailable']
              : t(($) => $.settings.sendingProviders.connect.forbidden)}
          </Alert>
        )}
        <ButtonLink
          to={accountRoute.to}
          params={{ workspaceId, providerId: connection.providerId, accountId }}
          variant="default"
        >
          {t(($) => $.actions.close)}
        </ButtonLink>
      </Stack>
    )
  }
  const picker = channels.length > 1 && (
    <SegmentedControl
      data={channels.map((value) => ({ value, label: channelLabels[value] }))}
      value={channel}
      onChange={(value) => setPicked(channels.find((item) => item === value))}
    />
  )
  return (
    <Stack>
      {picker}
      <GenericSenderForm
        key={channel}
        workspaceId={workspaceId}
        connection={connection}
        provider={provider}
        channel={channel}
        onClose={onClose}
      />
    </Stack>
  )
}
