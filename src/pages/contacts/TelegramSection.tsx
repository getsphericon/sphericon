import { Button, Group, Menu, Stack, EmptyState } from '@mantine/core'
import { useClipboard } from '@mantine/hooks'
import { IconChevronDown, IconCopy } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { headerControl } from '../../components/headerControl.ts'
import { PageHeader } from '../../components/PageHeader.tsx'
import { getSiteContactConsentsGetQueryOptions } from '../../generated/site-orval/site-consent/site-consent.ts'
import { getSiteIntegrationsListQueryOptions } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import {
  getSiteTelegramListBindingsQueryOptions,
  useSiteTelegramCreateStartLink,
} from '../../generated/site-orval/site-telegram/site-telegram.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const clipboard = useClipboard()
  const bindingsOptions = getSiteTelegramListBindingsQueryOptions(workspaceId, contactId)
  const bindings = useQuery(bindingsOptions)
  const integrations = useQuery(getSiteIntegrationsListQueryOptions(workspaceId))
  const bots = (integrations.data ?? []).filter((i) => i.channel === 'telegram' && i.enabled)
  const chats = bindings.data ?? []
  const consent = useQuery(getSiteContactConsentsGetQueryOptions(workspaceId, contactId))
  const telegram = channelConsent(consent.data, 'telegram')
  const history = telegram?.history ?? []

  const issue = useSiteTelegramCreateStartLink({
    mutation: {
      meta: { invalidates: false },
      onSuccess: (link) => {
        actionFeedback.success(t(($) => $.contacts.telegramLinkCopied))
        return clipboard.copy(link.url)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contacts.telegramLinkErrorTitle),
        ),
    },
  })
  const copyLink = (integrationId: string) =>
    issue.mutate({ workspaceId, contactId, data: { integrationId } })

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
      <DataTable
        refreshQueryKey={bindingsOptions.queryKey}
        rowClick="none"
        data={chats}
        getRowId={(chat) => chat.id}
        emptyState={<EmptyState title={t(($) => $.contacts.telegramNoChats)} />}
        columns={[
          {
            id: 'bot',
            header: t(($) => $.contacts.telegramBot),
            accessorFn: (chat) =>
              chat.botUsername ? `@${chat.botUsername}` : chat.integrationName,
          },
          {
            id: 'boundAt',
            header: t(($) => $.contacts.telegramBoundSince),
            cell: ({ row: { original: chat } }) => formatDateTime(chat.boundAt),
          },
        ]}
      />
      {consent.data && (
        <ConsentHistory workspaceId={workspaceId} names={consent.data} history={history} />
      )}
    </Stack>
  )
}
