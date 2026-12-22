import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import {
  optionsOf,
  parseSchema,
  schemaDefaults,
  useSchemaParts,
} from '../../../forms/schemaForm.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteCreateConnectionInput } from '../../../generated/site-orval/forms.ts'
import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'
import { useSiteConnectionsCreate } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

export function DataSourceConnectionForm({
  workspaceId,
  provider,
  onCancel,
  onSaved,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
  onCancel: () => void
  onSaved: (id: string) => void
}) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const schema = useSchemaParts()
  const form = useAppForm({
    defaultValues: {
      name: provider.displayName,
      authorization: schemaDefaults(provider.accountSchema),
    },
    validators: {
      onDynamic: SiteCreateConnectionInput.pick({ name: true, authorization: true }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const create = useSiteConnectionsCreate({
    mutation: {
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.connections.createError),
          form,
        ),
    },
  })
  async function save(value: { name: string; authorization: Record<string, string> }) {
    // A callback of the call: it does not run once the dialog is gone.
    await create.mutateAsync(
      { workspaceId, data: { ...value, providerId: provider.providerId } },
      { onSuccess: ({ id }) => onSaved(id) },
    )
  }
  const values = useSelector(form.store, (state) => state.values.authorization)
  const properties = provider.accountSchema
    ? (parseSchema(provider.accountSchema).properties ?? {})
    : {}
  const authorization = Object.fromEntries(
    Object.entries(values).filter(([name]) => {
      const property = properties[name]
      return typeof property === 'object' && !optionsOf(property)
    }),
  )
  return (
    <>
      <SaveForm form={form} pending={create.isPending}>
        <Stack>
          <form.AppField name="name">
            {(field) => (
              <field.TextField
                required
                data-autofocus
                label={t(($) => $.settings.connections.name)}
              />
            )}
          </form.AppField>
          {provider.accountSchema && (
            <form.AppField name="authorization" validators={schema.validators}>
              {(field) => (
                <field.SchemaField
                  schema={provider.accountSchema}
                  parts={schema.parts}
                  connection={{
                    workspaceId,
                    access: { providerId: provider.providerId, authorization },
                  }}
                />
              )}
            </form.AppField>
          )}
          <Group justify="end">
            <Button variant="default" onClick={onCancel}>
              {t(($) => $.actions.cancel)}
            </Button>
            <Button type="submit" loading={create.isPending}>
              {t(($) => $.settings.connections.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={create.isPending} />
      </form.AppForm>
    </>
  )
}
