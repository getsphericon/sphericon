import { SiteAnalyticsRange as zSiteAnalyticsRange } from '../generated/site-orval/forms.ts'
import { SiteAnalyticsRange } from '../generated/site-orval/models.ts'

// The window of the analytics section when its URL names none.
export const DEFAULT_ANALYTICS_RANGE = SiteAnalyticsRange['7d']

// The `range` search param of the analytics section; an unreadable value is the default, which the
// section's URLs leave out (its route strips it).
export const analyticsRangeParam = zSiteAnalyticsRange
  .default(DEFAULT_ANALYTICS_RANGE)
  .catch(DEFAULT_ANALYTICS_RANGE)

// The period of the Workspace overview when its URL names none.
export const DEFAULT_OVERVIEW_RANGE = SiteAnalyticsRange['30d']

// The `range` search param of the overview, its default left out as the analytics one is.
export const overviewRangeParam = zSiteAnalyticsRange
  .default(DEFAULT_OVERVIEW_RANGE)
  .catch(DEFAULT_OVERVIEW_RANGE)
