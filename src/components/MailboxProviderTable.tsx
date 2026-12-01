import { Stack, Text, Title } from '@mantine/core'
import { DataTable } from 'mantine-datatable'
import { useTranslation } from 'react-i18next'

import type { MailboxProviderFigures, RateTriple } from '../generated/site/types.gen.ts'
import { useFormat } from '../hooks/useFormat.ts'
import type { FieldColumn } from '../utils/tableColumns.ts'

// A rate over the counts it is made of, so a small row reads as small: no floor (ADR 0185).
function RateCell({ rate }: { rate: RateTriple }) {
  const { formatRate } = useFormat()
  return (
    <Stack gap={0} align="flex-end">
      <Text size="sm">{formatRate(rate.rate)}</Text>
      <Text size="xs" c="dimmed">
        {`${rate.numerator} / ${rate.denominator}`}
      </Text>
    </Stack>
  )
}

// MailboxProviderTable is the email messages split by the Mailbox provider of their recipient
// domain (ADR 0185): one row per provider, then the domains not yet looked up. The complaint rate
// shows only where the provider reports complaints; elsewhere it is a dash, never 0. With no
// message sent there is nothing to split, and no table: a row of zeros per provider says nothing.
export function MailboxProviderTable({ rows }: { rows: MailboxProviderFigures[] }) {
  const { t } = useTranslation()
  const { formatRate } = useFormat()
  if (rows.every((row) => row.delivered.denominator === 0)) {
    return null
  }
  return (
    <Stack gap="xs">
      <Title order={3}>{t(($) => $.mailboxProviders.title)}</Title>
      <Text size="sm" c="dimmed">
        {t(($) => $.mailboxProviders.note)}
      </Text>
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
            render: (row) => row.delivered.denominator,
          },
          {
            accessor: 'delivered',
            title: t(($) => $.mailboxProviders.columns.delivered),
            textAlign: 'right',
            render: (row) => <RateCell rate={row.delivered} />,
          },
          {
            accessor: 'bounced',
            title: t(($) => $.mailboxProviders.columns.bounced),
            textAlign: 'right',
            render: (row) => <RateCell rate={row.bounced} />,
          },
          {
            accessor: 'clicked',
            title: t(($) => $.mailboxProviders.columns.clicked),
            textAlign: 'right',
            render: (row) => <RateCell rate={row.clicked} />,
          },
          {
            accessor: 'complainedCount',
            title: t(($) => $.mailboxProviders.columns.complaints),
            textAlign: 'right',
          } satisfies FieldColumn<MailboxProviderFigures>,
          {
            accessor: 'complaintRate',
            title: t(($) => $.mailboxProviders.columns.complaintRate),
            textAlign: 'right',
            render: (row) =>
              row.complaintRate === null ? formatRate(null) : <RateCell rate={row.complaintRate} />,
          },
        ]}
      />
    </Stack>
  )
}
