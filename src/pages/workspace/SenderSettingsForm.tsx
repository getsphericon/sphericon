import { Button, Group, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { CodeBlock } from '../../components/CodeBlock.tsx'
import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { senderUseSchema } from '../../components/sending-setup/providerSetup.ts'
import { isConnectedSms } from '../../components/sending-setup/senderSetup.ts'
import { useProviderCatalogEntry } from '../../components/sending-setup/useProviderName.ts'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useSchemaParts } from '../../forms/schemaForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteSaveIntegrationCredentialsInput as zSiteSaveIntegrationCredentialsInput } from '../../generated/site-orval/forms.ts'
import type { SiteIntegrationResource } from '../../generated/site-orval/models.ts'
import {
  useSiteIntegrationsSaveCredentials,
  useSiteIntegrationsRegenerateKey,
} from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useIntegrationGone } from '../../hooks/useIntegrationGone.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const path = { workspaceId, integrationId: sender.id }
  // A generic sender's fields are the ones of its Provider's use schema for its Channel (ADR 0319).
  const generic = values.config
  const entry = useProviderCatalogEntry(workspaceId, generic.providerId)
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
  const mutation = useSiteIntegrationsSaveCredentials({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.integrations.credentials.saved))
        return onClose()
      },
      onError: (error) => {
        if (!gone(error, errorTitle)) {
          actionFeedback.error(error, errorTitle, form)
        }
      },
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: CredentialsValues) {
    await mutation.mutateAsync({
      workspaceId: path.workspaceId,
      integrationId: path.integrationId,
      data: body,
    })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const confirm = useConfirmation()
  const regenerate = useSiteIntegrationsRegenerateKey({
    mutation: {
      onSuccess: () =>
        actionFeedback.success(t(($) => $.settings.integrations.inbound.regenerated)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.integrations.inbound.regenerateError),
        ),
    },
  })
  function rotateHook() {
    confirm({
      title: t(($) => $.settings.integrations.inbound.regenerateConfirmTitle),
      description: t(($) => $.settings.integrations.inbound.regenerateConfirm),
      confirmLabel: t(($) => $.settings.integrations.inbound.regenerate),
      onConfirm: () =>
        regenerate.mutate({ workspaceId: path.workspaceId, integrationId: path.integrationId }),
    })
  }

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          {entry && (
            <form.AppField name="config.values" validators={schemaParts.validators}>
              {(field) => (
                <field.SchemaField
                  schema={senderUseSchema(entry, generic.channel)}
                  parts={schemaParts.parts}
                  connection={
                    generic.connectionId
                      ? {
                          workspaceId,
                          channel: generic.channel,
                          connectionId: generic.connectionId,
                        }
                      : undefined
                  }
                />
              )}
            </form.AppField>
          )}
          <Group justify="flex-end">
            <Button variant="default" onClick={onClose}>
              {t(($) => $.settings.integrations.credentials.cancel)}
            </Button>
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.settings.integrations.credentials.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      {isConnectedSms(sender) && (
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
