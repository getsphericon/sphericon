import { Alert, Box, Button, Group, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AutocompleteField, PasswordField, SelectField, TextField } from '../../forms/fields.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteConnectionsCreateMutation,
  siteConnectionsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { ConnectionResource, CreateConnectionInput } from '../../generated/site/types.gen.ts'
import { zCreateConnectionInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { LeaveDialog } from '../LeaveDialog.tsx'
import {
  readSetup,
  setupChoice,
  setupChoices,
  setupText,
  validSetupValue,
} from './providerSetup.ts'
import type { SetupField } from './providerSetup.ts'
import { SetupGuideLink } from './SetupGuideLink.tsx'
import { unconfirmedSaveHandler } from './unconfirmedSaveHandler.ts'

export function ConnectionForm({
  workspaceId,
  accountSchema,
  providerId,
  record,
  onBack,
  onDone,
  onUnconfirmedSave,
}: {
  onBack?: () => void
  workspaceId: string
  accountSchema: string | undefined
  providerId?: string
  record?: ConnectionResource
  onUnconfirmedSave?: () => void
  onDone: (connection: ConnectionResource) => void
}) {
  const { i18n, t } = useTranslation()
  const [reviewing, setReviewing] = useState(false)
  const schema = readSetup(accountSchema)
  const language = i18n.resolvedLanguage ?? i18n.language
  const fields = Object.entries(schema?.properties ?? {})
  const defaultValues: CreateConnectionInput = {
    name: record?.name ?? '',
    authorization: record ? {} : setupDefaults(fields),
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zCreateConnectionInput.superRefine((value, ctx) => {
        for (const [name, field] of fields) {
          const required = !record && (schema?.required.includes(name) ?? false)
          if (!validSetupValue(field, value.authorization[name] ?? '', required)) {
            ctx.addIssue({
              code: 'custom',
              path: ['authorization', name],
              message: t(($) => $.settings.connections.invalidSetting),
            })
          }
        }
      }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        if (!reviewing) {
          setReviewing(true)
          return undefined
        }
        const refusal = await refusedBy(formApi, save(value))
        if (refusal) {
          setReviewing(false)
        }
        return refusal
      },
    },
  })
  const create = useResourceMutation({
    mutation: siteConnectionsCreateMutation(),
    errorTitle: t(($) => $.settings.connections.createError),
    form,
    onDone,
    handleError: unconfirmedSaveHandler(onUnconfirmedSave),
  })
  const update = useResourceMutation({
    mutation: siteConnectionsUpdateMutation(),
    errorTitle: t(($) => $.settings.connections.updateError),
    form,
    onDone,
  })
  const pending = create.isPending || update.isPending
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const saveLabel = t(($) => $.settings.connections[record ? 'save' : 'add'])
  async function save(body: CreateConnectionInput) {
    const authorization = Object.fromEntries(
      Object.entries(body.authorization).filter(([, value]) => value !== ''),
    )
    const settings = { ...body, authorization }
    if (record) {
      await update.mutateAsync({ path: { workspaceId, id: record.id }, body: settings })
    } else {
      await create.mutateAsync({
        path: { workspaceId },
        body: { ...settings, ...(providerId ? { providerId } : {}) },
      })
    }
  }
  if (!record && !schema) {
    return <Alert>{t(($) => $.settings.providerCatalog.upgradeRequired)}</Alert>
  }

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          {reviewing && (
            <form.Subscribe selector={(state) => state.values}>
              {(values) => <ConnectionReview values={values} fields={fields} language={language} />}
            </form.Subscribe>
          )}
          <Box hidden={reviewing}>
            <Stack>
              <ConnectionIntro
                workspaceId={workspaceId}
                providerId={providerId ?? record?.providerId}
                schema={schema}
                language={language}
              />
              <form.AppField name="name">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.settings.connections.name)}
                    required
                    data-autofocus
                  />
                )}
              </form.AppField>
              {record && fields.length > 0 && (
                <Text size="sm" c="dimmed">
                  {t(($) => $.settings.connections.rotationHelp)}
                </Text>
              )}
              {fields.map(([name, definition]) => {
                const text = setupText(definition, language)
                const props = {
                  label: text.title ?? name,
                  description:
                    record && definition.writeOnly
                      ? [text.description, t(($) => $.settings.integrations.fields.secretKeep)]
                          .filter(Boolean)
                          .join(' ')
                      : text.description,
                  withAsterisk: !record && (schema?.required.includes(name) ?? false),
                }
                return (
                  <form.AppField key={name} name={`authorization.${name}`}>
                    {() => <AccountFieldInput definition={definition} {...props} />}
                  </form.AppField>
                )
              })}
            </Stack>
          </Box>
          <Group justify="end">
            {(reviewing || onBack) && (
              <Button
                type="button"
                variant="default"
                disabled={pending}
                onClick={reviewing ? () => setReviewing(false) : onBack}
              >
                {t(($) => $.settings.connections.back)}
              </Button>
            )}
            <Button type="submit" loading={pending}>
              {reviewing ? saveLabel : t(($) => $.settings.connections.review)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !pending} message={t(($) => $.leave.message)} />
    </>
  )
}

// A new account starts from the values its manifest suggests.
function setupDefaults(fields: [string, SetupField][]): Record<string, string> {
  return Object.fromEntries(
    fields.flatMap(([name, field]) => (field.default ? [[name, field.default]] : [])),
  )
}

// The input of an account field, by what its manifest says the field takes.
function AccountFieldInput({
  definition,
  ...props
}: {
  definition: SetupField
  label: string
  description: string | undefined
  withAsterisk: boolean
}) {
  if (definition.writeOnly) {
    return <PasswordField {...props} />
  }
  if (definition.enum?.length) {
    return <SelectField {...props} data={setupChoices(definition)} allowDeselect={false} />
  }
  if (definition.examples?.length) {
    return (
      <AutocompleteField
        {...props}
        clearable
        data={definition.examples}
        // Mantine matches the value the field holds, and people look a region up by its name.
        filter={({ options, search }) =>
          options.filter(
            (option) =>
              'value' in option &&
              `${option.value} ${setupChoice(definition, option.value)}`
                .toLowerCase()
                .includes(search.trim().toLowerCase()),
          )
        }
        renderOption={({ option }) => (
          <div>
            <Text size="sm">{setupChoice(definition, option.value)}</Text>
            <Text size="xs" c="dimmed">
              {option.value}
            </Text>
          </div>
        )}
      />
    )
  }
  return <TextField {...props} />
}

function ConnectionIntro({
  workspaceId,
  providerId,
  schema,
  language,
}: {
  workspaceId: string
  providerId: string | undefined
  schema: ReturnType<typeof readSetup>
  language: string
}) {
  const intro = schema ? setupText(schema, language) : undefined
  return (
    <>
      {intro?.title && <Text fw={500}>{intro.title}</Text>}
      {intro?.description && (
        <Text size="sm" c="dimmed">
          {intro.description}
        </Text>
      )}
      {schema && providerId && <SetupGuideLink workspaceId={workspaceId} providerId={providerId} />}
    </>
  )
}

function ConnectionReview({
  values,
  fields,
  language,
}: {
  values: CreateConnectionInput
  fields: [string, SetupField][]
  language: string
}) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Text fw={500}>{values.name}</Text>
      {fields.map(([name, field]) => {
        const value = values.authorization[name]
        if (!value) {
          return null
        }
        return (
          <Group key={name} justify="space-between">
            <Text>{setupText(field, language).title ?? name}</Text>
            <Text>
              {field.writeOnly
                ? t(($) => $.settings.connections.hiddenSetting)
                : setupChoice(field, value)}
            </Text>
          </Group>
        )
      })}
    </Stack>
  )
}
