import { expect, test } from 'vitest'

import type { SiteSplitTestDefaults } from '../../generated/site-orval/models.ts'
import { defaultHours, hoursAfterMetric } from './splitTestDefaults.ts'

const DEFAULTS: SiteSplitTestDefaults = {
  testShare: 20,
  winnerMetric: 'click_rate',
  testDuration: { onClickRate: 4, onRevenue: 24 },
}

test.for([
  { metric: null, hours: 4 },
  { metric: 'click_rate', hours: 4 },
  { metric: 'revenue_per_recipient', hours: 24 },
] as const)('a test picked by $metric lasts $hours hours by default', ({ metric, hours }) => {
  expect(defaultHours(DEFAULTS, metric)).toBe(hours)
})

test.for([
  {
    name: 'the old default becomes the new one',
    hours: 4,
    metric: 'revenue_per_recipient',
    after: 24,
  },
  { name: 'no metric is the default one', hours: 24, metric: null, after: 4 },
  { name: 'a duration of the author stays', hours: 10, metric: 'revenue_per_recipient', after: 10 },
  { name: 'an empty one stays empty', hours: null, metric: 'revenue_per_recipient', after: null },
] as const)('on a change of the metric $name', ({ hours, metric, after }) => {
  expect(hoursAfterMetric(hours, DEFAULTS, metric)).toBe(after)
})
