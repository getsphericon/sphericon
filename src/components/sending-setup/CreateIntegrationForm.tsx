import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteIntegrationsCreateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { ConnectionResource, SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { zSiteCreateIntegrationInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { LeaveDialog } from '../LeaveDialog.tsx'
import { AdvancedSettings } from './AdvancedSettings.tsx'
import { useSmsSenderSetup } from './providerSetup.ts'
import type { ConnectTile } from './providerSetup.ts'
import { advancedSenderFields, blankSender, SENDER_FIELDS, SenderFields } from './SenderFields.tsx'
import type { SenderValues } from './SenderFields.tsx'
import { unconfirmedSaveHandler } from './unconfirmedSaveHandler.ts'

// The form that adds a sender to a Connection: the fields it requires, then the rest under Advanced
// settings (ADR 0299). The server names an Integration left unnamed after where it sends from, and
// makes the first of a Channel its default; a later one is the default when asked (`hasActive`
// offers the choice).
export function CreateIntegrationForm({
  workspaceId,
  tile,
  hasActive,
  connection,
  onBack,
  onDone,
  onUnconfirmedSave,
}: {
  workspaceId: string
  tile: ConnectTile
  hasActive: boolean
  connection: ConnectionResource
  onBack: () => void
  onUnconfirmedSave: () => void
  onDone: (sender: SiteIntegrationResource) => void
}) {
  const { t } = useTranslation()
  const senderSetup = useSmsSenderSetup(workspaceId, tile === 'connectedSms')
  const defaultValues = blankSender(tile, connection.id)
  if (tile === 'connectedTelegram') {
    defaultValues.name = connection.name
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zSiteCreateIntegrationInput.superRefine((value, ctx) =>
        senderSetup.refine(value.config, ctx),
      ),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useResourceMutation({
    mutation: siteIntegrationsCreateMutation(),
    successMessage: t(($) => $.settings.integrations.saved),
    errorTitle: t(($) => $.settings.integrations.createError),
    form,
    onDone,
    handleError: unconfirmedSaveHandler(onUnconfirmedSave),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SenderValues) {
    await mutation.mutateAsync({ path: { workspaceId }, body })
  }
  const submitting = useSelector(form.store, (state) => state.isSubmitting)
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <SenderFields
            form={form}
            fields={SENDER_FIELDS}
            workspaceId={workspaceId}
            tile={tile}
            hasActive={hasActive}
            smsFieldsFor={senderSetup.fieldsFor}
            section="required"
          />
          <AdvancedSettings form={form} fields={advancedSenderFields(tile, hasActive)}>
            <SenderFields
              form={form}
              fields={SENDER_FIELDS}
              workspaceId={workspaceId}
              tile={tile}
              hasActive={hasActive}
              smsFieldsFor={senderSetup.fieldsFor}
              section="advanced"
            />
          </AdvancedSettings>

          <Group justify="space-between">
            <Button variant="default" disabled={mutation.isPending} onClick={onBack}>
              {t(($) => $.actions.cancel)}
            </Button>
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.settings.sendingProviders.addSender)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !submitting} message={t(($) => $.leave.message)} />
    </>
  )
}
