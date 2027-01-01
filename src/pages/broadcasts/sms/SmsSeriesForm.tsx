import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { SmsContentEditor } from '../../../components/sms/SmsContentEditor.tsx'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import { SiteUpdateSmsBroadcastSeriesInput as zSiteUpdateSmsBroadcastSeriesInput } from '../../../generated/site-orval/forms.ts'
import { FEED_TAGS } from '../../../utils/mergeTags.ts'
import { checklistProps } from '../BroadcastForm.tsx'
import { SenderSelect } from '../SenderSelect.tsx'
import { SeriesShell } from '../series/SeriesShell.tsx'
import { blankSeriesDefinition, SERIES_FIELDS } from '../series/seriesValues.ts'
import { useBroadcastSender } from '../useBroadcastSender.ts'

// An SMS series' edit form holds the series as SMS's endpoint reads it (ADR 0203, ADR 0210).
export type SmsSeriesValues = z.input<typeof zSiteUpdateSmsBroadcastSeriesInput>

const blankSmsSeries: SmsSeriesValues = {
  name: '',
  definition: {
    ...blankSeriesDefinition,
    content: { channel: 'sms', text: '', linkTracking: true },
  },
}

// An SMS series' editor: the shared checklist with its feed and its schedule, then the message each
// issue is made from.
export const SmsSeriesForm = withForm({
  defaultValues: blankSmsSeries,
  validators: { onDynamic: zSiteUpdateSmsBroadcastSeriesInput, onSubmitAsync: submitRefusals },
  props: checklistProps,
  render: function Render({ form, ...checklist }) {
    const { t } = useTranslation()
    const integrationId = useSelector(form.store, (state) => state.values.definition.integrationId)
    const sender = useBroadcastSender('sms', integrationId)
    return (
      <SeriesShell
        form={form}
        fields={SERIES_FIELDS}
        {...checklist}
        note={t(($) => $.broadcasts.segmentNoteSms)}
        from={{
          summary: sender.summary,
          done: sender.done,
          warn: sender.warn,
          fields: ['definition.integrationId'],
          panel: (
            <form.AppField name="definition.integrationId">
              {() => (
                <SenderSelect channel="sms" options={sender.options} selected={sender.selected} />
              )}
            </form.AppField>
          ),
        }}
      >
        <SmsContentEditor
          form={form}
          fields={{
            text: 'definition.content.text',
            linkTracking: 'definition.content.linkTracking',
          }}
          bound={FEED_TAGS}
        />
      </SeriesShell>
    )
  },
})
