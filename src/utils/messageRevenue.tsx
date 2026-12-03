import type { ReactElement } from 'react'

import { RevenuePerRecipientFigure } from '../components/RevenuePerRecipientFigure.tsx'
import type { MessageRevenue, RevenuePerRecipient } from '../generated/site/types.gen.ts'
import { formatMoney } from './money.ts'

// The net revenue credited to a Broadcast or an Automation, formatted in the Reporting currency.
// Null while the currency is unset: there is no figure to show then, not a zero.
export function formatMessageRevenue(revenue: MessageRevenue, locale: string): string | null {
  if (revenue.reportingCurrency === null) {
    return null
  }
  return formatMoney(revenue.amount, revenue.reportingCurrency, locale)
}

// The Orders, Revenue and Revenue per recipient cells of a list row: a hyphen, the empty value of
// docs/standards/ui.md, while the Reporting currency is unset (or the row has no revenue), so a
// table never shows a zero it did not count. The Revenue per recipient is drawn by its one
// component, which shows its own hyphen.
export function messageRevenueCells(
  figures: { revenue?: MessageRevenue; revenuePerRecipient?: RevenuePerRecipient },
  locale: string,
): {
  orders: number | '-'
  revenue: string
  perRecipient: ReactElement
} {
  const { revenue, revenuePerRecipient } = figures
  const perRecipient = <RevenuePerRecipientFigure figure={revenuePerRecipient} />
  const formatted = revenue ? formatMessageRevenue(revenue, locale) : null
  if (!revenue || formatted === null) {
    return { orders: '-', revenue: '-', perRecipient }
  }
  return { orders: revenue.orders, revenue: formatted, perRecipient }
}
