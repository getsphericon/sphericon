import { Button, Group, Menu, Stack, Table, Text } from '@mantine/core'
import { useClipboard } from '@mantine/hooks'
import { IconChevronDown, IconCopy } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../components/headerControl.ts'
import { PageHeader } from '../../components/PageHeader.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import {
  siteContactConsentsGetOptions,
  siteIntegrationsListOptions,
  siteTelegramIssueStartLinkMutation,
  siteTelegramListBindingsOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { channelConsent } from './channelConsent.ts'
import { ConsentHistory } from './ConsentHistory.tsx'
import { RecordOptOut } from './RecordOptOut.tsx'

const copyIcon = <IconCopy size={14} aria-hidden />

interface Props {
  workspaceId: string
  contactId: string
}

// The Contact's Telegram chats (a Binding is made only by what the bot receives, so the card
// reads them and never edits them), the action that issues the start link a person opens to
// bind theirs, and the Consent history of its Telegram users from the contact's consent read. With
// several bots the action offers each of them.
export function TelegramSection({ workspaceId, contactId }: Props) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const clipboard = useClipboard()
  const bindings = useQuery(siteTelegramListBindingsOptions({ path: { workspaceId, contactId } }))
  const integrations = useQuery(siteIntegrationsListOptions({ path: { workspaceId } }))
  const bots = (integrations.data ?? []).filter((i) => i.channel === 'telegram' && i.enabled)
  const chats = bindings.data ?? []
  const consent = useQuery(siteContactConsentsGetOptions({ path: { workspaceId, contactId } }))
  const telegram = channelConsent(consent.data, 'telegram')
  const history = telegram?.history ?? []

  const issue = useResourceMutation({
    mutation: siteTelegramIssueStartLinkMutation(),
    invalidate: false,
    successMessage: t(($) => $.contacts.telegramLinkCopied),
    errorTitle: t(($) => $.contacts.telegramLinkErrorTitle),
    onDone: (link) => clipboard.copy(link.url),
  })
  const copyLink = (integrationId: string) =>
    issue.mutate({ path: { workspaceId, contactId }, body: { integrationId } })

  if (chats.length === 0 && bots.length === 0 && history.length === 0) {
    return null
  }

  return (
    <Stack>
      <PageHeader order={5} title={t(($) => $.contacts.telegramTitle)}>
        <Group gap="xs">
          {bots.length === 1 ? (
            <Button
              {...headerControl}
              leftSection={copyIcon}
              loading={issue.isPending}
              onClick={() => copyLink(bots[0]?.id ?? '')}
            >
              {t(($) => $.contacts.telegramCopyLink)}
            </Button>
          ) : null}
          {/* With several bots the control opens a menu of them: a chevron at its right says so. */}
          {bots.length > 1 ? (
            <Menu position="bottom-end">
              <Menu.Target>
                <Button
                  {...headerControl}
                  leftSection={copyIcon}
                  rightSection={<IconChevronDown size={14} aria-hidden />}
                  loading={issue.isPending}
                >
                  {t(($) => $.contacts.telegramCopyLink)}
                </Button>
              </Menu.Target>
              <Menu.Dropdown>
                {bots.map((bot) => (
                  <Menu.Item key={bot.id} onClick={() => copyLink(bot.id)}>
                    {bot.name}
                  </Menu.Item>
                ))}
              </Menu.Dropdown>
            </Menu>
          ) : null}
          <RecordOptOut workspaceId={workspaceId} contactId={contactId} entry={telegram} />
        </Group>
      </PageHeader>
      <TableRefresh
        queryKey={siteTelegramListBindingsOptions({ path: { workspaceId, contactId } }).queryKey}
      />

      {chats.length === 0 ? (
        <Text c="dimmed" size="sm">
          {t(($) => $.contacts.telegramNoChats)}
        </Text>
      ) : (
        <Table withTableBorder>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>{t(($) => $.contacts.telegramBot)}</Table.Th>
              <Table.Th>{t(($) => $.contacts.telegramBoundSince)}</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {chats.map((chat) => (
              <Table.Tr key={chat.id}>
                <Table.Td>
                  {chat.botUsername ? `@${chat.botUsername}` : chat.integrationName}
                </Table.Td>
                <Table.Td>{formatDateTime(chat.boundAt)}</Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      )}
      {consent.data && (
        <ConsentHistory workspaceId={workspaceId} names={consent.data} history={history} />
      )}
    </Stack>
  )
}
