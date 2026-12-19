import { Button, Group, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useSchemaParts } from '../../forms/schemaForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteConnectionsUpdateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { IntegrationProvider } from '../../generated/site/types.gen.ts'
import type { ConnectionResource, UpdateConnectionInput } from '../../generated/site/types.gen.ts'
import { zUpdateConnectionInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { LeaveDialog } from '../LeaveDialog.tsx'
import { ProviderHeader } from './ProviderHeader.tsx'

// ConnectionForm changes an account's name and credentials. An account is made on its Provider's
// page (ADR 0299), by ConnectProviderForm.
interface ConnectionFormProps {
  workspaceId: string
  accountSchema: string | undefined
  record: ConnectionResource
  onDone: (connection: ConnectionResource) => void
  onCancel?: () => void
  credentialsOnly?: boolean
}

export function ConnectionForm(props: ConnectionFormProps) {
  const mode = props.credentialsOnly ? 'credentials' : 'edit'
  return <EditConnection key={`${props.workspaceId}:${props.record.id}:${mode}`} {...props} />
}

function EditConnection({
  workspaceId,
  accountSchema,
  record,
  onDone,
  onCancel,
  credentialsOnly = false,
}: ConnectionFormProps) {
  const { t } = useTranslation()
  const bot = record.providerId === IntegrationProvider.TELEGRAM
  const setup = useSchemaParts()
  const defaultValues: UpdateConnectionInput = {
    name: record.name,
    authorization: {},
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zUpdateConnectionInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const update = useResourceMutation({
    mutation: siteConnectionsUpdateMutation(),
    errorTitle: t(($) => $.settings.connections.updateError),
    successMessage: t(($) => $.settings.connections.saved),
    form,
    onDone,
  })
  const pending = update.isPending
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  async function save(body: UpdateConnectionInput) {
    await update.mutateAsync({ path: { workspaceId, id: record.id }, body })
  }

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          <ProviderHeader workspaceId={workspaceId} providerId={record.providerId} />
          <Stack>
            {!credentialsOnly && (
              <form.AppField name="name">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.settings.connections.name)}
                    required
                    data-autofocus
                  />
                )}
              </form.AppField>
            )}
            {!bot && accountSchema && (
              <Text variant="description" size="sm" c="dimmed">
                {t(($) => $.settings.connections.rotationHelp)}
              </Text>
            )}
            {accountSchema && (
              <form.AppField name="authorization" validators={setup.validators}>
                {(field) => (
                  <field.SchemaField
                    schema={accountSchema}
                    parts={setup.parts}
                    editing={{
                      secretNote: t(($) => $.settings.integrations.fields.secretKeep),
                      ...(bot && { secretDescription: t(($) => $.settings.connections.rotateBot) }),
                    }}
                  />
                )}
              </form.AppField>
            )}
          </Stack>
          <Group justify="end">
            {onCancel && (
              <Button variant="default" onClick={onCancel}>
                {t(($) => $.actions.cancel)}
              </Button>
            )}
            <Button type="submit" loading={pending}>
              {t(($) => $.settings.connections.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !pending} message={t(($) => $.leave.message)} />
    </>
  )
}
