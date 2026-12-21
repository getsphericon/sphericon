import { Button, Menu, Modal } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconBan, IconChevronDown } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import type { ReactElement } from 'react'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../components/headerControl.ts'
import { TopicSelect } from '../../components/TopicSelect.tsx'
import { getSiteAutomationsListQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { useSiteContactOptOutsCreate } from '../../generated/site-orval/site-consent/site-consent.ts'
import type {
  ChannelConsent,
  ChannelStateChannel,
  SendingSourceInput,
  StandingOptOut,
} from '../../generated/site/types.gen.ts'
import { zSiteAutomationsListQuery } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { maxPageSize } from '../../utils/bounds.ts'

interface Props {
  workspaceId: string
  contactId: string
  // The section's entry of the Contact's consent read, undefined while that read loads.
  entry: ChannelConsent | undefined
}

const banIcon = <IconBan size={14} aria-hidden />

// RecordOptOut records, from a Channel section's header, an opt-out the person made by another
// route (a call, a reply), after a confirmation that says only the person can undo it (ADR 0121):
// nothing here lifts one. On email it offers a scope: all Broadcasts, everything, or one of the
// Workspace's unarchived Automations that send email, those the list keeps with `sendsEmail`, or
// one of its Topics, including archived ones. A scope already left is not offered. SMS and Telegram take an opt-out of everything alone. The
// control is given its section's entry of the Contact's consent read and is absent while the
// Contact has no Destination on the Channel now (an entry of history only) or has opted out of
// everything there.
export function RecordOptOut({ workspaceId, contactId, entry }: Props) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()

  const optOut = useSiteContactOptOutsCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.contacts.optOutRecorded)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contacts.optOutError),
        ),
    },
  })
  if (!entry || entry.destination === null || stands(entry.optOuts, { kind: 'everything' })) {
    return null
  }
  const { channel } = entry

  const record = (sendingSource: SendingSourceInput, description: string) =>
    confirm({
      title: t(($) => $.contacts.optOutConfirmTitle),
      description,
      confirmLabel: t(($) => $.contacts.recordOptOut),
      onConfirm: () =>
        optOut.mutate({
          workspaceId,
          contactId,
          data: { channel, sendingSource },
        }),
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
  const [topicOpen, { open: openTopics, close: closeTopics }] = useDisclosure(false)
  const automations = useQuery({
    ...getSiteAutomationsListQueryOptions(workspaceId, {
      sendsEmail: true,
      pageSize: maxPageSize(zSiteAutomationsListQuery),
    }),
    enabled: opened,
  })
  const excludedTopics = optOuts.flatMap(({ sendingSource }) =>
    sendingSource.kind === 'topic' && sendingSource.topicId ? [sendingSource.topicId] : [],
  )
  const offered = (automations.data?.items ?? []).filter(
    (a) => !stands(optOuts, { kind: 'automation', automationId: a.id }),
  )
  return (
    <>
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
          <Menu.ScrollArea mah={320}>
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
            <Menu.Item onClick={openTopics}>{t(($) => $.contacts.optOutPickTopic)}</Menu.Item>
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
          </Menu.ScrollArea>
        </Menu.Dropdown>
      </Menu>
      <Modal opened={topicOpen} onClose={closeTopics} title={t(($) => $.contacts.optOutPickTopic)}>
        <TopicSelect
          workspaceId={workspaceId}
          includeArchived
          excludedIds={excludedTopics}
          value={null}
          label={t(($) => $.topics.choices.fieldLabel)}
          onChange={(topic) => {
            if (topic) {
              closeTopics()
              onPick(
                { kind: 'topic', topicId: topic.id },
                t(($) => $.contacts.optOutConfirmTopic, { name: topic.name }),
              )
            }
          }}
        />
      </Modal>
    </>
  )
}

// stands reports whether an opt-out of the source stands among the Destination's.
function stands(optOuts: StandingOptOut[], source: SendingSourceInput): boolean {
  return optOuts.some(
    (o) =>
      o.sendingSource.kind === source.kind &&
      o.sendingSource.automationId === source.automationId &&
      o.sendingSource.topicId === source.topicId,
  )
}
