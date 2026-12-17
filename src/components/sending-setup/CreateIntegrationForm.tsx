import { Alert, Button, Collapse, Group, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteIntegrationsCreateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { zSiteCreateIntegrationInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { ConfigFields, FromNameField } from './integrationFields.tsx'
import { ProviderLimitFields } from './ProviderLimitFields.tsx'
import { useSmsSenderSetup } from './providerSetup.ts'
import type { ConnectTile } from './providerSetup.ts'
import { unconfirmedSaveHandler } from './unconfirmedSaveHandler.ts'

// The new Integration as the form holds it.
type CreateValues = z.input<typeof zSiteCreateIntegrationInput>

const BLANK_CONFIG: Record<
  ConnectTile,
  Extract<CreateValues['config'], { connectionId: string }>
> = {
  connectedSes: {
    kind: 'connectedSes',
    connectionId: '',
    from: '',
    fromName: '',
    configurationSet: '',
  },
  connectedSmtp: { kind: 'connectedSmtp', connectionId: '', from: '', fromName: '' },
  connectedSms: { kind: 'connectedSms', connectionId: '', from: '' },
  connectedTelegram: { kind: 'connectedTelegram', connectionId: '' },
}

// The form that connects a provider, mounted per tile. The server names an Integration left
// unnamed after where it sends from, and makes the first of a Channel its default; a later one is
// the default when asked (`hasActive` offers the choice).
export function CreateIntegrationForm({
  workspaceId,
  tile,
  hasActive,
  connectionId,
  onBack,
  onDone,
  onUnconfirmedSave,
}: {
  workspaceId: string
  tile: ConnectTile
  hasActive: boolean
  connectionId?: string
  onBack: () => void
  onUnconfirmedSave?: () => void
  onDone: (sender: SiteIntegrationResource) => void
}) {
  const { t } = useTranslation()
  const [advanced, { toggle: toggleAdvanced }] = useDisclosure(false)
  const values: CreateValues = {
    name: '',
    isDefault: false,
    maxPerSecond: null,
    maxPerDay: null,
    config: { ...BLANK_CONFIG[tile], connectionId: connectionId ?? '' },
  }
  const senderSetup = useSmsSenderSetup(workspaceId, tile === 'connectedSms')
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteCreateIntegrationInput.superRefine((value, ctx) =>
        senderSetup.refine(value.config, ctx),
      ),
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
    handleError: unconfirmedSaveHandler(onUnconfirmedSave),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: CreateValues) {
    await mutation.mutateAsync({ path: { workspaceId }, body })
  }
  const showLimits = tile === 'connectedSes'
  const limitFields = (
    <ProviderLimitFields
      form={form}
      fields={{ maxPerSecond: 'maxPerSecond', maxPerDay: 'maxPerDay' }}
      required={false}
    />
  )

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        {tile === 'connectedTelegram' ? (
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
          workspaceId={workspaceId}
          fixedConnection={Boolean(connectionId)}
          smsFieldsFor={senderSetup.fieldsFor}
        />
        {connectionId && <FromNameField form={form} fields={{ config: 'config' }} />}
        {showLimits && limitFields}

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
              {!connectionId && <FromNameField form={form} fields={{ config: 'config' }} />}
            </Group>
            {showLimits ? null : limitFields}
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
          <Button variant="default" disabled={mutation.isPending} onClick={onBack}>
            {connectionId ? t(($) => $.actions.cancel) : t(($) => $.settings.integrations.back)}
          </Button>
          <Button type="submit" loading={mutation.isPending}>
            {connectionId
              ? t(($) => $.settings.sendingProviders.addSender)
              : t(($) => $.settings.integrations.create)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}
