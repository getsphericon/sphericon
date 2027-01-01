import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { TelegramContentEditor } from '../../../components/telegram/TelegramContentEditor.tsx'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import { SiteUpdateTelegramBroadcastSeriesInput as zSiteUpdateTelegramBroadcastSeriesInput } from '../../../generated/site-orval/forms.ts'
import { FEED_TAGS } from '../../../utils/mergeTags.ts'
import { checklistProps } from '../BroadcastForm.tsx'
import { SenderSelect } from '../SenderSelect.tsx'
import { SeriesShell } from '../series/SeriesShell.tsx'
import { blankSeriesDefinition, SERIES_FIELDS } from '../series/seriesValues.ts'
import { useBroadcastSender } from '../useBroadcastSender.ts'

// A Telegram series' edit form holds the series as Telegram's endpoint reads it (ADR 0203, ADR 0210).
export type TelegramSeriesValues = z.input<typeof zSiteUpdateTelegramBroadcastSeriesInput>

const blankTelegramSeries: TelegramSeriesValues = {
  name: '',
  definition: {
    ...blankSeriesDefinition,
    content: {
      channel: 'telegram',
      text: '',
      imageUrl: '',
      buttons: [],
      linkPreview: true,
      unsubscribeButton: '',
    },
  },
}

// A Telegram series' editor: the shared checklist with its feed and its schedule, then the message each
// issue is made from.
export const TelegramSeriesForm = withForm({
  defaultValues: blankTelegramSeries,
  validators: { onDynamic: zSiteUpdateTelegramBroadcastSeriesInput, onSubmitAsync: submitRefusals },
  props: checklistProps,
  render: function Render({ form, ...checklist }) {
    const { t } = useTranslation()
    const integrationId = useSelector(form.store, (state) => state.values.definition.integrationId)
    const sender = useBroadcastSender('telegram', integrationId)
    return (
      <SeriesShell
        form={form}
        fields={SERIES_FIELDS}
        {...checklist}
        note={t(($) => $.broadcasts.segmentNoteTelegram)}
        from={{
          summary: sender.summary,
          done: sender.done,
          warn: sender.warn,
          fields: ['definition.integrationId'],
          panel: (
            <form.AppField name="definition.integrationId">
              {() => (
                <SenderSelect
                  channel="telegram"
                  options={sender.options}
                  selected={sender.selected}
                />
              )}
            </form.AppField>
          ),
        }}
      >
        <TelegramContentEditor
          form={form}
          fields={{
            text: 'definition.content.text',
            imageUrl: 'definition.content.imageUrl',
            buttons: 'definition.content.buttons',
            linkPreview: 'definition.content.linkPreview',
            unsubscribeButton: 'definition.content.unsubscribeButton',
          }}
          bound={FEED_TAGS}
        />
      </SeriesShell>
    )
  },
})
