import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { NO_TEMPLATE } from '../../../components/whatsapp/whatsappTemplate.ts'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { TestSendWhatsAppInput as zTestSendWhatsAppInput } from '../../../generated/site-orval/forms.ts'
import type { SiteWhatsAppBroadcastResource } from '../../../generated/site-orval/models.ts'
import { useSiteIntegrationsTestSendWhatsApp } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { variantOf } from '../../../utils/broadcastVariant.ts'
import { TestSendRow } from '../TestSendForm.tsx'
import { useBroadcastSender } from '../useBroadcastSender.ts'

const zPhone = zTestSendWhatsAppInput.pick({ phone: true })
type WhatsAppTestSendValues = z.input<typeof zPhone>

// A User has no phone, so the number starts empty.
const NO_PHONE: WhatsAppTestSendValues = { phone: '' }

// A WhatsApp Broadcast's test send form (ADR 0203): the saved content, sent through the
// Broadcast's number to the phone number typed. A refusal of the number shows at its field, any
// other says why in a notification.
export function WhatsAppTestSendForm({ broadcast }: { broadcast: SiteWhatsAppBroadcastResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const sender = useBroadcastSender('whatsapp', broadcast.integrationId)
  const form = useAppForm({
    defaultValues: NO_PHONE,
    validators: {
      onDynamic: zPhone,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value)),
    },
  })
  const mutation = useSiteIntegrationsTestSendWhatsApp({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.testMessageSent)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastSendErrorTitle),
          form,
        ),
    },
  })
  async function send({ phone }: WhatsAppTestSendValues) {
    const { content } = variantOf(broadcast)
    await mutation.mutateAsync({
      workspaceId,
      integrationId: sender.selected?.id ?? '',
      data: {
        phone,
        content: content ?? NO_TEMPLATE,
      },
    })
  }
  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <form.AppField name="phone">
        {(f) => (
          <f.PhoneField
            label={t(($) => $.broadcasts.testSendPhoneLabelWhatsApp)}
            description={t(($) => $.broadcasts.testSendPhoneHint)}
            inputContainer={(input) => (
              <TestSendRow pending={mutation.isPending}>{input}</TestSendRow>
            )}
          />
        )}
      </form.AppField>
    </SaveForm>
  )
}
