import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { CodeBlock } from '../../components/CodeBlock.tsx'
import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { ConfigFields, FromNameField } from '../../components/sending-setup/integrationFields.tsx'
import { senderUseSchema, useSmsSenderSetup } from '../../components/sending-setup/providerSetup.ts'
import { useProviderCatalogEntry } from '../../components/sending-setup/useProviderName.ts'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useSchemaParts } from '../../forms/schemaForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteIntegrationsRegenerateKeyMutation,
  siteIntegrationsSaveCredentialsMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { zSiteSaveIntegrationCredentialsInput } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useIntegrationGone } from '../../hooks/useIntegrationGone.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

type CredentialsValues = z.input<typeof zSiteSaveIntegrationCredentialsInput>

export function SenderSettingsForm({
  workspaceId,
  sender,
  values,
  onClose,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  values: CredentialsValues
  onClose: () => void
}) {
  const { t } = useTranslation()
  const path = { workspaceId, id: sender.id }
  const senderSetup = useSmsSenderSetup(workspaceId, values.config.kind === 'connectedSms')
  // A generic sender's fields are the ones of its Provider's use schema for its Channel (ADR 0319).
  const generic = values.config.kind === 'generic' ? values.config : undefined
  const entry = useProviderCatalogEntry(workspaceId, generic?.providerId ?? '')
  const schemaParts = useSchemaParts()
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteSaveIntegrationCredentialsInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const gone = useIntegrationGone(onClose)
  const errorTitle = t(($) => $.settings.integrations.credentials.saveError)
  const mutation = useResourceMutation({
    mutation: siteIntegrationsSaveCredentialsMutation(),
    successMessage: t(($) => $.settings.integrations.credentials.saved),
    errorTitle,
    // A stale sender closes the form.
    handleError: (error) => gone(error, errorTitle),
    form,
    onDone: onClose,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: CredentialsValues) {
    await mutation.mutateAsync({ path, body })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const config = useSelector(form.store, (state) => state.values.config)
  const missingSmsSchema =
    config.kind === 'connectedSms' && !senderSetup.schemaFor(config.connectionId)
  const confirm = useConfirmation()
  const regenerate = useResourceMutation({
    mutation: siteIntegrationsRegenerateKeyMutation(),
    successMessage: t(($) => $.settings.integrations.inbound.regenerated),
    errorTitle: t(($) => $.settings.integrations.inbound.regenerateError),
  })
  function rotateHook() {
    confirm({
      title: t(($) => $.settings.integrations.inbound.regenerateConfirmTitle),
      description: t(($) => $.settings.integrations.inbound.regenerateConfirm),
      confirmLabel: t(($) => $.settings.integrations.inbound.regenerate),
      onConfirm: () => regenerate.mutate({ path }),
    })
  }

  if (senderSetup.failed) {
    return <Alert color="red">{t(($) => $.settings.providerCatalog.loadError)}</Alert>
  }

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <ConfigFields
            form={form}
            fields={{ config: 'config' }}
            workspaceId={workspaceId}
            section="all"
            fixedConnection={false}
            access={undefined}
            smsSetup={senderSetup}
          />
          <FromNameField form={form} fields={{ config: 'config' }} section="all" />
          {generic && entry && (
            <form.AppField name="config.values" validators={schemaParts.validators}>
              {(field) => (
                <field.SchemaField
                  schema={senderUseSchema(entry, generic.channel)}
                  parts={schemaParts.parts}
                  connection={
                    generic.connectionId
                      ? { workspaceId, connectionId: generic.connectionId }
                      : undefined
                  }
                />
              )}
            </form.AppField>
          )}
          {missingSmsSchema && !senderSetup.loading && (
            <Alert>{t(($) => $.settings.providerCatalog.setupUnavailable)}</Alert>
          )}
          <Group justify="flex-end">
            <Button variant="default" onClick={onClose}>
              {t(($) => $.settings.integrations.credentials.cancel)}
            </Button>
            <Button type="submit" loading={mutation.isPending} disabled={missingSmsSchema}>
              {t(($) => $.settings.integrations.credentials.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      {config.kind === 'connectedSms' && (
        <Stack gap={4} mt="md">
          <Text size="sm" fw={500}>
            {t(($) => $.settings.integrations.inbound.hookUrl)}
          </Text>
          <CodeBlock>{sender.hookUrl}</CodeBlock>
          <Group>
            <CopyTextButton value={sender.hookUrl} size="compact-sm" />
            <Button
              size="compact-sm"
              variant="light"
              disabled={changed || mutation.isPending}
              loading={regenerate.isPending}
              onClick={rotateHook}
            >
              {t(($) => $.settings.integrations.inbound.regenerate)}
            </Button>
          </Group>
        </Stack>
      )}
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}
