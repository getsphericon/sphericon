import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { useSessionStorage } from '@mantine/hooks'
import { useQuery, useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import {
  ConnectAccountForm,
  ConnectProviderForm,
} from '../../../components/sending-setup/ConnectProviderForm.tsx'
import {
  ProviderAbout,
  SendingProviderLogo,
} from '../../../components/sending-setup/ProviderHeader.tsx'
import { sendingProviderTile } from '../../../components/sending-setup/providerSetup.ts'
import type { ConnectTile } from '../../../components/sending-setup/providerSetup.ts'
import { useUnsupportedMessage } from '../../../components/sending-setup/UnsupportedMessage.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteIntegrationsGetOptions,
  siteIntegrationsListOptions,
  siteSendingSetupOutcomeOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionResource,
  SendingSetupOutcome,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'
import { Route as providersRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route as senderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/new.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/connect/$providerId.tsx'
import { can } from '../../../utils/permissions.ts'
import { hasDefaultSender } from './accountSenders.ts'
import { SettingsFrame } from './SettingsFrame.tsx'
import { SubmissionRecoveryActions } from './SubmissionRecoveryActions.tsx'

// Connect a new account or choose a saved account for a sender (ADR 0299).
export function ConnectSendingProviderPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.providerCatalog.loadError)}
    >
      <ConnectSendingProvider />
    </QueryBoundary>
  )
}

function ConnectSendingProvider() {
  const { workspaceId, providerId } = Route.useParams()
  const { t } = useTranslation()
  const unsupportedMessage = useUnsupportedMessage()
  const kind = useResourceKind('sendingProvider')
  const path = { workspaceId }
  const [{ data: catalog }] = useSuspenseQueries({
    queries: [siteConnectionsCatalogOptions({ path })],
  })
  const provider = catalog.find((entry) => entry.providerId === providerId)
  const tile = provider && sendingProviderTile(provider)
  if (!provider) {
    return <NotFoundPage />
  }
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={
        tile === 'connectedTelegram'
          ? t(($) => $.settings.connections.addTelegram)
          : provider.displayName
      }
      kind={kind}
      logo={<SendingProviderLogo provider={provider} workspaceId={workspaceId} />}
    >
      {(workspace) => {
        let setup
        if (provider.setup === 'upgradeRequired') {
          setup = <Alert>{t(($) => $.settings.providerCatalog.upgradeRequired)}</Alert>
        } else if (!tile) {
          const message =
            provider.setup === 'unsupportedProvider'
              ? unsupportedMessage(provider.unsupported, 'long')
              : t(($) => $.settings.providerCatalog.setupUnavailable)
          setup = <Alert>{message}</Alert>
        } else if (can(workspace, 'integrations:manage')) {
          setup = (
            <ProviderSetup
              key={providerId}
              workspaceId={workspaceId}
              provider={provider}
              tile={tile}
            />
          )
        } else {
          setup = <Alert>{t(($) => $.settings.sendingProviders.connect.forbidden)}</Alert>
        }
        return (
          <Stack>
            <ProviderAbout workspaceId={workspaceId} provider={provider} />
            {setup}
          </Stack>
        )
      }}
    </SettingsFrame>
  )
}

function ProviderSetup({
  workspaceId,
  provider,
  tile,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
  tile: ConnectTile
}) {
  const { providerId } = provider
  const { t } = useTranslation()
  const navigate = Route.useNavigate()
  const path = { workspaceId }
  const [connectionList, { data: senders }] = useSuspenseQueries({
    queries: [siteConnectionsListOptions({ path }), siteIntegrationsListOptions({ path })],
  })
  const { data: connections } = connectionList
  const [newAccount, setNewAccount] = useState(false)
  const operation = provider.senderSetupMode === 'afterAccount' ? 'account' : 'knownSender'
  const [submissionId, setSubmissionId, removeSubmissionId] = useSessionStorage({
    key: `sending-${operation}-setup:${workspaceId}:${providerId}`,
    defaultValue: '',
    getInitialValueInEffect: false,
  })
  const [editingSubmission, setEditingSubmission] = useState(false)
  const [submittedOutcome, setSubmittedOutcome] = useState<SendingSetupOutcome>()
  const recovering = submissionId !== '' && !editingSubmission
  const recoveryOptions = siteSendingSetupOutcomeOptions({
    path: { workspaceId, operation, submissionId },
  })
  const recovery = useQuery({
    ...recoveryOptions,
    enabled: recovering && submittedOutcome === undefined,
  })
  const clearSubmission = () => {
    setSubmittedOutcome(undefined)
    removeSubmissionId()
    setEditingSubmission(false)
  }
  const toNewSender = (connectionId: string) =>
    void navigate({
      to: newSenderRoute.to,
      params: { workspaceId, providerId, accountId: connectionId },
    })
  const accountSubmission = {
    start: () => {
      const id = submissionId || crypto.randomUUID()
      setSubmittedOutcome(undefined)
      setEditingSubmission(true)
      setSubmissionId(id)
      return id
    },
    clear: clearSubmission,
    recover: () => setEditingSubmission(false),
  }
  const accounts = connections.filter(
    (record) => record.providerId === providerId && !record.paused,
  )
  const toAccount = (connectionId: string) =>
    void navigate({
      to: accountRoute.to,
      params: { workspaceId, providerId, accountId: connectionId },
    })

  const recoveryFailed = submittedOutcome === undefined && recovery.isError
  const savedOutcome = recoveryFailed ? undefined : (submittedOutcome ?? recovery.data)
  const resume = (startOver: boolean) => {
    setNewAccount(true)
    if (startOver) {
      clearSubmission()
    } else {
      setEditingSubmission(true)
    }
  }
  const check = () => {
    setSubmittedOutcome(undefined)
    void recovery.refetch()
  }
  if (recovering && operation === 'knownSender') {
    return (
      <KnownSenderRecovery
        workspaceId={workspaceId}
        providerId={providerId}
        outcome={savedOutcome}
        failed={recoveryFailed}
        loading={recovery.isFetching}
        onCheck={check}
        onResume={resume}
        onResolved={clearSubmission}
      />
    )
  }
  if (recovering) {
    return (
      <AccountSubmissionRecovery
        workspaceId={workspaceId}
        accounts={accounts}
        outcome={savedOutcome}
        failed={recoveryFailed}
        loading={recovery.isFetching}
        onCheck={() => {
          check()
          void connectionList.refetch()
        }}
        onContinue={(id) => {
          toNewSender(id)
          clearSubmission()
        }}
        onResume={resume}
      />
    )
  }

  const bot = tile === 'connectedTelegram'
  if (!bot && accounts.length > 0 && !newAccount) {
    return (
      <Stack align="start">
        <Text>{t(($) => $.settings.sendingProviders.chooseAccount)}</Text>
        {accounts.map((record) => (
          <ButtonLink
            key={record.id}
            variant="default"
            to={newSenderRoute.to}
            params={{ workspaceId, providerId, accountId: record.id }}
          >
            {record.name}
          </ButtonLink>
        ))}
        <Button onClick={() => setNewAccount(true)}>
          {t(($) => $.settings.sendingProviders.connectAccount)}
        </Button>
      </Stack>
    )
  }

  if (provider.senderSetupMode === 'afterAccount') {
    return (
      <ConnectAccountForm
        workspaceId={workspaceId}
        provider={provider}
        accountNames={connections.map(({ name }) => name)}
        onBack={accounts.length > 0 ? () => setNewAccount(false) : undefined}
        onSaved={toNewSender}
        accountSubmission={accountSubmission}
      />
    )
  }

  const bots = bot
    ? senders.flatMap(({ id, config }) =>
        config.kind === 'connectedTelegram' ? [{ id, config }] : [],
      )
    : []
  return (
    <Stack>
      {bots.length > 0 && (
        <Group gap="xs">
          <Text size="sm">{t(($) => $.settings.sendingProviders.connect.bots)}</Text>
          {bots.map(({ id, config }) => (
            <AnchorLink
              key={id}
              to={senderRoute.to}
              params={{ workspaceId, providerId, accountId: config.connectionId, senderId: id }}
            >
              {`@${config.username}`}
            </AnchorLink>
          ))}
        </Group>
      )}
      <ConnectProviderForm
        workspaceId={workspaceId}
        provider={provider}
        tile={tile}
        savedAccountName={
          connections.find(({ id }) => id === savedConnectionId(savedOutcome))?.name
        }
        accountNames={connections.map(({ name }) => name)}
        hasActive={hasDefaultSender(senders, tile)}
        onBack={!bot && accounts.length > 0 ? () => setNewAccount(false) : undefined}
        submission={accountSubmission}
        onSaved={(outcome) => {
          if (outcome.state === 'connected') {
            toAccount(outcome.connectionId)
            clearSubmission()
            return
          }
          setSubmittedOutcome(outcome)
          accountSubmission.recover()
        }}
      />
    </Stack>
  )
}

function AccountSubmissionRecovery({
  workspaceId,
  accounts,
  outcome,
  failed,
  loading,
  onCheck,
  onContinue,
  onResume,
}: {
  workspaceId: string
  accounts: readonly ConnectionResource[]
  outcome: SendingSetupOutcome | undefined
  failed: boolean
  loading: boolean
  onCheck: () => void
  onContinue: (id: string) => void
  onResume: (startOver: boolean) => void
}) {
  const { t } = useTranslation()
  const messages = {
    checking: t(($) => $.settings.sendingProviders.accountSubmission.checking),
    failed: t(($) => $.settings.sendingProviders.accountSubmission.failed),
    missing: t(($) => $.settings.sendingProviders.accountSubmission.missing),
    pending: t(($) => $.settings.sendingProviders.accountSubmission.pending),
    retryable: t(($) => $.settings.sendingProviders.accountSubmission.retryable),
    saved: t(($) => $.settings.sendingProviders.accountSubmission.saved),
    rejected: t(($) => $.settings.sendingProviders.accountSubmission.rejected),
    expired: t(($) => $.settings.sendingProviders.accountSubmission.expired),
  }
  const state = outcome?.state
  const message =
    state && state !== 'connected' && state !== 'senderRequired' && state !== 'unconfirmed'
      ? messages[state]
      : messages.checking
  const saved = savedConnectionId(outcome)
  const account = accounts.find(({ id }) => id === saved)
  const inspect = state === 'expired' || (saved && !account)
  const retry = state === 'missing' || state === 'retryable'
  const startOver = state === 'expired' || state === 'rejected'
  return (
    <Stack align="start">
      <Alert title={t(($) => $.settings.sendingProviders.saveUnconfirmed)}>
        {failed ? messages.failed : message}
      </Alert>
      {account && <Button onClick={() => onContinue(account.id)}>{account.name}</Button>}
      {inspect && (
        <ButtonLink variant="default" to={providersRoute.to} params={{ workspaceId }}>
          {t(($) => $.settings.sendingProviders.accountSubmission.inspectAccounts)}
        </ButtonLink>
      )}
      <SubmissionRecoveryActions
        checking={loading}
        retry={retry}
        startOver={startOver}
        onCheck={onCheck}
        onResume={onResume}
      />
    </Stack>
  )
}

function KnownSenderRecovery({
  workspaceId,
  providerId,
  outcome,
  failed,
  loading,
  onCheck,
  onResume,
  onResolved,
}: {
  workspaceId: string
  providerId: string
  outcome: SendingSetupOutcome | undefined
  failed: boolean
  loading: boolean
  onCheck: () => void
  onResume: (startOver: boolean) => void
  onResolved: () => void
}) {
  const { t } = useTranslation()
  const state = outcome?.state
  const messages = {
    missing: t(($) => $.settings.sendingProviders.accountSubmission.missing),
    pending: t(($) => $.settings.sendingProviders.accountSubmission.pending),
    retryable: t(($) => $.settings.sendingProviders.accountSubmission.retryable),
    rejected: t(($) => $.settings.sendingProviders.accountSubmission.rejected),
    expired: t(($) => $.settings.sendingProviders.accountSubmission.expired),
    connected: t(($) => $.settings.sendingProviders.senderSubmission.connected),
    senderRequired: t(($) => $.settings.sendingProviders.senderSubmission.rejected),
    unconfirmed: t(($) => $.settings.sendingProviders.senderSubmission.unconfirmed),
  }
  const retry = state === 'missing' || state === 'retryable' || state === 'unconfirmed'
  const startOver = state === 'expired' || state === 'rejected'
  let message: string = t(($) => $.settings.sendingProviders.accountSubmission.checking)
  if (failed) {
    message = t(($) => $.settings.sendingProviders.accountSubmission.failed)
  } else if (state && state !== 'saved') {
    message = messages[state]
  }
  return (
    <Stack align="start">
      <Alert>{message}</Alert>
      {Object.entries(outcome?.state === 'senderRequired' ? outcome.errors : {}).map(
        ([field, reasons]) => (
          <Alert key={field}>{reasons.join(' ')}</Alert>
        ),
      )}
      <KnownSenderOutcomeLinks
        workspaceId={workspaceId}
        providerId={providerId}
        outcome={outcome}
        onResolved={onResolved}
      />
      {state === 'expired' && (
        <ButtonLink to={providersRoute.to} params={{ workspaceId }} variant="default">
          {t(($) => $.settings.sendingProviders.accountSubmission.inspectAccounts)}
        </ButtonLink>
      )}
      <SubmissionRecoveryActions
        checking={loading}
        retry={retry}
        startOver={startOver}
        onCheck={onCheck}
        onResume={onResume}
      />
    </Stack>
  )
}

function KnownSenderOutcomeLinks({
  workspaceId,
  providerId,
  outcome,
  onResolved,
}: {
  workspaceId: string
  providerId: string
  outcome: SendingSetupOutcome | undefined
  onResolved: () => void
}) {
  const { t } = useTranslation()
  const state = outcome?.state
  const connectionId = savedConnectionId(outcome)
  const senderId = outcome?.state === 'connected' ? outcome.senderId : undefined
  const savedSender = useQuery({
    ...siteIntegrationsGetOptions({ path: { workspaceId, id: senderId ?? '' } }),
    enabled: senderId !== undefined,
  })
  return (
    <>
      {senderId && connectionId && savedSender.data && (
        <AnchorLink
          to={senderRoute.to}
          params={{ workspaceId, providerId, accountId: connectionId, senderId }}
          onClick={onResolved}
        >
          {savedSender.data.name}
        </AnchorLink>
      )}
      {connectionId && state === 'senderRequired' && (
        <AnchorLink
          to={newSenderRoute.to}
          params={{ workspaceId, providerId, accountId: connectionId }}
          onClick={onResolved}
        >
          {t(($) => $.settings.sendingProviders.senderSubmission.correct)}
        </AnchorLink>
      )}
      {connectionId && (
        <AnchorLink
          to={accountRoute.to}
          params={{ workspaceId, providerId, accountId: connectionId }}
          onClick={state === 'connected' ? onResolved : undefined}
        >
          {t(($) => $.settings.sendingProviders.senderSubmission.inspect)}
        </AnchorLink>
      )}
    </>
  )
}

function savedConnectionId(outcome: SendingSetupOutcome | undefined) {
  return outcome && 'connectionId' in outcome ? outcome.connectionId : undefined
}
