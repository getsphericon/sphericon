import { Alert } from '@mantine/core'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { withFieldGroup } from '../../forms/useAppForm.ts'
import type {
  zFirstSenderInput,
  zSiteCreateIntegrationInput,
} from '../../generated/site/zod.gen.ts'
import { ConfigFields } from './integrationFields.tsx'
import { ProviderLimitFields } from './ProviderLimitFields.tsx'
import { advancedConfigFields } from './providerSetup.ts'
import type { ConnectTile } from './providerSetup.ts'

// The new sender as a form holds it.
export type SenderValues = z.input<typeof zSiteCreateIntegrationInput>
export type FirstSenderValues = z.input<typeof zFirstSenderInput>

type TypedConfig = Exclude<FirstSenderValues['config'], { kind: 'generic' }>

const BLANK_CONFIG: Record<ConnectTile, TypedConfig> = {
  connectedTelegram: { kind: 'connectedTelegram' },
}

export function blankFirstSender(tile: ConnectTile): FirstSenderValues {
  return {
    name: '',
    isDefault: false,
    maxPerSecond: null,
    maxPerDay: null,
    config: { ...BLANK_CONFIG[tile] },
  }
}

// The sender a form starts from, on an existing account.
export function blankSender(tile: ConnectTile, connectionId: string): SenderValues {
  const sender = blankFirstSender(tile)
  return { ...sender, config: { ...sender.config, connectionId } }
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
export function advancedSenderFields(tile: ConnectTile, hasActive: boolean, includeName = false) {
  return [
    ...(includeName ? ['name'] : []),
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
  includeName?: boolean
} = {
  workspaceId: '',
  section: 'required',
  tile: 'connectedTelegram',
  hasActive: false,
}

// The sender's fields of a setup form: its required ones up front (`section="required"`) and the
// rest under Advanced settings (`section="advanced"`), which the form places (ADR 0299).
export const SenderFields = withFieldGroup<
  SenderValues | FirstSenderValues,
  unknown,
  typeof startingProps
>({
  defaultValues: blankSender('connectedTelegram', ''),
  props: startingProps,
  render: function Render({ group, workspaceId, section, hasActive, includeName }) {
    const { t } = useTranslation()
    if (section === 'required') {
      return (
        <>
          <Alert
            color="yellow"
            variant="light"
            title={t(($) => $.settings.integrations.telegramWarning.title)}
          >
            {t(($) => $.settings.integrations.telegramWarning.body)}
          </Alert>
          <ConfigFields
            form={group}
            fields={{ config: 'config' }}
            workspaceId={workspaceId}
            section="required"
            fixedConnection
          />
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
        />
        {includeName && (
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
