import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { WhatsAppContentEditor } from '../../../components/whatsapp/WhatsAppContentEditor.tsx'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import { SiteUpdateWhatsAppBroadcastInput as zSiteUpdateWhatsAppBroadcastInput } from '../../../generated/site-orval/forms.ts'
import type {
  SiteWhatsAppBroadcastResource,
  WhatsAppContent,
} from '../../../generated/site-orval/models.ts'
import { NOTHING_BOUND } from '../../../utils/mergeTags.ts'
import { BASICS, BroadcastShell, checklistProps } from '../BroadcastForm.tsx'
import { SenderSelect } from '../SenderSelect.tsx'
import { useBroadcastSender } from '../useBroadcastSender.ts'

type Input = z.input<typeof zSiteUpdateWhatsAppBroadcastInput>

// The editor's content is always there (valuesOf), where the contract lets a draft omit it.
export const zWhatsAppBroadcastValues = zSiteUpdateWhatsAppBroadcastInput.extend({
  variants: z.array(
    zSiteUpdateWhatsAppBroadcastInput.shape.variants.element.required({ content: true }),
  ),
})

// The WhatsApp edit form holds the Broadcast as WhatsApp's endpoint reads it (ADR 0203, ADR 0210),
// its Variant always with a content: one that names no template yet holds the editor's blank one.
export type WhatsAppBroadcastValues = Omit<Input, 'variants'> & {
  variants: { id?: string; channel: 'whatsapp'; content: WhatsAppContent }[]
}

const NO_TEMPLATE: WhatsAppContent = {
  templateName: '',
  templateLanguage: '',
  body: [],
  buttons: [],
}

export function valuesOf(broadcast: SiteWhatsAppBroadcastResource): WhatsAppBroadcastValues {
  return {
    ...broadcast,
    variants: broadcast.variants.map(({ id, channel, content }) => ({
      id,
      channel,
      content: content ?? NO_TEMPLATE,
    })),
  }
}

// The shape the form's parts are typed by (withForm): a blank WhatsApp draft.
const blankWhatsApp: WhatsAppBroadcastValues = {
  name: '',
  variants: [{ channel: 'whatsapp', content: NO_TEMPLATE }],
  segmentId: null,
  topicId: null,
  integrationId: null,
}

// A WhatsApp Broadcast's editor: the shared checklist, its From row the WhatsApp number it sends
// through, then the template and its values. It reaches the Segment's Contacts whose number has a
// WhatsApp Confirmation and no opt-out.
export const WhatsAppBroadcastForm = withForm({
  defaultValues: blankWhatsApp,
  validators: { onDynamic: zWhatsAppBroadcastValues, onSubmitAsync: submitRefusals },
  props: checklistProps,
  render: function Render({ form, ...checklist }) {
    const { t } = useTranslation()
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const sender = useBroadcastSender('whatsapp', integrationId)
    return (
      <BroadcastShell
        form={form}
        fields={BASICS}
        {...checklist}
        note={t(($) => $.broadcasts.segmentNoteWhatsApp)}
        from={{
          summary: sender.summary,
          done: sender.done,
          warn: sender.warn,
          fields: ['integrationId'],
          panel: (
            <form.AppField name="integrationId">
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
            fields="variants[0].content"
            integrationId={sender.selected.id}
            bound={NOTHING_BOUND}
          />
        ) : null}
      </BroadcastShell>
    )
  },
})
