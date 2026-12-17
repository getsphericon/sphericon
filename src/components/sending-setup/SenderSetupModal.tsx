import { Button, Group, Modal, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteIntegrationsCreateMutation,
  siteIntegrationsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionResource,
  IntegrationChannel,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
} from '../../generated/site/types.gen.ts'
import { zIntegrationChannel } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { ConnectionForm } from './ConnectionForm.tsx'
import { CreateIntegrationForm } from './CreateIntegrationForm.tsx'
import type { EmailSendingUse } from './emailSenderReadiness.ts'
import { CONNECTED_SENDER_CHANNEL, sendingProviderTile } from './providerSetup.ts'
import { RecoverSetupSave } from './RecoverSetupSave.tsx'
import { senderDomain } from './senderDomain.ts'
import { SenderFeedbackStep } from './SenderFeedbackStep.tsx'
import { SenderSetupProgress } from './SenderSetupProgress.tsx'
import { unconfirmedSaveHandler } from './unconfirmedSaveHandler.ts'

interface SenderSetupProps {
  workspaceId: string
  channel?: IntegrationChannel
  connection?: ConnectionResource
  senderId?: string
  includeInbox?: boolean
  intendedUse?: EmailSendingUse
  testOnly?: boolean
  onClose: () => void
  onDone?: (sender: SiteIntegrationResource) => void
}

// Mount once per setup visit. The Connection and sender are saved independently, so the account
// can be reused even if the person cancels before saving a sender.
export function SenderSetupModal(props: SenderSetupProps) {
  const { t } = useTranslation()
  const { connection } = props
  let title: string = t(($) => $.settings.integrations.create)
  if (props.testOnly) {
    title = t(($) => $.settings.sendingProviders.emailSetupDetails.testSender)
  } else if (props.senderId) {
    title = t(($) => $.settings.sendingProviders.continueSetup)
  } else if (connection) {
    title = t(($) => $.settings.sendingProviders.addSenderTo, { name: connection.name })
  }
  return (
    <Modal opened size="lg" onClose={props.onClose} title={title}>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.integrations.loadError)}
      >
        <SenderSetup {...props} />
      </QueryBoundary>
    </Modal>
  )
}

function SenderSetup({
  workspaceId,
  channel,
  connection,
  includeInbox,
  intendedUse,
  testOnly,
  senderId,
  onClose,
  onDone = onClose,
}: SenderSetupProps) {
  const { t } = useTranslation()
  const path = { workspaceId }
  const [{ data: catalog }, connectionList, senderList] = useSuspenseQueries({
    queries: [
      siteConnectionsCatalogOptions({ path }),
      siteConnectionsListOptions({ path }),
      siteIntegrationsListOptions({ path }),
    ],
  })
  const { data: connections } = connectionList
  const { data: senders } = senderList
  const [knownAccounts] = useState(() => new Set(connections.map(({ id }) => id)))
  const [knownSenders] = useState(() => new Set(senders.map(({ id }) => id)))
  const [unconfirmed, setUnconfirmed] = useState<'account' | 'sender'>()
  const [providerId, setProviderId] = useState(connection?.providerId)
  const [accountId, setAccountId] = useState(connection?.id)
  const [newAccount, setNewAccount] = useState(false)
  const [inbox, setInbox] = useState(false)
  const [savedSenderId, setSavedSenderId] = useState(senderId)

  const providers = catalog.flatMap((provider) => {
    const tile = sendingProviderTile(provider)
    return tile ? [{ provider, tile, channel: CONNECTED_SENDER_CHANNEL[tile] }] : []
  })
  const selected = providers.find(({ provider }) => provider.providerId === providerId)
  const account = connections.find((record) => record.id === accountId && !record.paused)
  const backToProviders = () => {
    setProviderId(undefined)
    setAccountId(undefined)
    setNewAccount(false)
  }

  const finishSender = (sender: SiteIntegrationResource) => {
    if (
      senderDomain(sender) ||
      (sender.config.kind === 'connectedSms' && sender.provider === 'twilio')
    ) {
      setSavedSenderId(sender.id)
    } else {
      onDone(sender)
    }
  }

  if (unconfirmed === 'account') {
    const candidates = connections.filter(
      (record) =>
        record.providerId === providerId && !record.paused && !knownAccounts.has(record.id),
    )
    return (
      <RecoverSetupSave
        candidates={candidates.map((record) => ({
          id: record.id,
          name: record.name,
          select: () => {
            setUnconfirmed(undefined)
            setAccountId(record.id)
          },
        }))}
        loading={connectionList.isFetching}
        failed={connectionList.isRefetchError}
        onCheck={() => void connectionList.refetch()}
        onStartOver={() => setUnconfirmed(undefined)}
      />
    )
  }

  if (unconfirmed === 'sender') {
    const candidates = senders.filter(({ id, config, channel: senderChannel }) => {
      if (knownSenders.has(id)) {
        return false
      }
      return inbox
        ? config.kind === 'inbox'
        : account &&
            'connectionId' in config &&
            config.connectionId === account.id &&
            senderChannel === selected?.channel
    })
    return (
      <RecoverSetupSave
        candidates={candidates.map((sender) => ({
          id: sender.id,
          name:
            'from' in sender.config && sender.config.from !== sender.name
              ? `${sender.name} (${sender.config.from})`
              : sender.name,
          select: () => {
            setUnconfirmed(undefined)
            finishSender(sender)
          },
        }))}
        loading={senderList.isFetching}
        failed={senderList.isRefetchError}
        onCheck={() => void senderList.refetch()}
        onStartOver={() => setUnconfirmed(undefined)}
      />
    )
  }

  if (savedSenderId) {
    const sender = senders.find(({ id }) => id === savedSenderId)
    if (sender === undefined) {
      return <Text>{t(($) => $.settings.sendingProviders.senderUnavailable)}</Text>
    }
    return (
      <SavedSenderSetup
        workspaceId={workspaceId}
        sender={sender}
        connections={connections}
        intendedUse={intendedUse}
        testOnly={testOnly}
        onDone={onDone}
      />
    )
  }

  if (inbox) {
    return (
      <TestInboxForm
        workspaceId={workspaceId}
        onBack={() => setInbox(false)}
        onDone={onDone}
        onUnconfirmedSave={() => setUnconfirmed('sender')}
      />
    )
  }

  if (account && selected) {
    return (
      <CreateIntegrationForm
        workspaceId={workspaceId}
        tile={selected.tile}
        connectionId={account.id}
        hasActive={senders.some(
          (sender) => sender.channel === selected.channel && sender.isDefault,
        )}
        onBack={onClose}
        onDone={finishSender}
        onUnconfirmedSave={() => setUnconfirmed('sender')}
      />
    )
  }

  if (selected && !connection) {
    const compatible = connections.filter(
      (record) => record.providerId === selected.provider.providerId && !record.paused,
    )
    if (newAccount || compatible.length === 0) {
      return (
        <ConnectionForm
          workspaceId={workspaceId}
          accountSchema={selected.provider.accountSchema}
          providerId={selected.provider.providerId}
          onBack={compatible.length === 0 ? backToProviders : () => setNewAccount(false)}
          onDone={(record) => setAccountId(record.id)}
          onUnconfirmedSave={() => setUnconfirmed('account')}
        />
      )
    }
    return (
      <AccountChoices
        provider={selected.provider}
        accounts={compatible}
        onSelect={setAccountId}
        onNew={() => setNewAccount(true)}
        onBack={backToProviders}
      />
    )
  }

  const channelLabels: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.integrations.channels.telegram),
  }
  const channels = channel ? [channel] : zIntegrationChannel.options
  const inboxByChannel: Record<IntegrationChannel, boolean> = {
    email: includeInbox ?? false,
    sms: false,
    telegram: false,
  }

  const groups = connection
    ? []
    : channels
        .map((kind) => ({
          kind,
          offers: providers.filter((entry) => entry.channel === kind),
          showInbox: inboxByChannel[kind],
        }))
        .filter(({ offers, showInbox }) => showInbox || offers.length > 0)

  if (groups.length === 0) {
    return <Text>{t(($) => $.settings.sendingProviders.noAvailableProviders)}</Text>
  }

  return (
    <Stack>
      {groups.map(({ kind, offers, showInbox }) => (
        <Stack key={kind} gap="xs" align="start">
          <Title order={3}>{channelLabels[kind]}</Title>
          {offers.map(({ provider }) => (
            <Button
              key={provider.providerId}
              variant="default"
              onClick={() => setProviderId(provider.providerId)}
            >
              {provider.displayName}
            </Button>
          ))}
          {showInbox && (
            <Button variant="default" onClick={() => setInbox(true)}>
              {t(($) => $.settings.integrations.providers.inbox)}
            </Button>
          )}
        </Stack>
      ))}
    </Stack>
  )
}

function SavedSenderSetup({
  workspaceId,
  sender,
  connections,
  intendedUse,
  testOnly,
  onDone,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  connections: ConnectionResource[]
  intendedUse: EmailSendingUse | undefined
  testOnly: boolean | undefined
  onDone: (sender: SiteIntegrationResource) => void
}) {
  const { t } = useTranslation()
  const domain = senderDomain(sender)
  return domain ? (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.sendingDomains.loadError)}
    >
      <SenderSetupProgress
        key={sender.id}
        workspaceId={workspaceId}
        sender={sender}
        domain={domain}
        connection={connections.find(
          ({ id }) => 'connectionId' in sender.config && sender.config.connectionId === id,
        )}
        intendedUse={intendedUse}
        testOnly={testOnly}
        onDone={onDone}
      />
    </QueryBoundary>
  ) : (
    <SenderFeedbackStep workspaceId={workspaceId} sender={sender} onDone={onDone} />
  )
}

function AccountChoices({
  provider,
  accounts,
  onSelect,
  onNew,
  onBack,
}: {
  provider: SiteProviderCatalogEntry
  accounts: ConnectionResource[]
  onSelect: (id: string) => void
  onNew: () => void
  onBack: () => void
}) {
  const { t } = useTranslation()
  return (
    <Stack align="start">
      <Title order={3}>{provider.displayName}</Title>
      <Text>{t(($) => $.settings.sendingProviders.chooseAccount)}</Text>
      {accounts.map((account) => (
        <Button key={account.id} variant="default" onClick={() => onSelect(account.id)}>
          {account.name}
        </Button>
      ))}
      <Group>
        <Button variant="default" onClick={onBack}>
          {t(($) => $.settings.integrations.back)}
        </Button>
        <Button onClick={onNew}>{t(($) => $.settings.sendingProviders.connectAccount)}</Button>
      </Group>
    </Stack>
  )
}

export function TestInboxForm({
  workspaceId,
  onBack,
  onDone,
  onUnconfirmedSave,
}: {
  workspaceId: string
  onBack: () => void
  onUnconfirmedSave?: () => void
  onDone: (sender: SiteIntegrationResource) => void
}) {
  const { t } = useTranslation()
  const create = useResourceMutation({
    mutation: siteIntegrationsCreateMutation(),
    successMessage: t(($) => $.settings.integrations.saved),
    errorTitle: t(($) => $.settings.integrations.createError),
    onDone,
    handleError: unconfirmedSaveHandler(onUnconfirmedSave),
  })
  return (
    <Stack>
      <Text variant="description" size="sm">
        {t(($) => $.settings.integrations.inboxExplanation)}
      </Text>
      <Group justify="space-between">
        <Button variant="default" disabled={create.isPending} onClick={onBack}>
          {t(($) => $.settings.integrations.back)}
        </Button>
        <Button
          loading={create.isPending}
          onClick={() =>
            create.mutate({ path: { workspaceId }, body: { config: { kind: 'inbox' } } })
          }
        >
          {t(($) => $.settings.integrations.create)}
        </Button>
      </Group>
    </Stack>
  )
}
