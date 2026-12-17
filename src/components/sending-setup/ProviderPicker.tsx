import { SimpleGrid, Stack, Tabs, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type {
  IntegrationChannel,
  SiteProviderCatalogEntry,
} from '../../generated/site/types.gen.ts'
import { Route as connectRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/connect/$providerId.tsx'
import { Route as testInboxRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/test-inbox.tsx'
import { ChoiceButton, ChoiceLink } from '../ChoiceTile.tsx'
import { SendingProviderLogo, TestInboxLogo } from './ProviderHeader.tsx'

// ProviderPicker offers the providers of each Channel on a tab of its own, or under a heading when
// there is one Channel to choose from. A choice opens the Provider's page (ADR 0299); the editors'
// setup modal, which has no page of its own to go to yet, passes `onSelect` and `onSelectInbox` to
// choose in place.
export function ProviderPicker({
  workspaceId,
  providers,
  channels,
  includeInbox,
  tab,
  onTabChange,
  onSelect,
  onSelectInbox,
}: {
  workspaceId: string
  providers: { provider: SiteProviderCatalogEntry; channel: IntegrationChannel }[]
  channels: readonly IntegrationChannel[]
  includeInbox: boolean
  tab: string | null
  onTabChange: (tab: string | null) => void
  onSelect?: (providerId: string) => void
  onSelectInbox?: () => void
}) {
  const { t } = useTranslation()
  const channelLabels: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.sendingProviders.messengers),
  }
  const groups = channels
    .map((kind) => ({
      kind,
      offers: providers.filter((entry) => entry.channel === kind),
      showInbox: kind === 'email' && includeInbox,
    }))
    .filter(({ offers, showInbox }) => showInbox || offers.length > 0)
  const [firstGroup] = groups
  if (!firstGroup) {
    return <Text>{t(($) => $.settings.sendingProviders.noAvailableProviders)}</Text>
  }

  const inbox = {
    logo: <TestInboxLogo />,
    name: t(($) => $.settings.integrations.providers.inbox),
    description: t(($) => $.settings.integrations.providers.inboxHint),
  }
  const inboxChoice = onSelectInbox ? (
    <ChoiceButton {...inbox} onClick={onSelectInbox} />
  ) : (
    <ChoiceLink {...inbox} to={testInboxRoute.to} params={{ workspaceId }} />
  )

  const choicesOf = ({ offers, showInbox }: (typeof groups)[number]) => (
    <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="sm">
      {offers.map(({ provider }) => {
        const choice = {
          logo: <SendingProviderLogo provider={provider} workspaceId={workspaceId} />,
          name: provider.displayName,
          description: provider.description,
        }
        return onSelect ? (
          <ChoiceButton
            key={provider.providerId}
            {...choice}
            onClick={() => onSelect(provider.providerId)}
          />
        ) : (
          <ChoiceLink
            key={provider.providerId}
            {...choice}
            to={connectRoute.to}
            params={{ workspaceId, providerId: provider.providerId }}
          />
        )
      })}
      {showInbox && inboxChoice}
    </SimpleGrid>
  )

  if (groups.length === 1) {
    return (
      <Stack gap="xs">
        <Title order={3}>{channelLabels[firstGroup.kind]}</Title>
        {choicesOf(firstGroup)}
      </Stack>
    )
  }

  return (
    <Tabs value={tab ?? firstGroup.kind} onChange={onTabChange} keepMounted={false}>
      <Tabs.List aria-label={t(($) => $.settings.sendingProviders.channel)}>
        {groups.map(({ kind }) => (
          <Tabs.Tab key={kind} value={kind}>
            {channelLabels[kind]}
          </Tabs.Tab>
        ))}
      </Tabs.List>
      {groups.map((group) => (
        <Tabs.Panel key={group.kind} value={group.kind} pt="md">
          {choicesOf(group)}
        </Tabs.Panel>
      ))}
    </Tabs>
  )
}
