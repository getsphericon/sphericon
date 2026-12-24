import { Button, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useSchemaParts } from '../../forms/schemaForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { UpdateConnectionInput as zUpdateConnectionInput } from '../../generated/site-orval/forms.ts'
import type {
  ConnectionResource,
  UpdateConnectionInput,
} from '../../generated/site-orval/models.ts'
import { useSiteConnectionsUpdate } from '../../generated/site-orval/site-connections/site-connections.ts'
import { useModalCancel } from '../../hooks/formModalContext.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const cancel = useModalCancel(onCancel)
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
  const update = useSiteConnectionsUpdate({
    mutation: {
      onSuccess: (data) => {
        actionFeedback.success(t(($) => $.settings.connections.saved))
        return onDone(data)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connections.updateError),
          form,
        ),
    },
  })
  const pending = update.isPending
  async function save(body: UpdateConnectionInput) {
    await update.mutateAsync({ workspaceId, connectionId: record.id, data: body })
  }

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          <ProviderHeader workspaceId={workspaceId} providerId={record.providerId} />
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
          {accountSchema && (
            <>
              <Text variant="description" size="sm" c="dimmed">
                {t(($) => $.settings.connections.rotationHelp)}
              </Text>
              <form.AppField name="authorization" validators={setup.validators}>
                {(field) => (
                  <field.SchemaField
                    schema={accountSchema}
                    parts={setup.parts}
                    editing={{
                      secretNote: t(($) => $.settings.integrations.fields.secretKeep),
                    }}
                  />
                )}
              </form.AppField>
            </>
          )}
          <Group justify="end">
            {onCancel && (
              <Button variant="default" onClick={cancel}>
                {t(($) => $.actions.cancel)}
              </Button>
            )}
            <Button type="submit" loading={pending}>
              {t(($) => $.settings.connections.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </>
  )
}
