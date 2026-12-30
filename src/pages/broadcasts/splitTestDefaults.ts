import type { SiteSplitTestDefaults, WinnerMetric } from '../../generated/site-orval/models.ts'

// How many hours a Split test lasts by default, by its Winner metric, itself the default one while
// none is chosen (ADR 0152).
export function defaultHours(defaults: SiteSplitTestDefaults, metric: WinnerMetric | null): number {
  const byMetric: Record<WinnerMetric, number> = {
    click_rate: defaults.testDuration.onClickRate,
    revenue_per_recipient: defaults.testDuration.onRevenue,
  }
  return byMetric[metric ?? defaults.winnerMetric]
}

// The test duration once the Winner metric becomes `metric`: a duration that is a metric's default
// becomes the new one's, and one the author set of their own stays. An empty one stays empty, which
// takes the default.
export function hoursAfterMetric(
  hours: number | null,
  defaults: SiteSplitTestDefaults,
  metric: WinnerMetric | null,
): number | null {
  const ofAMetric = hours !== null && Object.values(defaults.testDuration).includes(hours)
  return ofAMetric ? defaultHours(defaults, metric) : hours
}
