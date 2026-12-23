import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteTestSendSmsBroadcastInput as zSiteTestSendSmsBroadcastInput } from '../../../generated/site-orval/forms.ts'
import { useSiteSmsBroadcastsTestSend } from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { TestSendRow } from '../TestSendForm.tsx'

type SmsTestSendValues = z.input<typeof zSiteTestSendSmsBroadcastInput>

// A User has no phone, so the number starts empty.
const NO_PHONE: SmsTestSendValues = { phone: '' }

// An SMS Broadcast's test send form (ADR 0203, ADR 0210): the phone number the rendered text goes
// to, validated by its schema and refused by the server at its field. The send answers nothing but
// that it went.
export function SmsTestSendForm({ path }: { path: { workspaceId: string; broadcastId: string } }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: NO_PHONE,
    validators: {
      onDynamic: zSiteTestSendSmsBroadcastInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value)),
    },
  })
  const mutation = useSiteSmsBroadcastsTestSend({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.testTextSent)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastSendErrorTitle),
          form,
        ),
    },
  })
  async function send(value: SmsTestSendValues) {
    await mutation.mutateAsync({ ...path, data: value })
  }
  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <form.AppField name="phone">
        {(f) => (
          <f.PhoneField
            label={t(($) => $.broadcasts.testSendPhoneLabel)}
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
