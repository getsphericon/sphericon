import { Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { MailboxProviderFigures, RateTriple } from '../generated/site/types.gen.ts'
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
// inWindow is set where the table sits under the Sending domains' rates of a window: its rows are
// the messages sent in the window, which the note then sets apart from those rates.
export function MailboxProviderTable({
  rows,
  inWindow = false,
}: {
  rows: MailboxProviderFigures[]
  inWindow?: boolean
}) {
  const { t } = useTranslation()
  const { formatNumber, formatRate } = useFormat()
  if (rows.every((row) => row.delivered.denominator === 0)) {
    return null
  }
  return (
    <Stack gap="xs">
      <Title order={3}>{t(($) => $.mailboxProviders.title)}</Title>
      <Text size="sm" c="dimmed">
        {t(($) => $.mailboxProviders.note)}
      </Text>
      {inWindow && (
        <Text size="sm" c="dimmed">
          {t(($) => $.mailboxProviders.windowNote)}
        </Text>
      )}
      <DataTable
        withTableBorder
        highlightOnHover
        records={rows}
        idAccessor={(row) => row.provider ?? 'notLookedUp'}
        columns={[
          {
            accessor: 'provider',
            title: t(($) => $.mailboxProviders.columns.provider),
            render: ({ provider }) =>
              provider === null
                ? t(($) => $.mailboxProviders.notLookedUp)
                : t(($) => $.mailboxProviders.provider[provider]),
          },
          {
            accessor: 'sent',
            title: t(($) => $.mailboxProviders.columns.sent),
            textAlign: 'right',
            render: (row) => formatNumber(row.delivered.denominator),
          },
          {
            accessor: 'delivered',
            title: t(($) => $.mailboxProviders.columns.delivered),
            textAlign: 'right',
            render: (row) => <ProviderRate rate={row.delivered} />,
          },
          {
            accessor: 'bounced',
            title: t(($) => $.mailboxProviders.columns.bounced),
            textAlign: 'right',
            render: (row) => <ProviderRate rate={row.bounced} />,
          },
          {
            accessor: 'clicked',
            title: t(($) => $.mailboxProviders.columns.clicked),
            textAlign: 'right',
            render: (row) => <ProviderRate rate={row.clicked} />,
          },
          {
            accessor: 'complainedCount',
            title: t(($) => $.mailboxProviders.columns.complaints),
            textAlign: 'right',
            render: (row) => formatNumber(row.complainedCount),
          },
          {
            accessor: 'complaintRate',
            title: t(($) => $.mailboxProviders.columns.complaintRate),
            textAlign: 'right',
            render: (row) =>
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
