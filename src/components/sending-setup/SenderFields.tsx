import { Alert } from '@mantine/core'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { withFieldGroup } from '../../forms/useAppForm.ts'
import type { zSiteCreateIntegrationInput } from '../../generated/site/zod.gen.ts'
import { ConfigFields, FromNameField } from './integrationFields.tsx'
import { ProviderLimitFields } from './ProviderLimitFields.tsx'
import { advancedConfigFields } from './providerSetup.ts'
import type { ConnectTile, SetupField } from './providerSetup.ts'

// The new sender as a form holds it.
export type SenderValues = z.input<typeof zSiteCreateIntegrationInput>

const BLANK_CONFIG: Record<
  ConnectTile,
  Extract<SenderValues['config'], { connectionId: string }>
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

// The sender a form starts from, on the account `connectionId`.
export function blankSender(tile: ConnectTile, connectionId: string): SenderValues {
  return {
    name: '',
    isDefault: false,
    maxPerSecond: null,
    maxPerDay: null,
    config: { ...BLANK_CONFIG[tile], connectionId },
  }
}

// The sender's config on another account.
export function withConnection(
  config: SenderValues['config'],
  connectionId: string,
): SenderValues['config'] {
  return 'connectionId' in config ? { ...config, connectionId } : config
}

// The names a sender's fields have in a form that holds it as it is.
export const SENDER_FIELDS = {
  name: 'name',
  isDefault: 'isDefault',
  maxPerSecond: 'maxPerSecond',
  maxPerDay: 'maxPerDay',
  config: 'config',
} as const

// The paths of the sender's fields that sit under Advanced settings, as the form names them: the
// ones always there, and the config fields the contract's schema does not ask for up front.
export function advancedSenderFields(tile: ConnectTile, hasActive: boolean) {
  return [
    ...(tile === 'connectedTelegram' ? [] : ['name']),
    'maxPerSecond',
    'maxPerDay',
    ...(hasActive ? ['isDefault'] : []),
    ...advancedConfigFields(tile),
  ]
}

// The props a group starts from, typed as what they hold: a literal in the group's own props widens
// to string.
const startingProps: {
  workspaceId: string
  section: 'required' | 'advanced'
  tile: ConnectTile
  hasActive: boolean
  smsFieldsFor: ((connectionId: string) => Record<string, SetupField> | undefined) | undefined
} = {
  workspaceId: '',
  section: 'required',
  tile: 'connectedSmtp',
  hasActive: false,
  smsFieldsFor: undefined,
}

// The sender's fields of a setup form: its required ones up front (`section="required"`) and the
// rest under Advanced settings (`section="advanced"`), which the form places (ADR 0299).
export const SenderFields = withFieldGroup({
  defaultValues: blankSender('connectedSmtp', ''),
  props: startingProps,
  render: function Render({ group, workspaceId, section, tile, hasActive, smsFieldsFor }) {
    const { t } = useTranslation()
    if (section === 'required') {
      return (
        <>
          {tile === 'connectedTelegram' && (
            <Alert
              color="yellow"
              variant="light"
              title={t(($) => $.settings.integrations.telegramWarning.title)}
            >
              {t(($) => $.settings.integrations.telegramWarning.body)}
            </Alert>
          )}
          <ConfigFields
            form={group}
            fields={{ config: 'config' }}
            workspaceId={workspaceId}
            section="required"
            fixedConnection
            smsFieldsFor={smsFieldsFor}
          />
          <FromNameField form={group} fields={{ config: 'config' }} section="required" />
        </>
      )
    }
    return (
      <>
        <ConfigFields
          form={group}
          fields={{ config: 'config' }}
          workspaceId={workspaceId}
          section="advanced"
          fixedConnection
          smsFieldsFor={smsFieldsFor}
        />
        <FromNameField form={group} fields={{ config: 'config' }} section="advanced" />
        {tile !== 'connectedTelegram' && (
          <group.AppField name="name">
            {(field) => (
              <field.TextField
                label={t(($) => $.settings.integrations.nameLabel)}
                description={t(($) => $.settings.integrations.nameHint)}
              />
            )}
          </group.AppField>
        )}
        <ProviderLimitFields
          form={group}
          fields={{ maxPerSecond: 'maxPerSecond', maxPerDay: 'maxPerDay' }}
          required={false}
        />
        {hasActive && (
          <group.AppField name="isDefault">
            {(field) => (
              <field.CheckboxField label={t(($) => $.settings.integrations.makeDefault)} />
            )}
          </group.AppField>
        )}
      </>
    )
  },
})
