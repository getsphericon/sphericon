import type {
  SiteAnalyticsChannel,
  SiteAnalyticsRevenuePeriod,
} from '../generated/site-orval/models.ts'

// creditedOf is what a period credited through the Channel, zero when its split names none.
export const creditedOf = (period: SiteAnalyticsRevenuePeriod, channel: SiteAnalyticsChannel) =>
  Number(period.creditedByChannel.find((part) => part.channel === channel)?.credited ?? 0)
