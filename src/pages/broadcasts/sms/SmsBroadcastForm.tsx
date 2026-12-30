import { useSelector } from '@tanstack/react-form'
import { isEqual, omit } from 'es-toolkit'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { SmsContentEditor } from '../../../components/sms/SmsContentEditor.tsx'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import {
  SiteUpdateSmsBroadcastInput as zSiteUpdateSmsBroadcastInput,
  siteUpdateSmsBroadcastInputVariantsMax,
} from '../../../generated/site-orval/forms.ts'
import { NOTHING_BOUND } from '../../../utils/mergeTags.ts'
import { BASICS, BroadcastShell, checklistProps } from '../BroadcastForm.tsx'
import { refusedVariants } from '../refusedVariants.ts'
import { SenderSelect } from '../SenderSelect.tsx'
import { SPLIT_SETTINGS, splitTestProps, SplitTestSettings } from '../SplitTestSettings.tsx'
import { useBroadcastSender } from '../useBroadcastSender.ts'
import { VariantTabs } from '../VariantTabs.tsx'

// The SMS edit form holds the Broadcast as SMS's endpoint reads it (ADR 0203, ADR 0210): its name,
// its text, its Segment and its Integration. SMS's update schema checks them; a Save sends them as
// they are.
export type SmsBroadcastValues = z.input<typeof zSiteUpdateSmsBroadcastInput>

// The shape the form's parts are typed by (withForm): a blank SMS draft.
const blankSms: SmsBroadcastValues = {
  name: '',
  variants: [{ channel: 'sms', text: '', linkTracking: true }],
  testShare: null,
  winnerMetric: null,
  testDuration: null,
  segmentId: null,
  topicId: null,
  integrationId: null,
}

// An SMS Broadcast's editor: the shared checklist, its From row the SMS Integration it sends
// through, then its text. It reaches the Segment's Contacts whose phone has an SMS Confirmation and
// no opt-out, so the Send cap counts that reach.
export const SmsBroadcastForm = withForm({
  defaultValues: blankSms,
  validators: { onDynamic: zSiteUpdateSmsBroadcastInput, onSubmitAsync: submitRefusals },
  props: { ...checklistProps, ...splitTestProps },
  render: function Render({ form, splitTestDefaults, ...checklist }) {
    const { t } = useTranslation()
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const sender = useBroadcastSender('sms', integrationId)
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
        note={t(($) => $.broadcasts.segmentNoteSms)}
        from={{
          summary: sender.summary,
          done: sender.done,
          warn: sender.warn,
          fields: ['integrationId'],
          panel: (
            <form.AppField name="integrationId">
              {() => (
                <SenderSelect channel="sms" options={sender.options} selected={sender.selected} />
              )}
            </form.AppField>
          ),
        }}
      >
        <VariantTabs
          count={count}
          max={siteUpdateSmsBroadcastInputVariantsMax}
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
            <SmsContentEditor
              form={form}
              fields={{
                text: `variants[${index}].text`,
                linkTracking: `variants[${index}].linkTracking`,
              }}
              bound={NOTHING_BOUND}
            />
          )}
        />
      </BroadcastShell>
    )
  },
})
