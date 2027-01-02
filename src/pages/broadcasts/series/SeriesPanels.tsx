import { Group, Radio, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { InlineHint } from '../../../components/InlineHint.tsx'
import { WeekdaysControl } from '../../../components/WeekdaysControl.tsx'
import { withFieldGroup } from '../../../forms/useAppForm.ts'
import {
  BroadcastSeriesDayOfMonthMax,
  BroadcastSeriesDayOfMonthMin,
  BroadcastSeriesMaxItemsMax,
  BroadcastSeriesMaxItemsMin,
} from '../../../generated/site-orval/forms.ts'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { blankSeries } from './seriesValues.ts'

// When a series sends: chosen weekdays, or a day of the month, at a time on the Workspace's clock. The
// other recurrence's days are blank, as the contract writes a schedule.
export const SeriesSchedulePanel = withFieldGroup({
  defaultValues: blankSeries.schedule,
  render: function Render({ group }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const zone = useQuery(workspaceOptions(workspaceId)).data?.timezone
    const recurrence = useSelector(group.store, (state) => state.values.recurrence)
    return (
      <Stack gap="sm">
        <group.AppField
          name="recurrence"
          listeners={{
            onChange: ({ value }) => {
              const monthly = value === 'monthly'
              group.setFieldValue('weekdays', monthly ? [] : ['monday'])
              group.setFieldValue('dayOfMonth', monthly ? 1 : null)
            },
          }}
        >
          {(field) => (
            <field.RadioGroupField label={t(($) => $.broadcastSeries.schedule.recurrenceLabel)}>
              <Stack gap="xs" mt="xs">
                <Radio value="weekly" label={t(($) => $.broadcastSeries.schedule.weekly)} />
                <Radio value="monthly" label={t(($) => $.broadcastSeries.schedule.monthly)} />
              </Stack>
            </field.RadioGroupField>
          )}
        </group.AppField>
        {recurrence === 'weekly' ? (
          <group.AppField name="weekdays">
            {() => <WeekdaysControl label={t(($) => $.broadcastSeries.schedule.weekdaysLabel)} />}
          </group.AppField>
        ) : (
          <group.AppField name="dayOfMonth">
            {(field) => (
              <field.NumberField
                label={t(($) => $.broadcastSeries.schedule.dayOfMonthLabel)}
                description={t(($) => $.broadcastSeries.schedule.dayOfMonthHint)}
                min={BroadcastSeriesDayOfMonthMin}
                max={BroadcastSeriesDayOfMonthMax}
                allowDecimal={false}
              />
            )}
          </group.AppField>
        )}
        <group.AppField name="localTime">
          {(field) => (
            <field.TimeField
              label={t(($) => $.broadcastSeries.schedule.timeLabel)}
              {...(zone !== undefined && {
                description: t(($) => $.broadcasts.scheduleZone, { zone }),
              })}
            />
          )}
        </group.AppField>
      </Stack>
    )
  },
})

// What a series sends: the feed, and the most items an issue takes. Whoever controls the feed writes
// what the next issue links to, and nobody approves it first, so that is said beside the address.
export const SeriesFeedPanel = withFieldGroup({
  defaultValues: { feedUrl: blankSeries.feedUrl, maxItems: blankSeries.maxItems },
  render: function Render({ group }) {
    const { t } = useTranslation()
    return (
      <Stack gap="sm">
        <group.AppField name="feedUrl">
          {(field) => (
            <field.NullableTextField
              type="url"
              label={t(($) => $.broadcastSeries.feed.urlLabel)}
              description={t(($) => $.broadcastSeries.feed.urlDescription)}
              placeholder="https://blog.example.com/feed.xml"
            />
          )}
        </group.AppField>
        <InlineHint>{t(($) => $.broadcastSeries.feed.controlWarning)}</InlineHint>
        <Group>
          <group.AppField name="maxItems">
            {(field) => (
              <field.NumberField
                label={t(($) => $.broadcastSeries.feed.maxItemsLabel)}
                description={t(($) => $.broadcastSeries.feed.maxItemsDescription)}
                min={BroadcastSeriesMaxItemsMin}
                max={BroadcastSeriesMaxItemsMax}
                allowDecimal={false}
              />
            )}
          </group.AppField>
        </Group>
        <InlineHint>{t(($) => $.broadcastSeries.feed.firstPublishHint)}</InlineHint>
      </Stack>
    )
  },
})
