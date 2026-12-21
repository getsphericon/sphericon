import { Card, Stat, Text } from '@mantine/core'
import { useId } from 'react'
import { useTranslation } from 'react-i18next'

import type { RevenuePerRecipient } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { minutesUntil } from '../utils/datetime.ts'

// A Revenue per recipient (ADR 0191) as every screen shows it, the one reader of its value
// (ast-grep revenue-per-recipient-value): in the Reporting currency with its minor unit, a hyphen
// when there is no value (no Reporting currency, or no tracked message), never a zero it did not
// count, and while the Attribution window of its last tracked message is open, that it still accrues
// and until when.
export function RevenuePerRecipientFigure({ figure }: { figure: RevenuePerRecipient }) {
  const { t } = useTranslation()
  const { formatMoney, formatDate } = useFormat()
  const { value, reportingCurrency, creditClosesAt } = figure
  const shown =
    value === null || reportingCurrency === null ? '-' : formatMoney(value, reportingCurrency)
  const accruing = creditClosesAt !== null && minutesUntil(creditClosesAt) > 0
  return (
    <>
      <span>{shown}</span>
      {accruing ? (
        <Text component="span" display="block" size="xs" c="dimmed" fw={400}>
          {t(($) => $.messageRevenue.stillAccruing, { date: formatDate(creditClosesAt) })}
        </Text>
      ) : null}
    </>
  )
}

// The figure on a report, as a card beside its revenue (StatCard's look). A period's card names its
// basis in its label and, like a StatCard's comparison, shows the previous period's figure under it.
// Like a StatCard, it is an article named by its label.
export function RevenuePerRecipientCard({
  figure,
  label,
  comparison,
}: {
  figure: RevenuePerRecipient
  label?: string
  comparison?: { label: string; figure: RevenuePerRecipient }
}) {
  const { t } = useTranslation()
  const labelId = useId()
  return (
    <Card component="article" withBorder padding="md" aria-labelledby={labelId}>
      <Stat size="xs">
        <Stat.Label id={labelId} tt="uppercase">
          {label ?? t(($) => $.messageRevenue.perRecipient)}
        </Stat.Label>
        <Stat.Value>
          <div>
            <RevenuePerRecipientFigure figure={figure} />
          </div>
        </Stat.Value>
        {comparison === undefined ? null : (
          <Text component="div" size="xs" c="dimmed">
            {comparison.label}: <RevenuePerRecipientFigure figure={comparison.figure} />
          </Text>
        )}
      </Stat>
    </Card>
  )
}
