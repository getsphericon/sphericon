import type { MessageRevenue } from '../generated/site-orval/models.ts'
import { formatMoney } from './money.ts'

// The net revenue credited to a Broadcast or an Automation, formatted in the Reporting currency.
// Null while the currency is unset: there is no figure to show then, not a zero.
export function formatMessageRevenue(revenue: MessageRevenue, locale: string): string | null {
  if (revenue.reportingCurrency === null) {
    return null
  }
  return formatMoney(revenue.amount, revenue.reportingCurrency, locale)
}
