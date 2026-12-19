import { Alert, Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { placeFieldErrors, placeRefusals } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useSchemaParts } from '../../forms/schemaForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteSendingSetupCreateSenderMutation,
  siteSendingSetupTwilioRepairMutation,
  siteSendingSetupTelegramRepairMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { ConnectionResource } from '../../generated/site/types.gen.ts'
import { zCreateSenderSetupInput } from '../../generated/site/zod.gen.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import { LeaveDialog } from '../LeaveDialog.tsx'
import { AdvancedSettings } from './AdvancedSettings.tsx'
import type { ConnectTile } from './providerSetup.ts'
import { advancedSenderFields, blankSender, SENDER_FIELDS, SenderFields } from './SenderFields.tsx'
import type { SenderValues } from './SenderFields.tsx'

// The form that adds a sender to a Connection: the fields it requires, then the rest under Advanced
// settings (ADR 0299). The server names an Integration left unnamed after where it sends from, and
// makes the first of a Channel its default; a later one is the default when asked (`hasActive`
// offers the choice).
export function CreateIntegrationForm({
  workspaceId,
  tile,
  hasActive,
  connection,
  smsSendSchema,
  onBack,
  onDone,
  submission,
  repair: repairProvider,
}: {
  workspaceId: string
  tile: ConnectTile
  hasActive: boolean
  connection: ConnectionResource
  smsSendSchema: string
  onBack: () => void
  onDone: () => void
  repair?: 'twilio' | 'telegram' | undefined
  submission: {
    start: () => string
    clear: () => void
    recover: () => void
  }
}) {
  const { t } = useTranslation()
  const notify = useNotify()
  const saved = () => {
    submission.clear()
    notify({
      outcome: 'success',
      title: t(($) => $.notifications.successTitle),
      message: t(($) => $.settings.integrations.saved),
    })
    onDone()
  }
  const setup = useSchemaParts()
  const smsSetup = { ...setup, schemaFor: () => smsSendSchema || undefined }
  const defaultValues = blankSender(tile, connection.id, smsSendSchema)
  if (tile === 'connectedTelegram') {
    defaultValues.name = connection.name
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zCreateSenderSetupInput.shape.sender,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        try {
          const outcome = await save(value)
          if (outcome.state === 'senderRequired') {
            const { fields: refusals, unplaced } = placeFieldErrors(formApi, outcome.errors)
            if (unplaced !== undefined) {
              notify({
                outcome: 'error',
                title: t(($) => $.settings.integrations.createError),
                message: Object.values(unplaced).flat()[0],
              })
            }
            return { form: 'refused', fields: refusals }
          }
          return undefined
        } catch (error) {
          return { form: 'refused', fields: placeRefusals(formApi, error).fields }
        }
      },
    },
  })
  const mutation = useResourceMutation({
    mutation: siteSendingSetupCreateSenderMutation(),

    errorTitle: t(($) => $.settings.integrations.createError),
    form,
    onDone: (outcome) => {
      if (outcome.state === 'connected') {
        saved()
      } else if (outcome.state === 'senderRequired') {
        submission.clear()
      } else {
        submission.recover()
      }
    },
    handleError: (error) => {
      if (hasErrorStatus(error, [400, 401, 403, 404, 429])) {
        submission.clear()
        return false
      }
      submission.recover()
      return true
    },
  })
  const twilioRepair = useResourceMutation({
    mutation: siteSendingSetupTwilioRepairMutation(),
    errorTitle: t(($) => $.settings.integrations.createError),
    form,
    onDone: (outcome) => {
      if (outcome.state === 'connected') {
        onDone()
      }
    },
  })
  const telegramRepair = useResourceMutation({
    mutation: siteSendingSetupTelegramRepairMutation(),
    errorTitle: t(($) => $.settings.integrations.createError),
    form,
    onDone: (outcome) => {
      if (outcome.state === 'connected') {
        onDone()
      }
    },
  })
  const repair = repairProvider === 'twilio' ? twilioRepair : telegramRepair
  const repairLabels =
    repairProvider === 'twilio'
      ? {
          action: t(($) => $.settings.sendingProviders.twilioSetupRepair.action),
          confirm: t(($) => $.settings.sendingProviders.twilioSetupRepair.confirm),
          unconfirmed: t(($) => $.settings.sendingProviders.twilioSetupRepair.unconfirmed),
        }
      : {
          action: t(($) => $.settings.sendingProviders.telegramSetupRepair.action),
          confirm: t(($) => $.settings.sendingProviders.telegramSetupRepair.confirm),
          unconfirmed: t(($) => $.settings.sendingProviders.telegramSetupRepair.unconfirmed),
        }
  const pending = mutation.isPending || repair.isPending

  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SenderValues) {
    if (repairProvider) {
      return await repair.mutateAsync({ path: { workspaceId, id: connection.id }, body })
    }
    return await mutation.mutateAsync({
      path: { workspaceId },
      body: { submissionId: submission.start(), sender: body },
    })
  }
  const submitting = useSelector(form.store, (state) => state.isSubmitting)
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  if (tile === 'connectedSms' && !smsSendSchema) {
    return <Alert>{t(($) => $.settings.providerCatalog.setupUnavailable)}</Alert>
  }

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          {repairProvider && <Alert>{repairLabels.confirm}</Alert>}
          {repairProvider && repair.data?.state === 'unconfirmed' && (
            <Alert>{repairLabels.unconfirmed}</Alert>
          )}
          <SenderFields
            form={form}
            fields={SENDER_FIELDS}
            workspaceId={workspaceId}
            tile={tile}
            hasActive={hasActive}
            smsSetup={smsSetup}
            section="required"
          />
          <AdvancedSettings
            form={form}
            fields={advancedSenderFields(tile, hasActive, repairProvider !== undefined)}
          >
            <SenderFields
              form={form}
              fields={SENDER_FIELDS}
              workspaceId={workspaceId}
              tile={tile}
              hasActive={hasActive}
              smsSetup={smsSetup}
              includeName={repairProvider !== undefined}
              section="advanced"
            />
          </AdvancedSettings>

          <Group justify="space-between">
            <Button variant="default" disabled={pending} onClick={onBack}>
              {t(($) => $.actions.close)}
            </Button>
            <Button type="submit" loading={pending}>
              {repairProvider
                ? repairLabels.action
                : t(($) => $.settings.sendingProviders.addSender)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !submitting} message={t(($) => $.leave.message)} />
    </>
  )
}
