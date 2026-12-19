import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { placeRefusals } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { schemaDefaults, useSchemaParts } from '../../forms/schemaForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteIntegrationsCreateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionResource,
  IntegrationChannel,
  SiteProviderCatalogEntry,
} from '../../generated/site/types.gen.ts'
import { zSiteCreateIntegrationInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { LeaveDialog } from '../LeaveDialog.tsx'
import { senderUseSchema } from './providerSetup.ts'
import type { SenderValues } from './SenderFields.tsx'

// The form that adds a sender of any Provider to a Connection (ADR 0319): its fields are the ones
// of the Provider's use schema for the Channel, drawn as one form (ADR 0307), so the console knows
// nothing of the Provider. The server names a sender left unnamed after its address, and makes the
// first of a Channel its default.
export function GenericSenderForm({
  workspaceId,
  connection,
  provider,
  channel,
  onBack,
  onDone,
}: {
  workspaceId: string
  connection: ConnectionResource
  provider: SiteProviderCatalogEntry
  channel: IntegrationChannel
  onBack: () => void
  onDone: () => void
}) {
  const { t } = useTranslation()
  const setup = useSchemaParts()
  const schema = senderUseSchema(provider, channel)
  const defaultValues: SenderValues = {
    name: '',
    isDefault: false,
    maxPerSecond: null,
    maxPerDay: null,
    config: {
      kind: 'generic',
      providerId: provider.providerId,
      connectionId: connection.id,
      channel,
      values: schemaDefaults(schema),
    },
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zSiteCreateIntegrationInput,
      // The server's refusals come back at the field they name (`config.values.<property>`).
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
  const submitting = useSelector(form.store, (state) => state.isSubmitting)
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="config.values" validators={setup.validators}>
            {(field) => (
              <field.SchemaField
                schema={schema}
                parts={setup.parts}
                connection={{ workspaceId, connectionId: connection.id }}
              />
            )}
          </form.AppField>
          <Group justify="space-between">
            <Button variant="default" disabled={mutation.isPending} onClick={onBack}>
              {t(($) => $.actions.close)}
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
