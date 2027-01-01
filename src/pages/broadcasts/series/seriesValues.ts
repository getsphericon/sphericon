import type { SiteUpdateSmsBroadcastSeriesInput } from '../../../generated/site-orval/models.ts'

// What every Channel's series holds besides its content, as its form holds it: its name, and its
// definition's audience, Topic, Integration, schedule and feed (ADR 0135).
type SeriesBasics = Pick<SiteUpdateSmsBroadcastSeriesInput, 'name'> &
  Omit<SiteUpdateSmsBroadcastSeriesInput['definition'], 'content'>

// The shape the form's parts are typed by: a blank series, sent every Monday morning.
export const blankSeriesDefinition: Omit<SeriesBasics, 'name'> = {
  schedule: { recurrence: 'weekly', localTime: '09:00', weekdays: ['monday'], dayOfMonth: null },
  feedUrl: null,
  maxItems: 10,
  segmentId: null,
  topicId: null,
  integrationId: null,
}
export const blankSeries: SeriesBasics = { name: '', ...blankSeriesDefinition }

// Where a Channel's form holds them.
export const SERIES_FIELDS = {
  name: 'name',
  segmentId: 'definition.segmentId',
  topicId: 'definition.topicId',
  integrationId: 'definition.integrationId',
  schedule: 'definition.schedule',
  feedUrl: 'definition.feedUrl',
  maxItems: 'definition.maxItems',
} as const
