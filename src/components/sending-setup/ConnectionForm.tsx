import { Button, Group, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteConnectionsUpdateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { ConnectionResource, UpdateConnectionInput } from '../../generated/site/types.gen.ts'
import { zUpdateConnectionInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { LeaveDialog } from '../LeaveDialog.tsx'
import { AccountFieldInput } from './AccountFieldInput.tsx'
import { ProviderHeader } from './ProviderHeader.tsx'
import { readSetup, setupText, validSetupValue } from './providerSetup.ts'

// ConnectionForm changes an account's name and credentials. An account is made on its Provider's
// page (ADR 0299), by ConnectProviderForm.
export function ConnectionForm({
  workspaceId,
  accountSchema,
  record,
  onDone,
  onCancel,
  credentialsOnly = false,
}: {
  workspaceId: string
  accountSchema: string | undefined
  record: ConnectionResource
  onDone: (connection: ConnectionResource) => void
  onCancel?: () => void
  credentialsOnly?: boolean
}) {
  const { i18n, t } = useTranslation()
  const bot = record.providerId === 'telegram'
  const schema = readSetup(accountSchema)
  const language = i18n.resolvedLanguage ?? i18n.language
  const fields = Object.entries(schema?.properties ?? {})
  const defaultValues: UpdateConnectionInput = {
    name: record.name,
    authorization: {},
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zUpdateConnectionInput.superRefine((value, ctx) => {
        for (const [name, field] of fields) {
          if (!validSetupValue(field, value.authorization?.[name] ?? '', false)) {
            ctx.addIssue({
              code: 'custom',
              path: ['authorization', name],
              message: t(($) => $.settings.connections.invalidSetting),
            })
          }
        }
      }),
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
    const authorization = Object.fromEntries(
      Object.entries(body.authorization ?? {}).filter(([, value]) => value !== ''),
    )
    const settings = { ...body, authorization }
    await update.mutateAsync({ path: { workspaceId, id: record.id }, body: settings })
  }

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          <ProviderHeader workspaceId={workspaceId} providerId={record.providerId} />
          <Stack>
            <ConnectionIntro schema={schema} language={language} />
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
            {!bot && fields.length > 0 && (
              <Text variant="description" size="sm" c="dimmed">
                {t(($) => $.settings.connections.rotationHelp)}
              </Text>
            )}
            {fields.map(([name, definition]) => {
              const text = setupText(definition, language)
              const props = {
                label: text.title ?? name,
                description: definition.writeOnly
                  ? [
                      bot ? t(($) => $.settings.connections.rotateBot) : text.description,
                      t(($) => $.settings.integrations.fields.secretKeep),
                    ]
                      .filter(Boolean)
                      .join(' ')
                  : text.description,
              }
              return (
                <form.AppField key={name} name={`authorization.${name}`}>
                  {() => <AccountFieldInput definition={definition} {...props} />}
                </form.AppField>
              )
            })}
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

function ConnectionIntro({
  schema,
  language,
}: {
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
    </>
  )
}
