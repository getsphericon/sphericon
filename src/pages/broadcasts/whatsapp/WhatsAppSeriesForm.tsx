import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { WhatsAppContentEditor } from '../../../components/whatsapp/WhatsAppContentEditor.tsx'
import { NO_TEMPLATE } from '../../../components/whatsapp/whatsappTemplate.ts'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import { SiteUpdateWhatsAppBroadcastSeriesInput as zSiteUpdateWhatsAppBroadcastSeriesInput } from '../../../generated/site-orval/forms.ts'
import type { SiteWhatsAppBroadcastSeriesResource } from '../../../generated/site-orval/models.ts'
import { FEED_TAGS } from '../../../utils/mergeTags.ts'
import { checklistProps } from '../BroadcastForm.tsx'
import { SenderSelect } from '../SenderSelect.tsx'
import { SeriesShell } from '../series/SeriesShell.tsx'
import { blankSeriesDefinition, SERIES_FIELDS } from '../series/seriesValues.ts'
import { useBroadcastSender } from '../useBroadcastSender.ts'

// The editor's content is always there (seriesValuesOf), where the contract lets a draft omit it.
const zDefinition = zSiteUpdateWhatsAppBroadcastSeriesInput.shape.definition
export const zWhatsAppSeriesValues = zSiteUpdateWhatsAppBroadcastSeriesInput.extend({
  definition: zDefinition.extend({
    content: zDefinition.shape.content.required({ content: true }),
  }),
})

// A WhatsApp series' edit form holds the series as WhatsApp's endpoint reads it (ADR 0203, ADR 0210),
// its message always with a content: one that names no template yet holds the editor's blank one.
type WhatsAppSeriesValues = Pick<z.input<typeof zWhatsAppSeriesValues>, 'name' | 'definition'>

export function seriesValuesOf({
  name,
  definition,
}: SiteWhatsAppBroadcastSeriesResource): WhatsAppSeriesValues {
  const { channel, content } = definition.content
  return {
    name,
    definition: { ...definition, content: { channel, content: content ?? NO_TEMPLATE } },
  }
}

const blankWhatsAppSeries: WhatsAppSeriesValues = {
  name: '',
  definition: {
    ...blankSeriesDefinition,
    content: { channel: 'whatsapp', content: NO_TEMPLATE },
  },
}

// A WhatsApp series' editor: the shared checklist with its feed and its schedule, then the message each
// issue is made from.
export const WhatsAppSeriesForm = withForm({
  defaultValues: blankWhatsAppSeries,
  validators: { onDynamic: zWhatsAppSeriesValues, onSubmitAsync: submitRefusals },
  props: checklistProps,
  render: function Render({ form, ...checklist }) {
    const { t } = useTranslation()
    const integrationId = useSelector(form.store, (state) => state.values.definition.integrationId)
    const sender = useBroadcastSender('whatsapp', integrationId)
    return (
      <SeriesShell
        form={form}
        fields={SERIES_FIELDS}
        {...checklist}
        note={t(($) => $.broadcasts.segmentNoteWhatsApp)}
        from={{
          summary: sender.summary,
          done: sender.done,
          warn: sender.warn,
          fields: ['definition.integrationId'],
          panel: (
            <form.AppField name="definition.integrationId">
              {() => (
                <SenderSelect
                  channel="whatsapp"
                  options={sender.options}
                  selected={sender.selected}
                />
              )}
            </form.AppField>
          ),
        }}
      >
        {/* The templates are those of the number's account: none without a sender. */}
        {sender.selected ? (
          <WhatsAppContentEditor
            key={sender.selected.id}
            form={form}
            fields="definition.content.content"
            integrationId={sender.selected.id}
            bound={FEED_TAGS}
          />
        ) : null}
      </SeriesShell>
    )
  },
})
