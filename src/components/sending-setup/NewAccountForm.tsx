import { Box, Button, Group, SegmentedControl, Stack, Stepper } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useRef, useState } from 'react'
import type { KeyboardEvent } from 'react'
import { useTranslation } from 'react-i18next'

import { placeRefusals } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { schemaDefaults, useSchemaParts } from '../../forms/schemaForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteCreateConnectionInput as zSiteCreateConnectionInput } from '../../generated/site-orval/forms.ts'
import type {
  IntegrationChannel,
  SiteCreateConnectionInput,
  SiteProviderCatalogEntry,
} from '../../generated/site-orval/models.ts'
import { useSiteConnectionsCreate } from '../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { LeaveDialog } from '../LeaveDialog.tsx'
import { AdvancedSettings } from './AdvancedSettings.tsx'
import { accountFieldSections, genericSenderChannels, senderUseSchema } from './providerSetup.ts'
import type { FirstSenderValues } from './senderValues.ts'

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

type NewAccountValues = Pick<SiteCreateConnectionInput, 'name' | 'authorization'> & {
  sender: FirstSenderValues
}

// The first sender a Channel starts from: the Provider's use schema's defaults (ADR 0319).
function blankSenderOn(
  provider: SiteProviderCatalogEntry,
  channel: IntegrationChannel,
): FirstSenderValues {
  return {
    name: '',
    isDefault: false,
    config: {
      kind: 'generic',
      providerId: provider.providerId,
      channel,
      values: schemaDefaults(senderUseSchema(provider, channel)),
    },
  }
}

// Add account (ADR 0319): one form in two steps, the access from the Provider's account schema,
// then the first sender from its use schema. Next checks the first step in the browser; the account
// and its sender are saved together by one request, and a refusal of either comes back to the field
// it names, in the first step when it is the access.
// The names of the first step's fields: the account's name and its access.
const ofAccess = (name: string) => name === 'name' || name.startsWith('authorization')

export function NewAccountForm({
  workspaceId,
  provider,
  accountNames,
  onSaved,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
  accountNames: readonly string[]
  onSaved: (connectionId: string) => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const accountSchema = provider.accountSchema
  const access = useSchemaParts()
  const sender = useSchemaParts()
  const sections = accountFieldSections(accountSchema)
  const channels = genericSenderChannels(provider)
  const [channel, setChannel] = useState<IntegrationChannel | undefined>(channels[0])
  const [step, setStep] = useState(0)
  const checking = useRef(false)

  const defaultValues: NewAccountValues = {
    name: accountNameFor(provider.displayName, accountNames),
    authorization: schemaDefaults(accountSchema),
    // The page draws this form only for a Provider that has a Channel to send on.
    sender: blankSenderOn(provider, channel ?? 'email'),
  }
  const form = useAppForm({
    defaultValues,
    onSubmitInvalid: ({ formApi }) => {
      if (
        Object.entries(formApi.state.fieldMeta).some(
          ([name, meta]) => ofAccess(name) && (meta?.errors.length ?? 0) > 0,
        )
      ) {
        setStep(0)
      }
    },
    validators: {
      onDynamic: zSiteCreateConnectionInput
        .pick({ name: true, authorization: true, sender: true })
        .required({ sender: true }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        // Next validates the first step's fields with the submit cause, which also runs this
        // validator: the write is of the second step's Connect alone.
        if (checking.current) {
          return undefined
        }
        try {
          await create(value)
          return undefined
        } catch (error) {
          const refusal = placeRefusals(formApi, error)
          // A refusal of the access shows where the access is.
          if (Object.keys(refusal.fields).some((name) => ofAccess(name))) {
            setStep(0)
          }
          return { form: refusal.form ?? 'refused', fields: refusal.fields }
        }
      },
    },
  })
  const mutation = useSiteConnectionsCreate({
    mutation: {
      onSuccess: (connection) => onSaved(connection.id),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connections.createError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function create(value: NewAccountValues) {
    return await mutation.mutateAsync({
      workspaceId,
      data: {
        name: value.name,
        providerId: provider.providerId,
        authorization: value.authorization,
        sender: value.sender,
      },
    })
  }
  const pending = mutation.isPending
  const submitting = useSelector(form.store, (state) => state.isSubmitting)
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  async function next() {
    checking.current = true
    const answers = await Promise.all([
      form.validateField('name', 'submit'),
      form.validateField('authorization', 'submit'),
    ]).finally(() => {
      checking.current = false
    })
    if (answers.every((errors) => errors.length === 0)) {
      setStep(1)
    }
  }
  // Enter in the first step goes on to the second: the form is saved from the second.
  function onEnter(event: KeyboardEvent) {
    if (event.key === 'Enter' && event.target instanceof HTMLInputElement) {
      event.preventDefault()
      void next()
    }
  }

  const lookup = useSelector(form.store, (state) => state.values.authorization)
  const accessOf = { providerId: provider.providerId, authorization: lookup }
  const channelLabels: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.sendingProviders.messengers),
  }

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          <Stepper active={step} size="sm" allowNextStepsSelect={false}>
            <Stepper.Step label={t(($) => $.settings.sendingProviders.newAccount.access)} />
            <Stepper.Step label={t(($) => $.settings.sendingProviders.newAccount.firstSender)} />
          </Stepper>
          {/* Both steps stay mounted: a refusal finds its field only while the field is there. */}
          <Box display={step === 0 ? 'block' : 'none'} onKeyDown={onEnter}>
            <Stack>
              <form.AppField name="authorization" validators={access.validators}>
                {(field) => (
                  <field.SchemaField
                    schema={accountSchema}
                    parts={access.parts}
                    names={sections.main}
                  />
                )}
              </form.AppField>
              <AdvancedSettings form={form} fields={['name']}>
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
                  <form.AppField name="authorization" validators={access.validators}>
                    {(field) => (
                      <field.SchemaField
                        schema={accountSchema}
                        parts={access.parts}
                        names={sections.advanced}
                        whole={false}
                      />
                    )}
                  </form.AppField>
                )}
              </AdvancedSettings>
              <Group justify="end">
                <Button type="button" onClick={() => void next()}>
                  {t(($) => $.settings.sendingProviders.newAccount.next)}
                </Button>
              </Group>
            </Stack>
          </Box>
          <Box display={step === 1 ? 'block' : 'none'}>
            <Stack>
              {channels.length > 1 && channel !== undefined && (
                <SegmentedControl
                  data={channels.map((value) => ({ value, label: channelLabels[value] }))}
                  value={channel}
                  onChange={(value) => {
                    const picked = channels.find((item) => item === value)
                    if (picked) {
                      setChannel(picked)
                      form.setFieldValue('sender', blankSenderOn(provider, picked))
                    }
                  }}
                />
              )}
              {channel !== undefined && (
                <form.AppField name="sender.config.values" validators={sender.validators}>
                  {(field) => (
                    <field.SchemaField
                      key={channel}
                      schema={senderUseSchema(provider, channel)}
                      parts={sender.parts}
                      connection={
                        step === 1 ? { workspaceId, channel, access: accessOf } : undefined
                      }
                    />
                  )}
                </form.AppField>
              )}
              <Group justify="space-between">
                <Button
                  type="button"
                  variant="default"
                  disabled={pending}
                  onClick={() => setStep(0)}
                >
                  {t(($) => $.settings.connections.back)}
                </Button>
                <Button type="submit" loading={pending}>
                  {t(($) => $.settings.sendingProviders.connect.submit)}
                </Button>
              </Group>
            </Stack>
          </Box>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !submitting} message={t(($) => $.leave.message)} />
    </>
  )
}
