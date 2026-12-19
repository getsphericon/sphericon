import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { placeFieldErrors, placeRefusals, refusalsAt, refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { breaksRules, schemaDefaults, useSchemaParts } from '../../forms/schemaForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteSendingSetupCreateAccountMutation,
  siteSendingSetupCreateKnownSenderMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  CreateAccountSetupInput,
  CreateKnownSenderSetupInput,
  SendingSetupOutcome,
  SiteProviderCatalogEntry,
} from '../../generated/site/types.gen.ts'
import {
  zCreateAccountSetupInput,
  zCreateKnownSenderSetupInput,
} from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import {
  getProblemFieldErrors,
  hasErrorStatus,
  isIdempotencyKeyReusedError,
} from '../../utils/apiErrors.ts'
import { LeaveDialog } from '../LeaveDialog.tsx'
import { AdvancedSettings } from './AdvancedSettings.tsx'
import { accountFieldSections } from './providerSetup.ts'
import type { ConnectTile } from './providerSetup.ts'
import { advancedSenderFields, blankKnownSender, SenderFields } from './SenderFields.tsx'
import type { KnownSenderValues } from './SenderFields.tsx'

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

// This form collects a new account and a first sender whose inputs are already known.
export function ConnectProviderForm({
  workspaceId,
  provider,
  tile,
  accountNames,
  savedAccountName,
  hasActive,
  onBack,
  onSaved,
  submission,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
  tile: ConnectTile
  accountNames: readonly string[]
  savedAccountName?: string | undefined
  hasActive: boolean
  onBack: (() => void) | undefined
  onSaved: (outcome: SendingSetupOutcome) => void
  submission: SetupSubmission
}) {
  const { t } = useTranslation()
  const schema = provider.accountSchema
  const setup = useSchemaParts()
  const sections = accountFieldSections(schema)
  const bot = tile === 'connectedTelegram'

  const defaultValues: ConnectValues = {
    name: savedAccountName ?? accountNameFor(provider.displayName, accountNames),
    authorization: schemaDefaults(schema),
    sender: blankKnownSender(tile, provider.smsSendSchema),
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zCreateKnownSenderSetupInput.pick({
        name: true,
        authorization: true,
        sender: true,
      }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        try {
          const result = await connect(value)
          if (result.state === 'senderRequired') {
            const errors = Object.fromEntries(
              Object.entries(result.errors).map(([field, reasons]) => [`sender.${field}`, reasons]),
            )
            return { form: 'refused', fields: placeFieldErrors(formApi, errors).fields }
          }
          return undefined
        } catch (error) {
          return { form: 'refused', fields: placeRefusals(formApi, error).fields }
        }
      },
    },
  })
  const mutation = useResourceMutation({
    mutation: siteSendingSetupCreateKnownSenderMutation(),
    errorTitle: t(($) => $.settings.connections.createError),
    form,
    handleError: (error) => {
      if (isIdempotencyKeyReusedError(error)) {
        submission.recover()
        return false
      }
      if (hasErrorStatus(error, [400]) || getProblemFieldErrors(error)) {
        submission.clear()
        return false
      }
      submission.recover()
      return true
    },
  })
  async function connect(value: ConnectValues) {
    const submissionId = submission.start()
    const outcome = await mutation.mutateAsync({
      path: { workspaceId },
      body: {
        submissionId,
        name: value.name,
        providerId: provider.providerId,
        authorization: value.authorization,
        sender: bot ? { ...value.sender, name: value.name } : value.sender,
      },
    })
    onSaved(outcome)
    return outcome
  }
  const pending = mutation.isPending
  const submitting = useSelector(form.store, (state) => state.isSubmitting)
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const refusedInAdvanced = useSelector(form.store, (state) =>
    advancedAccountRefused(schema, sections.advanced, state),
  )
  const senderProps = {
    form,
    fields: 'sender' as const,
    workspaceId,
    tile,
    hasActive,
    smsSetup: { ...setup, schemaFor: () => provider.smsSendSchema || undefined },
  }
  const advancedNames = [
    ...(bot ? [] : ['name']),
    ...advancedSenderFields(tile, hasActive).map((name) => `sender.${name}`),
  ]

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          {bot && (
            <form.AppField name="name">
              {(field) => (
                <field.TextField label={t(($) => $.settings.connections.name)} required />
              )}
            </form.AppField>
          )}
          <form.AppField name="authorization" validators={setup.validators}>
            {(field) => (
              <field.SchemaField schema={schema} parts={setup.parts} names={sections.main} />
            )}
          </form.AppField>
          <SenderFields {...senderProps} section="required" />
          <AdvancedSettings form={form} fields={advancedNames} refused={refusedInAdvanced}>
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
            {sections.advanced.length > 0 && (
              <form.AppField name="authorization" validators={setup.validators}>
                {(field) => (
                  <field.SchemaField
                    schema={schema}
                    parts={setup.parts}
                    names={sections.advanced}
                    whole={false}
                  />
                )}
              </form.AppField>
            )}
            <SenderFields {...senderProps} section="advanced" />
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

type ConnectValues = Pick<CreateKnownSenderSetupInput, 'name' | 'authorization'> & {
  sender: KnownSenderValues
}

// Advanced settings opens before a refusal under it can be overlooked.
function advancedAccountRefused(
  schema: string,
  names: readonly string[],
  state: {
    fieldMeta: Parameters<typeof refusalsAt>[0]
    submissionAttempts: number
    values: { authorization: AccountValues['authorization'] }
  },
) {
  if (names.length === 0) {
    return false
  }
  const refused = refusalsAt(state.fieldMeta, 'authorization').some(({ path }) =>
    names.includes(path),
  )
  return (
    refused ||
    (state.submissionAttempts > 0 && breaksRules(schema, names, state.values.authorization))
  )
}

type AccountValues = Pick<CreateAccountSetupInput, 'name' | 'authorization'>

interface SetupSubmission {
  start: () => string
  clear: () => void
  recover: () => void
}

export function ConnectAccountForm({
  workspaceId,
  provider,
  accountNames,
  onBack,
  onSaved,
  accountSubmission,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
  accountNames: readonly string[]
  onBack: (() => void) | undefined
  onSaved: (connectionId: string) => void
  accountSubmission: SetupSubmission
}) {
  const { t } = useTranslation()
  const schema = provider.accountSchema
  const setup = useSchemaParts()
  const sections = accountFieldSections(schema)
  const defaultValues: AccountValues = {
    name: accountNameFor(provider.displayName, accountNames),
    authorization: schemaDefaults(schema),
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zCreateAccountSetupInput.pick({ name: true, authorization: true }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useResourceMutation({
    mutation: siteSendingSetupCreateAccountMutation(),
    errorTitle: t(($) => $.settings.connections.createError),
    form,
    handleError: (error) => {
      if (hasErrorStatus(error, [400, 422])) {
        accountSubmission.clear()
        return false
      }
      accountSubmission.recover()
      return true
    },
  })
  async function save(value: AccountValues) {
    const result = await mutation.mutateAsync({
      path: { workspaceId },
      body: {
        ...value,
        providerId: provider.providerId,
        submissionId: accountSubmission.start(),
      },
    })
    if (result.state === 'saved') {
      onSaved(result.connectionId)
      accountSubmission.clear()
    } else {
      accountSubmission.recover()
    }
  }
  const submitting = useSelector(form.store, (state) => state.isSubmitting)
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const refusedInAdvanced = useSelector(form.store, (state) =>
    advancedAccountRefused(schema, sections.advanced, state),
  )

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="authorization" validators={setup.validators}>
            {(field) => (
              <field.SchemaField schema={schema} parts={setup.parts} names={sections.main} />
            )}
          </form.AppField>
          <AdvancedSettings form={form} fields={['name']} refused={refusedInAdvanced}>
            <form.AppField name="name">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.sendingProviders.connect.accountName)}
                  description={t(($) => $.settings.sendingProviders.connect.accountNameHint)}
                  required
                />
              )}
            </form.AppField>
            {sections.advanced.length > 0 && (
              <form.AppField name="authorization" validators={setup.validators}>
                {(field) => (
                  <field.SchemaField
                    schema={schema}
                    parts={setup.parts}
                    names={sections.advanced}
                    whole={false}
                  />
                )}
              </form.AppField>
            )}
          </AdvancedSettings>
          <Group justify="end">
            {onBack && (
              <Button
                type="button"
                variant="default"
                disabled={mutation.isPending}
                onClick={onBack}
              >
                {t(($) => $.settings.connections.back)}
              </Button>
            )}
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.settings.sendingProviders.connect.submit)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !submitting} message={t(($) => $.leave.message)} />
    </>
  )
}
