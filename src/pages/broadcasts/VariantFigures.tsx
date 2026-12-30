import { Badge, Button, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { OpenFigure } from '../../components/openFigure/OpenFigure.tsx'
import { ResultCreditNote } from '../../components/results/ResultCreditNote.tsx'
import { StillCounting } from '../../components/results/StillCounting.tsx'
import { RevenuePerRecipientFigure } from '../../components/RevenuePerRecipientFigure.tsx'
import type {
  BroadcastVariantFigures,
  SiteBroadcastFields,
  SiteBroadcastState,
} from '../../generated/site-orval/models.ts'
import { useSiteBroadcastsPickWinner } from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { variantLetter } from '../../utils/broadcastVariant.ts'
import { formatMessageRevenue } from '../../utils/messageRevenue.ts'
import { splitTestStanding } from './splitTestStanding.ts'

type TestedBroadcast = SiteBroadcastState & Pick<SiteBroadcastFields, 'name'>

// The figures of each Variant of a Split test, beside the Broadcast's totals (ADR 0152): when the
// test ends, which Variant won or that none did significantly, and the pick by hand, which is final.
// While the test runs nothing is said of significance, and of a Result nothing is ever said of it
// (ADR 0404).
export function VariantFigures({
  broadcast,
  variants,
}: {
  broadcast: TestedBroadcast
  variants: BroadcastVariantFigures[]
}) {
  const { t } = useTranslation()
  const { formatNumber, formatPercent, formatRate, formatZonedDateTime, locale } = useFormat()
  const { workspaceId } = workspaceRoute.useParams()
  const actionFeedback = useMutationFeedback()
  const confirm = useConfirmation()
  const pick = useSiteBroadcastsPickWinner({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.broadcastWinnerPicked)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastPickWinnerErrorTitle),
        ),
    },
  })
  const rows = variants.map((figures, index) => ({ ...figures, letter: variantLetter(index) }))
  // Every Variant has every Result of the list, in its order.
  const results = variants[0]?.results ?? []
  const { outcome, named, window } = splitTestStanding(
    broadcast,
    rows.map((row) => row.variantId),
  )

  const pickWinner = (variantId: string, letter: string) =>
    confirm({
      title: t(($) => $.broadcasts.splitTest.pick.title),
      name: broadcast.name,
      description: t(($) => $.broadcasts.splitTest.pick.description, { letter }),
      confirmLabel: t(($) => $.broadcasts.splitTest.pick.confirm),
      onConfirm: () => pick.mutate({ workspaceId, broadcastId: broadcast.id, data: { variantId } }),
    })

  return (
    <Stack gap="xs">
      {outcome !== null && (
        <Text size="sm">
          {t(($) => $.broadcasts.splitTest.verdict[outcome.verdict], {
            letter: variantLetter(outcome.place),
          })}
        </Text>
      )}
      {window !== null && (
        <Text size="sm">
          {window.ended
            ? t(($) => $.broadcasts.splitTest.testEnded, { date: formatZonedDateTime(window.at) })
            : t(($) => $.broadcasts.splitTest.testEnds, { date: formatZonedDateTime(window.at) })}
        </Text>
      )}
      <DataTable
        rowClick="none"
        withTableBorder
        data={rows}
        getRowId={(row) => row.variantId}
        columns={[
          {
            id: 'variant',
            header: t(($) => $.broadcasts.splitTest.columns.variant),
            cell: ({ row: { original: row } }) => (
              <Group gap="xs">
                <Text size="sm">
                  {t(($) => $.broadcasts.splitTest.variant, { letter: row.letter })}
                </Text>
                {row.variantId === named && (
                  <Badge>{t(($) => $.broadcasts.splitTest.winner)}</Badge>
                )}
              </Group>
            ),
          },
          {
            id: 'sent',
            header: t(($) => $.broadcasts.splitTest.columns.sent),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => formatNumber(row.sentCount),
          },
          {
            id: 'opens',
            header: t(($) => $.broadcasts.splitTest.columns.openRate),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) =>
              row.openRate === null ? '-' : <OpenFigure figure={row.openRate} percent compact />,
          },
          {
            id: 'clicks',
            header: t(($) => $.broadcasts.splitTest.columns.clickRate),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => formatPercent(row.clickRate),
          },
          {
            id: 'unsubscribes',
            header: t(($) => $.broadcasts.splitTest.columns.unsubscribes),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => formatNumber(row.unsubscribedCount),
          },
          {
            id: 'revenue',
            header: t(($) => $.broadcasts.splitTest.columns.revenue),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => formatMessageRevenue(row.revenue, locale) ?? '-',
          },
          {
            id: 'revenuePerRecipient',
            header: t(($) => $.messageRevenue.perRecipient),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => (
              <RevenuePerRecipientFigure figure={row.revenuePerRecipient} />
            ),
          },
          ...results.map(({ resultId, name, counting }) => ({
            id: resultId,
            header: () => (
              <>
                {name}
                <StillCounting counting={counting} />
              </>
            ),
            meta: { align: 'end' as const },
            cell: ({ row: { original: row } }: { row: { original: (typeof rows)[number] } }) => {
              const figure = row.results.find((result) => result.resultId === resultId)
              return figure === undefined ? (
                '-'
              ) : (
                <>
                  <Text size="sm">{formatNumber(figure.count)}</Text>
                  <Text size="xs" c="dimmed">
                    {formatRate(figure.rate)} {t(($) => $.broadcastReport.base.tracked)}
                  </Text>
                </>
              )
            },
          })),
          ...(broadcast.winnerPickable
            ? [
                {
                  id: 'pick',
                  header: t(($) => $.broadcasts.splitTest.columns.pick),
                  cell: ({
                    row: { original: row },
                  }: {
                    row: { original: (typeof rows)[number] }
                  }) => (
                    <Button
                      variant="default"
                      size="compact-sm"
                      loading={pick.isPending}
                      onClick={() => pickWinner(row.variantId, row.letter)}
                    >
                      {t(($) => $.broadcasts.splitTest.pick.action, { letter: row.letter })}
                    </Button>
                  ),
                },
              ]
            : []),
        ]}
      />
      {results.length > 0 && (
        <>
          <Text size="sm">{t(($) => $.broadcasts.splitTest.noWinnerByResult)}</Text>
          <ResultCreditNote />
        </>
      )}
    </Stack>
  )
}
