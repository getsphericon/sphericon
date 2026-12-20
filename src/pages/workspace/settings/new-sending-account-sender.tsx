import { Alert, SegmentedControl, Stack } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import { CreateIntegrationForm } from '../../../components/sending-setup/CreateIntegrationForm.tsx'
import { GenericSenderForm } from '../../../components/sending-setup/GenericSenderForm.tsx'
import {
  CONNECTED_SENDER_CHANNEL,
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
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/new.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { can } from '../../../utils/permissions.ts'
import { accountSenders, hasDefaultSender } from './accountSenders.ts'
import { SettingsFrame } from './SettingsFrame.tsx'

export function NewSendingAccountSenderPage() {
  const { workspaceId, connectionId } = Route.useParams()
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.integrations.loadError)}
      renderError={(error) => (hasErrorStatus(error, [403, 404]) ? <NotFoundPage /> : undefined)}
    >
      <NewSendingAccountSender workspaceId={workspaceId} connectionId={connectionId} />
    </QueryBoundary>
  )
}

function NewSendingAccountSender({
  workspaceId,
  connectionId,
}: {
  workspaceId: string
  connectionId: string
}) {
  const params = { workspaceId, connectionId }
  const { t } = useTranslation()
  const navigate = useNavigate()
  const path = { workspaceId }
  const [{ data: connection }, { data: catalog }, { data: senders }] = useSuspenseQueries({
    queries: [
      siteConnectionsGetOptions({ path: { ...path, id: connectionId } }),
      siteConnectionsCatalogOptions({ path }),
      siteIntegrationsListOptions({ path }),
    ],
  })
  const provider = catalog.find(({ providerId }) => providerId === connection.providerId)
  const tile = provider && sendingProviderTile(provider)
  const typedTaken =
    tile === 'connectedTelegram' && accountSenders(senders, connectionId).length > 0
  // The Channels a sender can be added on: the typed kind's, and the ones the Provider's use schemas
  // add (GenericSenderForm).
  const typedChannel = tile && !typedTaken ? CONNECTED_SENDER_CHANNEL[tile] : undefined
  const genericChannels = provider ? genericSenderChannels(provider) : []
  const channels = [...(typedChannel ? [typedChannel] : []), ...genericChannels]
  const [picked, setPicked] = useState<IntegrationChannel | undefined>(undefined)
  const channel = channels.find((item) => item === picked) ?? channels[0]
  const channelLabels: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.sendingProviders.messengers),
  }
  const toAccount = () => void navigate({ to: accountRoute.to, params })

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.sendingProviders.addSenderTo, { name: connection.name })}
    >
      {(workspace) => {
        const canManage = can(workspace, 'integrations:manage')
        if (!canManage || channel === undefined || provider === undefined || connection.paused) {
          return (
            <Stack align="start">
              <Alert>
                {canManage
                  ? t(($) => $.settings.providerCatalog.setupUnavailable)
                  : t(($) => $.settings.sendingProviders.connect.forbidden)}
              </Alert>
              <ButtonLink to={accountRoute.to} params={params} variant="default">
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
        if (genericChannels.includes(channel)) {
          return (
            <Stack>
              {picker}
              <GenericSenderForm
                key={channel}
                workspaceId={workspaceId}
                connection={connection}
                provider={provider}
                channel={channel}
                onBack={toAccount}
                onDone={toAccount}
              />
            </Stack>
          )
        }
        if (tile === undefined) {
          // Only a typed kind has no Channel here but the generic ones, which returned above.
          return null
        }
        return (
          <Stack>
            {picker}
            <CreateIntegrationForm
              key={connectionId}
              workspaceId={workspaceId}
              connection={connection}
              tile={tile}
              smsSendSchema={provider.smsSendSchema}
              hasActive={hasDefaultSender(senders, tile)}
              onBack={toAccount}
              onDone={toAccount}
            />
          </Stack>
        )
      }}
    </SettingsFrame>
  )
}
