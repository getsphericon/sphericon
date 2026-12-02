import { SiteAnalyticsRange } from '../generated/site/types.gen.ts'
import { zSiteAnalyticsRange } from '../generated/site/zod.gen.ts'

// The window of the analytics section when its URL names none.
export const DEFAULT_ANALYTICS_RANGE = SiteAnalyticsRange['7D']

// The `range` search param of the analytics section. The default window is the absent param: a URL
// that names it, like one with an unreadable value, drops the param.
export const analyticsRangeParam = zSiteAnalyticsRange
  .exclude([DEFAULT_ANALYTICS_RANGE])
  .optional()
  .catch(undefined)

// The period of the Workspace overview when its URL names none.
export const DEFAULT_OVERVIEW_RANGE = SiteAnalyticsRange['30D']

// The `range` search param of the overview, the default period left out as the analytics one is.
export const overviewRangeParam = zSiteAnalyticsRange
  .exclude([DEFAULT_OVERVIEW_RANGE])
  .optional()
  .catch(undefined)

// The search of a link into the analytics section that carries a window: the default one is left
// out of the URL.
export function analyticsSearch(range: SiteAnalyticsRange | undefined) {
  return { range: range === DEFAULT_ANALYTICS_RANGE ? undefined : range }
}
