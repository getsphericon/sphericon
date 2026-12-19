import { Alert, Stack } from '@mantine/core'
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
import { sendingProviderTile } from '../../../components/sending-setup/providerSetup.ts'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsGetOptions,
  siteIntegrationsGetOptions,
  siteIntegrationsListOptions,
  siteSendingSetupOutcomeOptions,
  siteSendingSetupTelegramRepairStatusOptions,
  siteSendingSetupTwilioRepairStatusOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { IntegrationProvider } from '../../../generated/site/types.gen.ts'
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
  const repairProvider =
    connection.providerId === IntegrationProvider.TWILIO
      ? IntegrationProvider.TWILIO
      : IntegrationProvider.TELEGRAM
  const provider = catalog.find(({ providerId }) => providerId === connection.providerId)
  const tile = provider && sendingProviderTile(provider)
  const unavailable =
    !tile ||
    (repair &&
      connection.providerId !== IntegrationProvider.TWILIO &&
      connection.providerId !== IntegrationProvider.TELEGRAM) ||
    connection.paused ||
    (tile === 'connectedTelegram' && accountSenders(senders, connectionId).length > 0)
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
        if (!canManage || unavailable) {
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
        const form = (
          <CreateIntegrationForm
            key={connectionId}
            repair={repair ? repairProvider : undefined}
            workspaceId={workspaceId}
            connection={connection}
            tile={tile}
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
          return (
            <RepairStatusGate params={params} provider={repairProvider}>
              {form}
            </RepairStatusGate>
          )
        }
        return form
      }}
    </SettingsFrame>
  )
}

function RepairStatusGate({
  params,
  provider,
  children,
}: {
  params: { workspaceId: string; connectionId: string }
  provider: typeof IntegrationProvider.TWILIO | typeof IntegrationProvider.TELEGRAM
  children: ReactElement
}) {
  const { t } = useTranslation()
  const path = { workspaceId: params.workspaceId, id: params.connectionId }
  const status = useQuery({
    ...(provider === IntegrationProvider.TWILIO
      ? siteSendingSetupTwilioRepairStatusOptions({ path })
      : siteSendingSetupTelegramRepairStatusOptions({ path })),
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
