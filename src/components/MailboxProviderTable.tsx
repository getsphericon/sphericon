import { Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { MailboxProviderFigures, RateTriple } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { DataTable } from './DataTable.tsx'
import { RateCell } from './RateCell.tsx'

// A row's rate over its counts, aligned with its column's numbers. The rows have no floor (ADR
// 0185): a rate is undefined only where nothing was counted.
function ProviderRate({ rate }: { rate: RateTriple }) {
  const { formatNumber, formatRate } = useFormat()
  return (
    <RateCell
      counts={rate}
      formatNumber={formatNumber}
      rate={formatRate(rate.rate)}
      align="flex-end"
    />
  )
}

// MailboxProviderTable is the email messages split by the Mailbox provider of their recipient
// domain (ADR 0185): one row per provider, then the domains not yet looked up. The complaint rate
// shows only where the provider reports complaints; elsewhere it is a dash, never 0. With no
// message sent there is nothing to split, and no table: a row of zeros per provider says nothing.
// Without its title where a tab already names it.
export function MailboxProviderTable({
  rows,
  withTitle = true,
}: {
  rows: MailboxProviderFigures[]
  withTitle?: boolean
}) {
  const { t } = useTranslation()
  const { formatNumber, formatRate } = useFormat()
  if (rows.every((row) => row.delivered.denominator === 0)) {
    return null
  }
  return (
    <Stack gap="xs">
      {withTitle && <Title order={2}>{t(($) => $.mailboxProviders.title)}</Title>}
      <Text size="sm" c="dimmed">
        {t(($) => $.mailboxProviders.note)}
      </Text>
      <DataTable
        rowClick="none"
        withTableBorder
        data={rows}
        getRowId={(row) => row.provider ?? 'notLookedUp'}
        columns={[
          {
            id: 'provider',
            header: t(($) => $.mailboxProviders.columns.provider),
            cell: ({
              row: {
                original: { provider },
              },
            }) =>
              provider === null
                ? t(($) => $.mailboxProviders.notLookedUp)
                : t(($) => $.mailboxProviders.provider[provider]),
          },
          {
            id: 'sent',
            header: t(($) => $.mailboxProviders.columns.sent),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => formatNumber(row.delivered.denominator),
          },
          {
            id: 'unconfirmedCount',
            header: t(($) => $.mailboxProviders.columns.unconfirmed),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => formatNumber(row.unconfirmedCount),
          },
          {
            id: 'delivered',
            header: t(($) => $.mailboxProviders.columns.delivered),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => <ProviderRate rate={row.delivered} />,
          },
          {
            id: 'bounced',
            header: t(($) => $.mailboxProviders.columns.bounced),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => <ProviderRate rate={row.bounced} />,
          },
          {
            id: 'clicked',
            header: t(($) => $.mailboxProviders.columns.clicked),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => <ProviderRate rate={row.clicked} />,
          },
          {
            id: 'complainedCount',
            header: t(($) => $.mailboxProviders.columns.complaints),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => formatNumber(row.complainedCount),
          },
          {
            id: 'complaintRate',
            header: t(($) => $.mailboxProviders.columns.complaintRate),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) =>
              row.complaintRate === null ? (
                formatRate(null)
              ) : (
                <ProviderRate rate={row.complaintRate} />
              ),
          },
        ]}
      />
    </Stack>
  )
}
