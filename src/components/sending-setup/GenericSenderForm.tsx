import { Button, Group, Stack, useModalCloseGuard } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { settingsDefaults, useSchemaParts } from '../../forms/schemaForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteCreateIntegrationInput as zSiteCreateIntegrationInput } from '../../generated/site-orval/forms.ts'
import type {
  ConnectionResource,
  IntegrationChannel,
  SiteProviderCatalogEntry,
} from '../../generated/site-orval/models.ts'
import { useSiteIntegrationsCreate } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { senderUseSchema } from './providerSetup.ts'
import type { SenderValues } from './senderValues.ts'

// The form that adds a sender of any Provider to a Connection (ADR 0319): its fields are the ones
// of the Provider's use schema for the Channel, drawn as one form (ADR 0307), so the frontend knows
// nothing of the Provider. The server names a sender left unnamed after its address, and makes the
// first of a Channel its default.
export function GenericSenderForm({
  workspaceId,
  connection,
  provider,
  channel,
  onClose,
}: {
  workspaceId: string
  connection: ConnectionResource
  provider: SiteProviderCatalogEntry
  channel: IntegrationChannel
  onClose: () => void
}) {
  const cancel = useModalCloseGuard()
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const setup = useSchemaParts()
  const schema = senderUseSchema(provider, channel)
  const defaultValues: SenderValues = {
    name: '',
    isDefault: false,
    config: {
      kind: 'generic',
      providerId: provider.providerId,
      connectionId: connection.id,
      channel,
      ...settingsDefaults(schema),
    },
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zSiteCreateIntegrationInput,
      // The server's refusals come back at the field they name (`config.values.<property>`,
      // `config.secrets.<property>`).
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteIntegrationsCreate({
    mutation: {
      // Closes here and not at the call: the saved sender can take the account's last place, which
      // removes this form before a callback of the call would run.
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.integrations.saved))
        onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.integrations.createError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SenderValues) {
    return mutation.mutateAsync({ workspaceId, data: body })
  }
  const submitting = useSelector(form.store, (state) => state.isSubmitting)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="config.values" validators={setup.validators}>
            {(field) => (
              <field.SettingsField
                secrets="config.secrets"
                schema={schema}
                parts={setup.parts}
                connection={{ workspaceId, channel, connectionId: connection.id }}
              />
            )}
          </form.AppField>
          <Group justify="space-between">
            <Button variant="default" disabled={mutation.isPending} onClick={cancel}>
              {t(($) => $.actions.close)}
            </Button>
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.settings.sendingProviders.addSender)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard
          message={t(($) => $.leave.message)}
          pending={submitting || mutation.isSuccess}
        />
      </form.AppForm>
    </>
  )
}
