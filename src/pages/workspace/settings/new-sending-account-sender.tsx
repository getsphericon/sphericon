import { Alert, Modal, SegmentedControl, Stack } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import { CreateIntegrationForm } from '../../../components/sending-setup/CreateIntegrationForm.tsx'
import { GenericSenderForm } from '../../../components/sending-setup/GenericSenderForm.tsx'
import {
  genericSenderChannels,
  sendingProviderTile,
} from '../../../components/sending-setup/providerSetup.ts'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsGetOptions,
  siteIntegrationsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { IntegrationChannel } from '../../../generated/site/types.gen.ts'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { accountSenders, addableChannels, hasDefaultSender } from './accountSenders.ts'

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
        siteConnectionsGetOptions({ path: { ...path, id: accountId } }),
        siteConnectionsCatalogOptions({ path }),
        siteIntegrationsListOptions({ path }),
        workspaceOptions(workspaceId),
      ],
    })
  const provider = catalog.find(({ providerId }) => providerId === connection.providerId)
  const channels = provider ? addableChannels(provider, accountSenders(senders, accountId)) : []
  const [picked, setPicked] = useState<IntegrationChannel | undefined>(undefined)
  const channel = channels.find((item) => item === picked) ?? channels[0]
  const channelLabels: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.sendingProviders.messengers),
  }
  const canManage = can(workspace, 'integrations:manage')
  if (!canManage || channel === undefined || provider === undefined || connection.paused) {
    return (
      <Stack align="start">
        <Alert>
          {canManage
            ? t(($) => $.settings.providerCatalog.setupUnavailable)
            : t(($) => $.settings.sendingProviders.connect.forbidden)}
        </Alert>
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
  if (genericSenderChannels(provider).includes(channel)) {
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
  const tile = sendingProviderTile(provider)
  if (tile === undefined) {
    // Only a typed kind has no Channel here but the generic ones, which returned above.
    return null
  }
  return (
    <Stack>
      {picker}
      <CreateIntegrationForm
        key={accountId}
        workspaceId={workspaceId}
        connection={connection}
        tile={tile}
        smsSendSchema={provider.smsSendSchema}
        hasActive={hasDefaultSender(senders, tile)}
        onBack={onClose}
        onDone={onClose}
      />
    </Stack>
  )
}
