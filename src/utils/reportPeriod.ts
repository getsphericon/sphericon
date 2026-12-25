import { z } from 'zod'

import { SiteAnalyticsRange as zSiteAnalyticsRange } from '../generated/site-orval/forms.ts'
import { SiteAnalyticsRange } from '../generated/site-orval/models.ts'
import { daysBetween } from './datetime.ts'

// The Report days a report is read over, as its request names them: a range that ends today,
// whichever day that is, or two dates, both included.
export type ReportPeriod = { range: SiteAnalyticsRange } | { from: string; to: string }

// The period of the analytics section when its URL names none.
export const DEFAULT_ANALYTICS_RANGE = SiteAnalyticsRange['7d']

// The one period the Workspace overview shows (ADR 0394): any other dates are read in the analytics
// section.
export const OVERVIEW_PERIOD = { range: SiteAnalyticsRange['30d'] } as const satisfies ReportPeriod

// The period an Automation's report opens with.
export const DEFAULT_AUTOMATION_PERIOD: ReportPeriod = { range: SiteAnalyticsRange['30d'] }

export const RANGE_DAYS: Record<SiteAnalyticsRange, number> = { '7d': 7, '30d': 30, '90d': 90 }

const calendarDay = z.iso.date().optional().catch(undefined)

// reportPeriodSearch is the search params a route holds its period in; an unreadable range is the
// default, which the route's URLs leave out (it strips it).
export function reportPeriodSearch(defaultRange: SiteAnalyticsRange) {
  return z.object({
    range: zSiteAnalyticsRange.default(defaultRange).catch(defaultRange),
    from: calendarDay,
    to: calendarDay,
  })
}

// reportPeriodOf is the period a route's search names: its dates when it has both, or its range.
export function reportPeriodOf(search: {
  range: SiteAnalyticsRange
  from?: string | undefined
  to?: string | undefined
}): ReportPeriod {
  return search.from !== undefined && search.to !== undefined
    ? { from: search.from, to: search.to }
    : { range: search.range }
}

// periodSearch is the search params that name the period and no other one.
export function periodSearch(period: ReportPeriod) {
  return { range: undefined, from: undefined, to: undefined, ...period }
}

// periodDays is how many Report days the period has, and so the period before it.
export function periodDays(period: ReportPeriod): number {
  return 'range' in period ? RANGE_DAYS[period.range] : daysBetween(period.from, period.to)
}
