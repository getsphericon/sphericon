import { Alert, Modal, SegmentedControl, Stack } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import { GenericSenderForm } from '../../../components/sending-setup/GenericSenderForm.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type { IntegrationChannel } from '../../../generated/site-orval/models.ts'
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
import { accountSenders, addableChannels } from './accountSenders.ts'
import { ConnectionCheckReport } from './ConnectionCheckReport.tsx'
import { useAccountAccess } from './useAccountAccess.ts'

// Add sender: a modal over the account's page, at an address of its own (ADR 0319). Saving or
// closing goes back to the account.
export function NewSenderModal() {
  const { t } = useTranslation()
  const { workspaceId, providerId, accountId } = Route.useParams()
  const navigate = Route.useNavigate()
  const toAccount = () =>
    void navigate({ to: accountRoute.to, params: { workspaceId, providerId, accountId } })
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
  const path = { workspaceId }
  const [{ data: connection }, { data: catalog }, { data: senders }, { data: workspace }] =
    useSuspenseQueries({
      queries: [
        getSiteConnectionsGetSuspenseQueryOptions(
          { ...path, connectionId: accountId }.workspaceId,
          accountId,
        ),
        getSiteConnectionsCatalogSuspenseQueryOptions(path.workspaceId),
        getSiteIntegrationsListSuspenseQueryOptions(path.workspaceId),
        workspaceOptions(workspaceId),
      ],
    })
  const provider = catalogEntry(catalog, connection.providerId)
  const canManage = can(workspace, 'integrations:manage')
  const rows = accountSenders(senders, accountId)
  const { report, checking } = useAccountAccess({
    connection,
    workspaceId,
    canCheck: canManage,
    bot: rows.find((sender) => sender.channel === 'telegram' && sender.enabled),
  })
  const advertised = provider ? addableChannels(provider, rows) : []
  const channels = provider ? addableChannels(provider, rows, report) : []
  const [picked, setPicked] = useState<IntegrationChannel | undefined>(undefined)
  const channel = channels.find((item) => item === picked) ?? channels[0]
  const channelLabels: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.sendingProviders.messengers),
  }
  if (checking && !report) {
    return <BlockSkeleton />
  }
  if (!canManage || channel === undefined || provider === undefined || connection.paused) {
    return (
      <Stack align="start">
        {advertised.length > 0 && channels.length === 0 && report ? (
          <ConnectionCheckReport report={report} />
        ) : (
          <Alert>
            {canManage
              ? t(($) => $.settings.providerCatalog.setupUnavailable)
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
        onBack={onClose}
        onDone={onClose}
      />
    </Stack>
  )
}
