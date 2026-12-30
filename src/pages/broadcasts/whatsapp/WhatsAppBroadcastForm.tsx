import { useSelector } from '@tanstack/react-form'
import { isEqual, omit } from 'es-toolkit'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { WhatsAppContentEditor } from '../../../components/whatsapp/WhatsAppContentEditor.tsx'
import { NO_TEMPLATE } from '../../../components/whatsapp/whatsappTemplate.ts'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import {
  SiteUpdateWhatsAppBroadcastInput as zSiteUpdateWhatsAppBroadcastInput,
  siteUpdateWhatsAppBroadcastInputVariantsMax,
  siteUpdateWhatsAppBroadcastInputVariantsMin,
} from '../../../generated/site-orval/forms.ts'
import type {
  SiteWhatsAppBroadcastResource,
  WhatsAppContent,
} from '../../../generated/site-orval/models.ts'
import { NOTHING_BOUND } from '../../../utils/mergeTags.ts'
import { BASICS, BroadcastShell, checklistProps } from '../BroadcastForm.tsx'
import { refusedVariants } from '../refusedVariants.ts'
import { SenderSelect } from '../SenderSelect.tsx'
import { SPLIT_SETTINGS, splitTestProps, SplitTestSettings } from '../SplitTestSettings.tsx'
import { useBroadcastSender } from '../useBroadcastSender.ts'
import { VariantTabs } from '../VariantTabs.tsx'

type Input = z.input<typeof zSiteUpdateWhatsAppBroadcastInput>

// The editor's content is always there (valuesOf), where the contract lets a draft omit it.
export const zWhatsAppBroadcastValues = zSiteUpdateWhatsAppBroadcastInput.extend({
  variants: z
    .array(zSiteUpdateWhatsAppBroadcastInput.shape.variants.element.required({ content: true }))
    .min(siteUpdateWhatsAppBroadcastInputVariantsMin)
    .max(siteUpdateWhatsAppBroadcastInputVariantsMax),
})

// The WhatsApp edit form holds the Broadcast as WhatsApp's endpoint reads it (ADR 0203, ADR 0210),
// its Variant always with a content: one that names no template yet holds the editor's blank one.
export type WhatsAppBroadcastValues = Omit<Input, 'variants'> & {
  variants: { id?: string; channel: 'whatsapp'; content: WhatsAppContent }[]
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
  testShare: null,
  winnerMetric: null,
  testDuration: null,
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
  props: { ...checklistProps, ...splitTestProps },
  render: function Render({ form, splitTestDefaults, ...checklist }) {
    const { t } = useTranslation()
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const sender = useBroadcastSender('whatsapp', integrationId)
    const count = useSelector(form.store, (state) => state.values.variants.length)
    const refused = useSelector(
      form.store,
      (state) => refusedVariants(state.fieldMeta, state.values.variants.length),
      { compare: isEqual },
    )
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
          <VariantTabs
            count={count}
            max={siteUpdateWhatsAppBroadcastInputVariantsMax}
            refused={refused}
            settings={
              <SplitTestSettings
                form={form}
                fields={SPLIT_SETTINGS}
                splitTestDefaults={splitTestDefaults}
              />
            }
            onAdd={() => {
              const last = form.state.values.variants.at(-1)
              if (last) {
                form.pushFieldValue('variants', omit(last, ['id']))
              }
            }}
            onRemove={(index) => void form.removeFieldValue('variants', index)}
            render={(index) => (
              <WhatsAppContentEditor
                key={`${sender.selected?.id}-${index}`}
                form={form}
                fields={`variants[${index}].content`}
                integrationId={sender.selected?.id ?? ''}
                bound={NOTHING_BOUND}
              />
            )}
          />
        ) : null}
      </BroadcastShell>
    )
  },
})
