import { Stack, Switch, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { ConnectionDetails } from '../../../generated/site-orval/models.ts'
import { useSiteConnectionsUpdate } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

// "Treat the addresses of this service's subscribers as verified" of a Connection that brings people with a
// recorded consent (ADR 0428): the switch, since when somebody vouches, and how many are not verified.
export function VouchedSubscribers({
  workspaceId,
  connection,
  canManage,
}: {
  workspaceId: string
  connection: ConnectionDetails
  canManage: boolean
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const confirm = useConfirmation()
  const feedback = useMutationFeedback()
  const mutation = useSiteConnectionsUpdate({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.settings.vouchedSubscribers.saved)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.vouchedSubscribers.saveError),
        ),
    },
  })
  const { subscribers, subscribersVouchedSince: since } = connection
  // What an import read before the app kept subscribers is counted once the import is run again.
  const unread = connection.subscribersUnread && (
    <Text variant="description" size="sm">
      {t(($) => $.settings.vouchedSubscribers.unread)}
    </Text>
  )
  if (!subscribers) {
    return (
      unread && (
        <Stack gap="sm">
          <Title order={2}>{t(($) => $.settings.vouchedSubscribers.title)}</Title>
          {unread}
        </Stack>
      )
    )
  }
  const save = (vouchForSubscribers: boolean) =>
    mutation.mutate({
      workspaceId,
      connectionId: connection.id,
      data: { name: connection.name, vouchForSubscribers },
    })

  return (
    <Stack gap="sm">
      <Title order={2}>{t(($) => $.settings.vouchedSubscribers.title)}</Title>
      <Text variant="description" c="dimmed" size="sm">
        {t(($) => $.settings.vouchedSubscribers.description)}
      </Text>
      <Switch
        label={t(($) => $.settings.vouchedSubscribers.switchLabel)}
        checked={since !== null}
        disabled={!canManage || mutation.isPending}
        onChange={(event) => {
          if (event.currentTarget.checked) {
            save(true)
            return
          }
          confirm({
            title: t(($) => $.settings.vouchedSubscribers.turnOffTitle),
            description: t(($) => $.settings.vouchedSubscribers.turnOffDescription),
            confirmLabel: t(($) => $.settings.vouchedSubscribers.turnOff),
            onConfirm: () => save(false),
          })
        }}
      />
      {since !== null && (
        <Text variant="description" size="sm">
          {t(($) => $.settings.vouchedSubscribers.since, { since: formatDateTime(since) })}
        </Text>
      )}
      <Text variant="description" size="sm">
        {t(($) => $.settings.vouchedSubscribers.unverified, { count: subscribers.unverified })}
      </Text>
      {unread}
    </Stack>
  )
}
