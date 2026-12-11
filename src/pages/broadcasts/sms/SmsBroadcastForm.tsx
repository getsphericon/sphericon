import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { SmsContentEditor } from '../../../components/sms/SmsContentEditor.tsx'
import { submitRefusals } from '../../../forms/refusals.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import { zSiteUpdateSmsBroadcastInput } from '../../../generated/site/zod.gen.ts'
import {
  BASICS,
  BroadcastShell,
  checklistProps,
  chosenIntegration,
  INTEGRATION,
  IntegrationSelect,
  useIntegrations,
} from '../BroadcastForm.tsx'

// The SMS edit form holds the Broadcast as SMS's endpoint reads it (ADR 0203, ADR 0210): its name,
// its text, its Segment and its Integration. SMS's update schema checks them; a Save sends them as
// they are.
export type SmsBroadcastValues = z.input<typeof zSiteUpdateSmsBroadcastInput>

// The shape the form's parts are typed by (withForm): a blank SMS draft.
const blankSms: SmsBroadcastValues = {
  name: '',
  content: { channel: 'sms', text: '', linkTracking: true },
  segmentId: null,
  integrationId: null,
}

// An SMS Broadcast's editor: the shared checklist, its From row the SMS Integration it sends
// through, then its text. It reaches the Segment's Contacts whose phone has an SMS Confirmation and
// no opt-out, so the Send cap counts that reach.
export const SmsBroadcastForm = withForm({
  defaultValues: blankSms,
  validators: { onDynamic: zSiteUpdateSmsBroadcastInput, onSubmitAsync: submitRefusals },
  props: checklistProps,
  render: function Render({ form, ...checklist }) {
    const { t } = useTranslation()
    const content = useSelector(form.store, (state) => state.values.content)
    const integrationId = useSelector(form.store, (state) => state.values.integrationId)
    const integrations = useIntegrations('sms')
    const { channel, ...message } = content
    return (
      <BroadcastShell
        form={form}
        fields={BASICS}
        {...checklist}
        reach="sms"
        note={t(($) => $.broadcasts.segmentNoteSms)}
        from={{
          summary:
            chosenIntegration(integrations, integrationId) ??
            t(($) => $.broadcasts.integrationDefault),
          fields: ['integrationId'],
          panel: <IntegrationSelect form={form} fields={INTEGRATION} integrations={integrations} />,
        }}
      >
        <SmsContentEditor
          value={message}
          onChange={(next) => form.setFieldValue('content', { channel, ...next })}
        />
      </BroadcastShell>
    )
  },
})
