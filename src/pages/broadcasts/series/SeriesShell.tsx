import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { withFieldGroup } from '../../../forms/useAppForm.ts'
import { BASICS, BroadcastShell, shellProps } from '../BroadcastForm.tsx'
import { SeriesFeedPanel, SeriesSchedulePanel } from './SeriesPanels.tsx'
import { blankSeries } from './seriesValues.ts'
import { useSeriesScheduleText } from './useSeriesScheduleText.ts'

// What every Channel's series editor shares (ADR 0135, ADR 0210): a Broadcast's checklist, with the
// series' feed and schedule in the place of a Broadcast's Send, then the message. A form renders it
// with `fields={SERIES_FIELDS}`.
export const SeriesShell = withFieldGroup({
  defaultValues: blankSeries,
  props: shellProps,
  render: function Render({ group, rows, children, ...shell }) {
    const { t } = useTranslation()
    const scheduleText = useSeriesScheduleText()
    const feedUrl = useSelector(group.store, (state) => state.values.feedUrl)
    const schedule = useSelector(group.store, (state) => state.values.schedule)
    const scheduled =
      schedule.localTime !== '' && (schedule.weekdays.length > 0 || schedule.dayOfMonth !== null)
    return (
      <BroadcastShell
        form={group}
        fields={BASICS}
        {...shell}
        rows={[
          {
            value: 'feed',
            label: t(($) => $.broadcastSeries.checklist.feed),
            summary: feedUrl ?? t(($) => $.broadcastSeries.checklist.feedEmpty),
            done: feedUrl !== null,
            form: group.form,
            fields: [group.getFormFieldName('feedUrl'), group.getFormFieldName('maxItems')],
            panel: (
              <SeriesFeedPanel form={group} fields={{ feedUrl: 'feedUrl', maxItems: 'maxItems' }} />
            ),
          },
          {
            value: 'schedule',
            label: t(($) => $.broadcastSeries.checklist.schedule),
            summary: scheduled
              ? scheduleText(schedule)
              : t(($) => $.broadcastSeries.checklist.scheduleEmpty),
            done: scheduled,
            form: group.form,
            fields: [
              group.getFormFieldName('schedule'),
              group.getFormFieldName('schedule.recurrence'),
              group.getFormFieldName('schedule.weekdays'),
              group.getFormFieldName('schedule.dayOfMonth'),
              group.getFormFieldName('schedule.localTime'),
            ],
            panel: <SeriesSchedulePanel form={group} fields="schedule" />,
          },
          ...(rows ?? []),
        ]}
      >
        {children}
      </BroadcastShell>
    )
  },
})
