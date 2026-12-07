import { Button, Menu, ScrollArea } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconBan, IconChevronDown } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import type { ReactElement } from 'react'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../components/headerControl.ts'
import {
  siteAutomationsListOptions,
  siteContactConsentsGetOptions,
  siteContactOptOutsCreateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ChannelStateChannel,
  SendingSourceInput,
  StandingOptOut,
} from '../../generated/site/types.gen.ts'
import { zSiteAutomationsListQuery } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { maxPageSize } from '../../utils/bounds.ts'

interface Props {
  workspaceId: string
  contactId: string
  channel: ChannelStateChannel
}

const banIcon = <IconBan size={14} aria-hidden />

// RecordOptOut records, from a Channel section's header, an opt-out the person made by another
// route (a call, a reply), after a confirmation that says only the person can undo it (ADR 0121):
// nothing here lifts one. On email it offers a scope: all Broadcasts, everything, or one of the
// Workspace's unarchived Automations that send email, those the list keeps with `sendsEmail`; a
// scope already left is not offered. SMS and Telegram take an opt-out of everything alone. The
// control reads the Contact's consent read, which its section reads too, and is absent while the
// Contact has no Destination on the Channel now (an entry of history only) or has opted out of
// everything there.
export function RecordOptOut({ workspaceId, contactId, channel }: Props) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const path = { workspaceId, contactId }
  const consent = useQuery(siteContactConsentsGetOptions({ path }))
  const optOut = useResourceMutation({
    mutation: siteContactOptOutsCreateMutation(),
    successMessage: t(($) => $.contacts.optOutRecorded),
    errorTitle: t(($) => $.contacts.optOutError),
  })
  const entry = consent.data?.channels.find((c) => c.channel === channel)
  if (!entry || entry.destination === null || stands(entry.optOuts, { kind: 'everything' })) {
    return null
  }

  const record = (sendingSource: SendingSourceInput, description: string) =>
    confirm({
      title: t(($) => $.contacts.optOutConfirmTitle),
      description,
      confirmLabel: t(($) => $.contacts.recordOptOut),
      onConfirm: () => optOut.mutate({ path, body: { channel, sendingSource } }),
    })

  const everything = (description: string) => (
    <Button
      {...headerControl}
      leftSection={banIcon}
      loading={optOut.isPending}
      onClick={() => record({ kind: 'everything' }, description)}
    >
      {t(($) => $.contacts.recordOptOut)}
    </Button>
  )
  // Each Channel's control, the one of the Contact's Channel shown.
  const controls: Record<ChannelStateChannel, ReactElement> = {
    email: (
      <EmailScopes
        workspaceId={workspaceId}
        optOuts={entry.optOuts}
        pending={optOut.isPending}
        onPick={record}
      />
    ),
    sms: everything(t(($) => $.contacts.optOutConfirmSms)),
    telegram: everything(t(($) => $.contacts.optOutConfirmTelegram)),
  }
  return controls[channel]
}

// EmailScopes is the email control: a menu of the scopes an address may still opt out of. The
// Automations are read when the menu opens.
function EmailScopes({
  workspaceId,
  optOuts,
  pending,
  onPick,
}: {
  workspaceId: string
  optOuts: StandingOptOut[]
  pending: boolean
  onPick: (source: SendingSourceInput, description: string) => void
}) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  const automations = useQuery({
    ...siteAutomationsListOptions({
      path: { workspaceId },
      query: { sendsEmail: true, pageSize: maxPageSize(zSiteAutomationsListQuery) },
    }),
    enabled: opened,
  })
  const offered = (automations.data?.items ?? []).filter(
    (a) => !stands(optOuts, { kind: 'automation', automationId: a.id }),
  )
  return (
    <Menu position="bottom-end" opened={opened} onOpen={open} onClose={close}>
      <Menu.Target>
        <Button
          {...headerControl}
          leftSection={banIcon}
          rightSection={<IconChevronDown size={14} aria-hidden />}
          loading={pending}
        >
          {t(($) => $.contacts.recordOptOut)}
        </Button>
      </Menu.Target>
      <Menu.Dropdown>
        <ScrollArea.Autosize mah={320} type="auto">
          {stands(optOuts, { kind: 'broadcasts' }) ? null : (
            <Menu.Item
              onClick={() =>
                onPick(
                  { kind: 'broadcasts' },
                  t(($) => $.contacts.optOutConfirmBroadcasts),
                )
              }
            >
              {t(($) => $.contacts.sendingSourceBroadcasts)}
            </Menu.Item>
          )}
          <Menu.Item
            onClick={() =>
              onPick(
                { kind: 'everything' },
                t(($) => $.contacts.optOutConfirmEverything),
              )
            }
          >
            {t(($) => $.contacts.sendingSourceEverything)}
          </Menu.Item>
          {offered.length > 0 ? (
            <>
              <Menu.Divider />
              <Menu.Label>{t(($) => $.contacts.optOutAutomations)}</Menu.Label>
            </>
          ) : null}
          {offered.map((a) => (
            <Menu.Item
              key={a.id}
              onClick={() =>
                onPick(
                  { kind: 'automation', automationId: a.id },
                  t(($) => $.contacts.optOutConfirmAutomation, { name: a.name }),
                )
              }
            >
              {a.name}
            </Menu.Item>
          ))}
        </ScrollArea.Autosize>
      </Menu.Dropdown>
    </Menu>
  )
}

// stands reports whether an opt-out of the source stands among the Destination's.
function stands(optOuts: StandingOptOut[], source: SendingSourceInput): boolean {
  return optOuts.some(
    (o) =>
      o.sendingSource.kind === source.kind && o.sendingSource.automationId === source.automationId,
  )
}
