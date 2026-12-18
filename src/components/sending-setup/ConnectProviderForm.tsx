import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import type { AnyFormApi } from '@tanstack/react-form'
import { omit } from 'es-toolkit'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { placeRefusals } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteConnectionsCreateMutation,
  siteIntegrationsCreateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectedTelegramConfig,
  ConnectionResource,
  CreateConnectionInput,
  SiteProviderCatalogEntry,
} from '../../generated/site/types.gen.ts'
import {
  zCreateConnectionInput,
  zSiteCreateIntegrationInput,
} from '../../generated/site/zod.gen.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { LeaveDialog } from '../LeaveDialog.tsx'
import { AccountFieldInput } from './AccountFieldInput.tsx'
import { AdvancedSettings } from './AdvancedSettings.tsx'
import {
  readSetup,
  setupDefaults,
  setupText,
  unsavedAccountConfig,
  validSetupValue,
} from './providerSetup.ts'
import type { ConnectTile, SetupField } from './providerSetup.ts'
import {
  advancedSenderFields,
  blankSender,
  SENDER_FIELDS,
  SenderFields,
  withConnection,
} from './SenderFields.tsx'
import type { SenderValues } from './SenderFields.tsx'
import { unconfirmedSaveHandler } from './unconfirmedSaveHandler.ts'

// The sender's name has a field of its own beside the account's.
const SENDER_NAME = 'senderName'
const FORM_SENDER_FIELDS = { ...SENDER_FIELDS, name: SENDER_NAME } as const

// The name of the new account: the Provider's, or the first of "Name 2", "Name 3" that none of the
// Workspace's accounts has.
function accountNameFor(providerName: string, taken: readonly string[]) {
  const used = new Set(taken.map((name) => name.trim().toLowerCase()))
  let name = providerName
  for (let number = 2; used.has(name.toLowerCase()); number += 1) {
    name = `${providerName} ${number}`
  }
  return name
}

// A Provider whose senders its own list offers (SMS numbers) has the sender chosen once the account
// is saved and checked, since the list is read through the account.
function senderChosenAfterAccount(tile: ConnectTile, senderFields: SetupField | undefined) {
  return tile === 'connectedSms' && (senderFields === undefined || 'x-options' in senderFields)
}

// The form of a Provider's page before any account: the account and its first sender, written one
// after the other behind one button (ADR 0299). It asks for the fields the schemas require and
// leaves the rest under Advanced settings; a Provider that offers its senders from a list asks for
// the account alone, and the page goes on to the sender once it is saved.
export function ConnectProviderForm({
  workspaceId,
  provider,
  tile,
  accountNames,
  activeBots,
  hasActive,
  onBack,
  onSaved,
  onUnconfirmedSave,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
  tile: ConnectTile
  accountNames: readonly string[]
  activeBots: readonly ConnectedTelegramConfig[]
  hasActive: boolean
  onBack: (() => void) | undefined
  // Called with the saved account and where the person goes on: to the account, or, when the sender
  // is chosen from the account's own list, to the sender's step of this page.
  onSaved: (account: ConnectionResource, next: 'account' | 'sender') => void
  onUnconfirmedSave: () => void
}) {
  const { i18n, t } = useTranslation()
  const notify = useNotify()
  const language = i18n.resolvedLanguage ?? i18n.language
  const schema = readSetup(provider.accountSchema)
  const fields = Object.entries(schema?.properties ?? {})
  const smsFields =
    tile === 'connectedSms' ? readSetup(provider.smsSendSchema)?.properties : undefined
  const bot = tile === 'connectedTelegram'
  const deferred = senderChosenAfterAccount(tile, smsFields?.from)
  const isMain = (name: string, field: SetupField) =>
    (schema?.required.includes(name) ?? false) && field.default === undefined
  const sender = zSiteCreateIntegrationInput.shape
  const main = fields.filter(([name, field]) => isMain(name, field))
  const advanced = fields.filter(([name, field]) => !isMain(name, field))

  const defaultValues: ConnectValues = {
    ...omit(blankSender(tile, ''), ['name']),
    name: accountNameFor(provider.displayName, accountNames),
    authorization: setupDefaults(fields),
    [SENDER_NAME]: '',
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: z
        .object({
          name: zCreateConnectionInput.shape.name,
          authorization: zCreateConnectionInput.shape.authorization,
          [SENDER_NAME]: sender.name,
          isDefault: sender.isDefault,
          maxPerSecond: sender.maxPerSecond,
          maxPerDay: sender.maxPerDay,
          config: z.custom<SenderValues['config']>().superRefine((config, ctx) => {
            // A Provider that lists its senders asks for the sender after the account is saved.
            if (!deferred) {
              for (const issue of unsavedAccountConfig(tile).safeParse(config).error?.issues ??
                []) {
                ctx.addIssue({ code: 'custom', path: issue.path, message: issue.message })
              }
            }
          }),
        })
        .superRefine((value, ctx) => {
          for (const [name, field] of fields) {
            const required = schema?.required.includes(name) ?? false
            if (!validSetupValue(field, value.authorization[name] ?? '', required)) {
              ctx.addIssue({
                code: 'custom',
                path: ['authorization', name],
                message: t(($) => $.settings.connections.invalidSetting),
              })
            }
          }
          // Tokens for the same bot share the numeric prefix, even after rotation. Catch a
          // known duplicate before writing an unused account. The server still owns the claim.
          if (bot) {
            const id = value.authorization.token?.trim().split(':')[0]
            const existing = activeBots.find(({ botId }) => String(botId) === id)
            if (existing) {
              ctx.addIssue({
                code: 'custom',
                path: ['authorization', 'token'],
                message: t(($) => $.settings.sendingProviders.connect.alreadyConnected, {
                  username: existing.username,
                }),
              })
            }
          }
          const from = smsFields?.from
          if (!deferred && from && !validSetupValue(from, senderFrom(value.config), true)) {
            ctx.addIssue({
              code: 'custom',
              path: ['config', 'from'],
              message: t(($) => $.settings.connections.invalidSetting),
            })
          }
        }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => connect(value, formApi),
    },
  })
  const createAccount = useResourceMutation({
    mutation: siteConnectionsCreateMutation(),
    errorTitle: t(($) => $.settings.connections.createError),
    form,
    handleError: unconfirmedSaveHandler(onUnconfirmedSave),
  })
  const createSender = useResourceMutation({
    mutation: siteIntegrationsCreateMutation(),
    successMessage: t(($) => $.settings.integrations.saved),
    errorTitle: t(($) => $.settings.integrations.createError),
    handleError: unconfirmedSaveHandler(() => {
      notify({
        outcome: 'warning',
        title: t(($) => $.settings.sendingProviders.saveUnconfirmed),
        message: t(($) => $.settings.sendingProviders.account.saveUnconfirmed),
      })
    }),
  })
  // The form's submit and the mutations each name the other: a function declaration is hoisted.
  async function connect(value: ConnectValues, formApi: AnyFormApi): Promise<Refused> {
    let account: ConnectionResource
    try {
      account = await createAccount.mutateAsync({
        path: { workspaceId },
        body: {
          name: value.name,
          providerId: provider.providerId,
          authorization: Object.fromEntries(
            Object.entries(value.authorization).filter(([, text]) => text !== ''),
          ),
        },
      })
    } catch (error) {
      return { form: 'refused', fields: placeRefusals(formApi, error).fields }
    }
    if (deferred) {
      onSaved(account, 'sender')
      return undefined
    }
    try {
      await createSender.mutateAsync({
        path: { workspaceId },
        body: {
          ...omit(value, ['name', 'authorization', SENDER_NAME]),
          name: bot ? value.name : (value[SENDER_NAME] ?? ''),
          config: withConnection(value.config, account.id),
        },
      })
    } catch {
      // The account is saved and stays: the person adds the sender on the account's page, where
      // the toast of the refusal (or of the lost answer) was shown.
    }
    onSaved(account, 'account')
    return undefined
  }
  const pending = createAccount.isPending || createSender.isPending
  const submitting = useSelector(form.store, (state) => state.isSubmitting)
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  if (!schema) {
    return <Alert>{t(($) => $.settings.providerCatalog.upgradeRequired)}</Alert>
  }
  const intro = setupText(schema, language)
  const accountField = ([name, definition]: [string, SetupField]) => {
    const text = setupText(definition, language)
    return (
      <form.AppField key={name} name={`authorization.${name}`}>
        {() => (
          <AccountFieldInput
            definition={definition}
            label={text.title ?? name}
            description={text.description}
            withAsterisk={schema.required.includes(name)}
          />
        )}
      </form.AppField>
    )
  }
  const senderProps = {
    form,
    fields: FORM_SENDER_FIELDS,
    workspaceId,
    tile,
    hasActive,
    smsFieldsFor: smsFields ? () => smsFields : undefined,
  }
  const advancedNames = [
    ...(bot ? [] : ['name']),
    ...advanced.map(([name]) => `authorization.${name}`),
    ...(deferred
      ? []
      : advancedSenderFields(tile, hasActive).map((name) =>
          name === 'name' ? SENDER_NAME : name,
        )),
  ]

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          {intro.title && <Text fw={500}>{intro.title}</Text>}
          {intro.description && (
            <Text variant="description" size="sm" c="dimmed">
              {intro.description}
            </Text>
          )}
          {bot && (
            <form.AppField name="name">
              {(field) => (
                <field.TextField label={t(($) => $.settings.connections.name)} required />
              )}
            </form.AppField>
          )}
          {main.map((field) => accountField(field))}
          {!deferred && <SenderFields {...senderProps} section="required" />}
          <AdvancedSettings form={form} fields={advancedNames}>
            {!bot && (
              <form.AppField name="name">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.settings.sendingProviders.connect.accountName)}
                    description={t(($) => $.settings.sendingProviders.connect.accountNameHint)}
                    required
                  />
                )}
              </form.AppField>
            )}
            {advanced.map((field) => accountField(field))}
            {!deferred && <SenderFields {...senderProps} section="advanced" />}
          </AdvancedSettings>
          <Group justify="end">
            {onBack && (
              <Button type="button" variant="default" disabled={pending} onClick={onBack}>
                {t(($) => $.settings.connections.back)}
              </Button>
            )}
            <Button type="submit" loading={pending}>
              {t(($) => $.settings.sendingProviders.connect.submit)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !submitting} message={t(($) => $.leave.message)} />
    </>
  )
}

// What an SMS sender sends from, as typed.
function senderFrom(config: SenderValues['config']) {
  return 'from' in config ? config.from.trim() : ''
}

// The values the form holds: the account's, and the sender's under their own names.
type ConnectValues = Pick<CreateConnectionInput, 'name' | 'authorization'> & {
  [SENDER_NAME]?: string
} & Pick<SenderValues, 'isDefault' | 'maxPerSecond' | 'maxPerDay' | 'config'>
