import { Alert, Stack, Switch, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { ConnectionDetails } from '../../../generated/site-orval/models.ts'
import { useSiteConnectionsUpdate } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

// "Count won deals as Orders" of a CRM's Connection (ADR 0426): the switch, since when it counts, the
// deals it could make no Order of, whether deals arrive at all, and, for as long as it matters, that a shop's Orders are there too.
export function WonDeals({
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
      onSuccess: () => feedback.success(t(($) => $.settings.wonDeals.saved)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.wonDeals.saveError),
        ),
    },
  })
  const deals = connection.wonDeals
  if (!deals) {
    return null
  }
  const since = connection.wonDealsCountedSince
  const save = (countWonDeals: boolean) =>
    mutation.mutate({
      workspaceId,
      connectionId: connection.id,
      data: { name: connection.name, countWonDeals },
    })

  return (
    <Stack gap="sm">
      <Title order={2}>{t(($) => $.settings.wonDeals.title)}</Title>
      <Text variant="description" c="dimmed" size="sm">
        {t(($) => $.settings.wonDeals.description)}
      </Text>
      <Text variant="description" c="dimmed" size="sm">
        {t(($) => $.settings.wonDeals.limits)}
      </Text>
      {deals.otherOrders && (
        <Alert color="yellow">{t(($) => $.settings.wonDeals.otherOrders)}</Alert>
      )}
      <Switch
        label={t(($) => $.settings.wonDeals.switchLabel)}
        checked={since !== null}
        disabled={!canManage || mutation.isPending}
        onChange={(event) => {
          if (event.currentTarget.checked) {
            save(true)
            return
          }
          confirm({
            title: t(($) => $.settings.wonDeals.turnOffTitle),
            description: t(($) => $.settings.wonDeals.turnOffDescription),
            confirmLabel: t(($) => $.settings.wonDeals.turnOff),
            onConfirm: () => save(false),
          })
        }}
      />
      {!deals.arriving && (
        <Alert color="yellow">
          {canManage
            ? t(($) => $.settings.wonDeals.notArriving)
            : t(($) => $.settings.wonDeals.notArrivingAsk)}
        </Alert>
      )}
      {since !== null && (
        <Text variant="description" size="sm">
          {t(($) => $.settings.wonDeals.since, { since: formatDateTime(since) })}
        </Text>
      )}
      {deals.withoutOrder > 0 && (
        <Text variant="description" size="sm">
          {t(($) => $.settings.wonDeals.withoutOrder, { count: deals.withoutOrder })}
        </Text>
      )}
    </Stack>
  )
}
