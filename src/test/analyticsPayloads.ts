import type {
  SiteAnalyticsChannelFigures,
  SiteAnalyticsChannelPoint,
  SiteAnalyticsOverview,
  SiteAnalyticsOverviewChannel,
  SiteAnalyticsPeriod,
  SiteAnalyticsRevenue,
  SiteAnalyticsRevenuePeriod,
} from '../generated/site-orval/models.ts'

// dates is a period, or a point of a series, from its first Report day to its last.
const dates = (from: string, to: string) => ({ from, to })

const revenuePeriod: SiteAnalyticsRevenuePeriod = {
  ...dates('2026-10-02', '2026-10-31'),
  total: 0,
  credited: 0,
  orders: 0,
  creditedOrders: 0,
  creditedByChannel: [
    { channel: 'email', credited: 0, creditedOrders: 0 },
    { channel: 'telegram', credited: 0, creditedOrders: 0 },
    { channel: 'sms', credited: 0, creditedOrders: 0 },
  ],
  otherCurrencyOrders: [],
}

export const revenue: SiteAnalyticsRevenue = {
  reportingCurrency: 'USD',
  firstOrderAt: '2026-10-01T10:00:00Z',
  current: revenuePeriod,
  previous: { ...revenuePeriod, ...dates('2026-09-02', '2026-10-01') },
  series: [],
}

// withRevenue is the revenue with the given figures of the current and the previous period.
export const withRevenue = (
  current: Partial<SiteAnalyticsRevenuePeriod>,
  previous: Partial<SiteAnalyticsRevenuePeriod> = {},
): SiteAnalyticsRevenue => ({
  ...revenue,
  current: { ...revenue.current, ...current },
  previous: { ...revenue.previous, ...previous },
})

export const period: SiteAnalyticsPeriod = { ...dates('2026-10-02', '2026-10-31'), newContacts: 0 }

const nothing: SiteAnalyticsChannelFigures = {
  sent: 0,
  tracked: 0,
  clicked: 0,
  clickRate: 0,
  unsubscribed: 0,
  revenuePerRecipient: {
    reportingCurrency: null,
    amount: 0,
    trackedMessages: 0,
    value: null,
    creditClosesAt: null,
  },
}

const days: SiteAnalyticsChannelPoint[] = [
  { ...dates('2026-10-30', '2026-10-30'), sent: 0, clicked: 0 },
  { ...dates('2026-10-31', '2026-10-31'), sent: 0, clicked: 0 },
]

// row is a Channel's row with the given figures of the range and of the period before.
export const row = (
  channel: SiteAnalyticsOverviewChannel['channel'],
  current: Partial<SiteAnalyticsChannelFigures> = {},
  previous: Partial<SiteAnalyticsChannelFigures> = {},
): SiteAnalyticsOverviewChannel => ({
  channel,
  current: { ...nothing, ...current },
  previous: { ...nothing, ...previous },
  timeseries: days,
})

export const overview: SiteAnalyticsOverview = {
  contacts: { total: 0 },
  automations: { total: 0, active: 0, runsActive: 0, runsCompleted: 0 },
  current: period,
  previous: { ...period, ...dates('2026-09-02', '2026-10-01') },
  channels: [],
  totals: {
    current: { sent: 0, tracked: 0, clicked: 0, unsubscribed: 0 },
    previous: { sent: 0, tracked: 0, clicked: 0, unsubscribed: 0 },
  },
}
