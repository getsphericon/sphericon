import { Button, Group, Modal, Stack, Text } from '@mantine/core'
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
import { ProviderHeader, TestInboxHeader } from './ProviderHeader.tsx'
import { ProviderPicker } from './ProviderPicker.tsx'
import { CONNECTED_SENDER_CHANNEL, sendingProviderTile } from './providerSetup.ts'
import { RecoverSetupSave } from './RecoverSetupSave.tsx'
import { senderDomain } from './senderDomain.ts'
import { SenderFeedbackStep } from './SenderFeedbackStep.tsx'
import type { EmailSendingUse } from './senderSetup.ts'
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
    <Modal opened size="xl" onClose={props.onClose} title={title}>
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
  // Held here, above the picker, so Back from a provider's form returns to its tab.
  const [channelTab, setChannelTab] = useState<string | null>(null)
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
      <Stack>
        <ProviderHeader
          workspaceId={workspaceId}
          providerId={account.providerId}
          accountName={account.name}
        />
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
      </Stack>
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
        workspaceId={workspaceId}
        onSelect={setAccountId}
        onNew={() => setNewAccount(true)}
        onBack={backToProviders}
      />
    )
  }

  return (
    <ProviderPicker
      workspaceId={workspaceId}
      providers={connection ? [] : providers}
      channels={channel ? [channel] : zIntegrationChannel.options}
      includeInbox={!connection && (includeInbox ?? false)}
      tab={channelTab}
      onTabChange={setChannelTab}
      onSelect={setProviderId}
      onSelectInbox={() => setInbox(true)}
    />
  )
}

function SavedSenderSetup({
  workspaceId,
  sender,
  intendedUse,
  testOnly,
  onDone,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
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
  workspaceId,
  onSelect,
  onNew,
  onBack,
}: {
  provider: SiteProviderCatalogEntry
  accounts: ConnectionResource[]
  workspaceId: string
  onSelect: (id: string) => void
  onNew: () => void
  onBack: () => void
}) {
  const { t } = useTranslation()
  return (
    <Stack align="start">
      <ProviderHeader workspaceId={workspaceId} providerId={provider.providerId} />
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
      <TestInboxHeader />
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
