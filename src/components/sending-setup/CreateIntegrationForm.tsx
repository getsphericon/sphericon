import { Alert, Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { placeRefusals } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useSchemaParts } from '../../forms/schemaForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteIntegrationsCreateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { ConnectionResource } from '../../generated/site/types.gen.ts'
import { zSiteCreateIntegrationInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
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
}: {
  workspaceId: string
  tile: ConnectTile
  hasActive: boolean
  connection: ConnectionResource
  smsSendSchema: string
  onBack: () => void
  onDone: () => void
}) {
  const { t } = useTranslation()
  const setup = useSchemaParts()
  const smsSetup = { ...setup, schemaFor: () => smsSendSchema || undefined }
  const defaultValues = blankSender(tile, connection.id, smsSendSchema)
  if (tile === 'connectedTelegram') {
    defaultValues.name = connection.name
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zSiteCreateIntegrationInput,
      // The server's refusals come back at the field they name.
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        try {
          await save(value)
          return undefined
        } catch (error) {
          return { form: 'refused', fields: placeRefusals(formApi, error).fields }
        }
      },
    },
  })
  const mutation = useResourceMutation({
    mutation: siteIntegrationsCreateMutation(),
    successMessage: t(($) => $.settings.integrations.saved),
    errorTitle: t(($) => $.settings.integrations.createError),
    form,
    onDone,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SenderValues) {
    return await mutation.mutateAsync({ path: { workspaceId }, body })
  }
  const pending = mutation.isPending
  const submitting = useSelector(form.store, (state) => state.isSubmitting)
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  if (tile === 'connectedSms' && !smsSendSchema) {
    return <Alert>{t(($) => $.settings.providerCatalog.setupUnavailable)}</Alert>
  }

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          <SenderFields
            form={form}
            fields={SENDER_FIELDS}
            workspaceId={workspaceId}
            tile={tile}
            hasActive={hasActive}
            smsSetup={smsSetup}
            section="required"
          />
          <AdvancedSettings form={form} fields={advancedSenderFields(tile, hasActive)}>
            <SenderFields
              form={form}
              fields={SENDER_FIELDS}
              workspaceId={workspaceId}
              tile={tile}
              hasActive={hasActive}
              smsSetup={smsSetup}
              section="advanced"
            />
          </AdvancedSettings>

          <Group justify="space-between">
            <Button variant="default" disabled={pending} onClick={onBack}>
              {t(($) => $.actions.close)}
            </Button>
            <Button type="submit" loading={pending}>
              {t(($) => $.settings.sendingProviders.addSender)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !submitting} message={t(($) => $.leave.message)} />
    </>
  )
}
