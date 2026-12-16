import { Alert, Button, Collapse, Group, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteIntegrationsCreateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { IntegrationProvider } from '../../generated/site/types.gen.ts'
import { zSiteCreateIntegrationInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { ConfigFields, FromNameField } from './integrationFields.tsx'
import { ProviderLimitFields } from './ProviderLimitFields.tsx'

// The provider a create form connects: SES-compatible services speak the SES API at an endpoint of
// their own. The Test inbox takes no form.
export type ConnectTile = Exclude<IntegrationProvider, 'inbox'> | 'sesCompatible'

// The new Integration as the form holds it: the create's input (ADR 0206).
type CreateValues = z.input<typeof zSiteCreateIntegrationInput>
type ConfigValues = CreateValues['config']

const BLANK_SES: ConfigValues = {
  kind: 'ses',
  region: '',
  accessKeyId: '',
  secretAccessKey: '',
  from: '',
  fromName: '',
  configurationSet: '',
}

// Each provider's blank credentials, by tile.
const BLANK_CONFIG: Record<ConnectTile, ConfigValues> = {
  ses: BLANK_SES,
  sesCompatible: { ...BLANK_SES, kind: 'sesCompatible', endpoint: '' },
  smtp: {
    kind: 'smtp',
    host: '',
    port: 587,
    username: '',
    password: '',
    from: '',
    fromName: '',
  },
  telegram: { kind: 'telegram', token: '' },
  smsHttp: { kind: 'smsHttp', endpoint: '', accountId: '', secret: '', from: '' },
  twilio: {
    kind: 'twilioApiKey',
    accountSid: '',
    apiKeySid: '',
    secret: '',
    from: '',
  },
}

const SHOW_TELEGRAM_WARNING: Record<ConnectTile, boolean> = {
  ses: false,
  sesCompatible: false,
  smsHttp: false,
  smtp: false,
  telegram: true,
  twilio: false,
}

// The form that connects a provider, mounted per tile. The server names an Integration left
// unnamed after where it sends from, and makes the first of a Channel its default; a later one is
// the default when asked (`hasActive` offers the choice).
export function CreateIntegrationForm({
  workspaceId,
  tile,
  hasActive,
  onBack,
  onDone,
}: {
  workspaceId: string
  tile: ConnectTile
  hasActive: boolean
  onBack: () => void
  onDone: () => void
}) {
  const { t } = useTranslation()
  const [advanced, { toggle: toggleAdvanced }] = useDisclosure(false)
  const values: CreateValues = {
    name: '',
    isDefault: false,
    maxPerSecond: null,
    maxPerDay: null,
    config: BLANK_CONFIG[tile],
    // A Twilio account signs its callbacks with its Auth Token: the one it sends with, which the
    // server fills in when this is left blank, or this setting of its twilio adapter beside an API
    // key.
    ...(tile === 'twilio' ? { inbound: { adapter: 'twilio' as const, authToken: '' } } : {}),
  }
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteCreateIntegrationInput,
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
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: CreateValues) {
    await mutation.mutateAsync({ path: { workspaceId }, body })
  }
  const compatible = tile === 'sesCompatible'
  // An SES-compatible service needs its Provider limit (ADR 0067), so there the fields are required
  // and shown beside the credentials; for any other provider they are optional, in Advanced settings.
  const limitFields = (
    <ProviderLimitFields
      form={form}
      fields={{ maxPerSecond: 'maxPerSecond', maxPerDay: 'maxPerDay' }}
      required={compatible}
    />
  )

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        {SHOW_TELEGRAM_WARNING[tile] ? (
          <Alert
            color="yellow"
            variant="light"
            title={t(($) => $.settings.integrations.telegramWarning.title)}
          >
            {t(($) => $.settings.integrations.telegramWarning.body)}
          </Alert>
        ) : null}
        <ConfigFields
          form={form}
          fields={{ config: 'config' }}
          stored={false}
          accessKeyIdLast4=""
          authToken={
            <form.AppField name="inbound.authToken">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.fields.authToken)}
                  description={t(($) => $.settings.integrations.fields.authTokenHint)}
                  type="password"
                  withAsterisk
                />
              )}
            </form.AppField>
          }
        />
        {compatible ? (
          <>
            <Text c="dimmed" size="sm">
              {t(($) => $.settings.integrations.providerLimit.descriptionRequired)}
            </Text>
            {limitFields}
          </>
        ) : null}

        <Group>
          <Button variant="subtle" onClick={toggleAdvanced}>
            {t(($) => $.settings.integrations.advanced)}
          </Button>
        </Group>
        <Collapse expanded={advanced}>
          <Stack>
            <Group grow align="flex-start">
              <form.AppField name="name">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.settings.integrations.nameLabel)}
                    description={t(($) => $.settings.integrations.nameHint)}
                  />
                )}
              </form.AppField>
              <FromNameField form={form} fields={{ config: 'config' }} />
            </Group>
            {compatible ? null : limitFields}
            {hasActive ? (
              <form.AppField name="isDefault">
                {(field) => (
                  <field.CheckboxField label={t(($) => $.settings.integrations.makeDefault)} />
                )}
              </form.AppField>
            ) : null}
          </Stack>
        </Collapse>

        <Group justify="space-between">
          <Button variant="default" onClick={onBack}>
            {t(($) => $.settings.integrations.back)}
          </Button>
          <Button type="submit" loading={mutation.isPending}>
            {t(($) => $.settings.integrations.create)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}
