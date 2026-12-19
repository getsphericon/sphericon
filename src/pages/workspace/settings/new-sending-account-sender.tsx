import { Alert, SegmentedControl, Stack } from '@mantine/core'
import { useSessionStorage } from '@mantine/hooks'
import { useQuery, useSuspenseQueries } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import type { ReactElement } from 'react'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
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
  siteIntegrationsGetOptions,
  siteIntegrationsListOptions,
  siteSendingSetupOutcomeOptions,
  siteSendingSetupRepairStatusOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { IntegrationChannel } from '../../../generated/site/types.gen.ts'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/new.tsx'
import { Route as repairRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/repair.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { can } from '../../../utils/permissions.ts'
import { accountSenders, hasDefaultSender } from './accountSenders.ts'
import { SettingsFrame } from './SettingsFrame.tsx'
import { SubmissionRecoveryActions } from './SubmissionRecoveryActions.tsx'

export function NewSendingAccountSenderPage() {
  const params = Route.useParams()
  return <AccountSenderPage {...params} />
}

export function RepairSendingAccountSenderPage() {
  const params = repairRoute.useParams()
  return <AccountSenderPage {...params} repair />
}

function AccountSenderPage({
  workspaceId,
  connectionId,
  repair,
}: {
  workspaceId: string
  connectionId: string
  repair?: boolean
}) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.integrations.loadError)}
      renderError={(error) => (hasErrorStatus(error, [403, 404]) ? <NotFoundPage /> : undefined)}
    >
      <NewSendingAccountSender
        workspaceId={workspaceId}
        connectionId={connectionId}
        repair={repair}
      />
    </QueryBoundary>
  )
}

function NewSendingAccountSender({
  workspaceId,
  connectionId,
  repair,
}: {
  workspaceId: string
  connectionId: string
  repair: boolean | undefined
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
  const [submissionId, setSubmissionId, removeSubmissionId] = useSessionStorage({
    key: `sending-sender-setup:${workspaceId}:${connectionId}`,
    defaultValue: '',
    getInitialValueInEffect: false,
  })
  const [editing, setEditing] = useState(false)
  const recovering = !repair && submissionId !== '' && !editing
  const clearSubmission = () => {
    removeSubmissionId()
    setEditing(false)
  }
  const provider = catalog.find(({ providerId }) => providerId === connection.providerId)
  const tile = provider && sendingProviderTile(provider)
  const typedTaken =
    tile === 'connectedTelegram' && accountSenders(senders, connectionId).length > 0
  // The Channels a sender can be added on: the typed kind's, and the ones the Provider's use schemas
  // add (GenericSenderForm). A repair is of the typed kind's alone.
  const typedChannel = tile && !typedTaken ? CONNECTED_SENDER_CHANNEL[tile] : undefined
  const genericChannels = provider && !repair ? genericSenderChannels(provider) : []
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
      title={
        repair
          ? t(($) => $.settings.sendingProviders.setupRepair)
          : t(($) => $.settings.sendingProviders.addSenderTo, { name: connection.name })
      }
    >
      {(workspace) => {
        const canManage = can(workspace, 'integrations:manage')
        if (canManage && recovering) {
          return (
            <SenderSubmissionRecovery
              workspaceId={workspaceId}
              connectionId={connectionId}
              submissionId={submissionId}
              onResolved={clearSubmission}
              onResume={(startOver) => {
                if (startOver) {
                  clearSubmission()
                }
                setEditing(true)
              }}
            />
          )
        }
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
        const form = (
          <CreateIntegrationForm
            key={connectionId}
            repair={repair}
            workspaceId={workspaceId}
            connection={connection}
            tile={tile}
            provider={provider.displayName}
            smsSendSchema={provider.smsSendSchema}
            hasActive={hasDefaultSender(senders, tile)}
            onBack={toAccount}
            onDone={toAccount}
            submission={{
              start: () => {
                const id = submissionId || crypto.randomUUID()
                setEditing(true)
                setSubmissionId(id)
                return id
              },
              clear: clearSubmission,
              recover: () => setEditing(false),
            }}
          />
        )
        if (repair) {
          return <RepairStatusGate params={params}>{form}</RepairStatusGate>
        }
        return (
          <Stack>
            {picker}
            {form}
          </Stack>
        )
      }}
    </SettingsFrame>
  )
}

function RepairStatusGate({
  params,
  children,
}: {
  params: { workspaceId: string; connectionId: string }
  children: ReactElement
}) {
  const { t } = useTranslation()
  const path = { workspaceId: params.workspaceId, id: params.connectionId }
  const status = useQuery({
    ...siteSendingSetupRepairStatusOptions({ path }),
    refetchOnMount: 'always',
    throwOnError: true,
  })
  if (!status.isFetchedAfterMount || status.isPending) {
    return <BlockSkeleton />
  }
  if (status.data?.required) {
    return children
  }
  return (
    <Stack align="start">
      <Alert>{t(($) => $.settings.sendingProviders.setupRepairNotRequired)}</Alert>
      <ButtonLink to={accountRoute.to} params={params} variant="default">
        {t(($) => $.actions.close)}
      </ButtonLink>
    </Stack>
  )
}

function SenderSubmissionRecovery({
  workspaceId,
  connectionId,
  submissionId,
  onResume,
  onResolved,
}: {
  workspaceId: string
  connectionId: string
  submissionId: string
  onResume: (startOver: boolean) => void
  onResolved: () => void
}) {
  const { t } = useTranslation()
  const recovery = useQuery(
    siteSendingSetupOutcomeOptions({ path: { workspaceId, operation: 'sender', submissionId } }),
  )
  const outcome = recovery.isError ? undefined : recovery.data
  const messages = {
    missing: t(($) => $.settings.sendingProviders.senderSubmission.missing),
    pending: t(($) => $.settings.sendingProviders.senderSubmission.pending),
    retryable: t(($) => $.settings.sendingProviders.senderSubmission.retryable),
    expired: t(($) => $.settings.sendingProviders.senderSubmission.expired),
    connected: t(($) => $.settings.sendingProviders.senderSubmission.connected),
    senderRequired: t(($) => $.settings.sendingProviders.senderSubmission.rejected),
    unconfirmed: t(($) => $.settings.sendingProviders.senderSubmission.unconfirmed),
  }
  const state = outcome?.state
  const senderId =
    outcome?.state === 'connected' && outcome.connectionId === connectionId
      ? outcome.senderId
      : undefined
  const savedSender = useQuery({
    ...siteIntegrationsGetOptions({ path: { workspaceId, id: senderId ?? '' } }),
    enabled: senderId !== undefined,
  })
  let message: string = t(($) => $.settings.sendingProviders.senderSubmission.checking)
  if (recovery.isError) {
    message = t(($) => $.settings.sendingProviders.senderSubmission.failed)
  } else if (state && state !== 'saved' && state !== 'rejected') {
    message = messages[state]
  }
  const eligibleForRetry = state === 'missing' || state === 'retryable' || state === 'unconfirmed'

  return (
    <Stack align="start">
      <Alert>{message}</Alert>
      {savedSender.data && (
        <AnchorLink
          to={senderRoute.to}
          params={{ workspaceId, senderId: savedSender.data.id }}
          onClick={onResolved}
        >
          {savedSender.data.name}
        </AnchorLink>
      )}
      {Object.entries(outcome?.state === 'senderRequired' ? outcome.errors : {}).map(
        ([field, reasons]) => (
          <Alert key={field}>{reasons.join(' ')}</Alert>
        ),
      )}
      <AnchorLink
        to={accountRoute.to}
        params={{ workspaceId, connectionId }}
        onClick={state === 'connected' ? onResolved : undefined}
      >
        {t(($) => $.settings.sendingProviders.senderSubmission.inspect)}
      </AnchorLink>
      <SubmissionRecoveryActions
        checking={recovery.isFetching}
        retry={eligibleForRetry}
        startOver={state === 'senderRequired' || state === 'expired'}
        onCheck={() => void recovery.refetch()}
        onResume={onResume}
      />
    </Stack>
  )
}
