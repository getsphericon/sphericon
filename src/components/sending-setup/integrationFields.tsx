import { useSelector } from '@tanstack/react-form'
import type { ComponentProps } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { schemaDefaults } from '../../forms/schemaForm.ts'
import { withFieldGroup } from '../../forms/useAppForm.ts'
import type {
  zFirstSenderConfigInput,
  zSiteIntegrationConfigInput,
} from '../../generated/site/zod.gen.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { senderFieldRequired } from './providerSetup.ts'
import type { ConnectTile, SmsSenderSetup } from './providerSetup.ts'
import { SenderConnections } from './SenderConnections.tsx'
import { SenderGuideLink } from './SetupGuideLink.tsx'

// An Integration's sender configuration as the form holds it.
type ConfigValues = z.input<typeof zSiteIntegrationConfigInput | typeof zFirstSenderConfigInput>

const initialConfig: { config: ConfigValues } = { config: { kind: 'connectedTelegram' } }

// Which of a sender's fields a form draws: the required ones, with no default, up front, the rest
// under Advanced settings (ADR 0299), or all of them where a form has no such split.
export type SenderSection = 'all' | 'required' | 'advanced'

// The section a form without the split takes, typed as the section it is (a literal widens to string in the props).
const startingProps: { section: SenderSection } = { section: 'all' }

// Whether the section holds a field, by its schema alone (senderFieldRequired).
function inSection(section: SenderSection, kind: ConnectTile, name: string) {
  return (
    section === 'all' ||
    (senderFieldRequired(kind, name) ? section === 'required' : section === 'advanced')
  )
}

// The access of an account that is not saved yet, which a sender's options are looked up with.
export interface SenderAccount {
  providerId: string
  authorization: Record<string, string>
}

const connectionProps: Pick<ComponentProps<typeof SenderConnections>, 'workspaceId'> & {
  smsSetup: SmsSenderSetup | undefined
  access: SenderAccount | undefined
} = {
  workspaceId: '',
  smsSetup: undefined,
  access: undefined,
}

// Shared sender settings for creation and editing. Account authorization lives in Connections.
export const ConfigFields = withFieldGroup({
  defaultValues: initialConfig,
  props: {
    ...connectionProps,
    ...startingProps,
    fixedConnection: false,
  },
  render: function Render({ group, workspaceId, section, fixedConnection, smsSetup, access }) {
    const { t } = useTranslation()
    const currentConfig: ConfigValues & { connectionId?: string } = useSelector(
      group.store,
      (state) => state.values.config,
    )
    if (currentConfig.kind === 'generic') {
      // A generic sender is drawn from its Provider's use schema (GenericSenderForm), not here.
      return null
    }
    const { kind, connectionId } = currentConfig
    const shows = (name: string) => inSection(section, kind, name)

    // The choice of the sender's Connection and the guide to its Provider. The step that fixes the
    // Connection heads the form with both (ProviderHeader).
    const connection = (onChange?: (connectionId: string) => void) =>
      fixedConnection || connectionId === undefined || !shows('connectionId') ? null : (
        <>
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.settings.connections.loadError)}
          >
            <SenderConnections
              workspaceId={workspaceId}
              kind={kind}
              smsSchemaFor={smsSetup?.schemaFor}
            >
              {(options) => (
                <group.AppField
                  name="config.connectionId"
                  listeners={{
                    onChange: ({ value }) => {
                      if (value !== undefined) {
                        onChange?.(value)
                      }
                    },
                  }}
                >
                  {(field) => (
                    <field.SelectField
                      label={t(($) => $.settings.integrations.fields.connection)}
                      data={options}
                      allowDeselect={false}
                      required
                    />
                  )}
                </group.AppField>
              )}
            </SenderConnections>
          </QueryBoundary>
          <SenderGuideLink workspaceId={workspaceId} connectionId={connectionId} />
        </>
      )

    switch (kind) {
      case 'connectedTelegram':
        return connection()
      case 'connectedSms': {
        // The sender's settings are the fields of the Provider's SMS use schema, drawn as one form
        // (ADR 0307); they start over, from its defaults, with another Connection, whose Provider
        // has its own.
        const schema = smsSetup?.schemaFor(connectionId ?? '')
        if (!shows('settings')) {
          return null
        }
        return (
          <>
            {connection((nextConnectionId) =>
              group.setFieldValue(
                'config.settings',
                schemaDefaults(smsSetup?.schemaFor(nextConnectionId) ?? ''),
              ),
            )}
            {smsSetup && schema && (
              <group.AppField name="config.settings" validators={smsSetup.validators}>
                {(field) => (
                  <field.SchemaField
                    schema={schema}
                    parts={smsSetup.parts}
                    connection={
                      connectionId
                        ? { workspaceId, connectionId }
                        : access && { workspaceId, access }
                    }
                  />
                )}
              </group.AppField>
            )}
          </>
        )
      }
      case 'connectedSes':
        return (
          <>
            {connection()}
            {shows('from') && (
              <group.AppField name="config.from">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.settings.integrations.fields.from)}
                    description={t(($) => $.settings.integrations.fields.fromHint)}
                    required
                  />
                )}
              </group.AppField>
            )}
            {shows('configurationSet') && (
              <group.AppField name="config.configurationSet">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.settings.integrations.fields.configurationSet)}
                    description={t(($) => $.settings.integrations.fields.configurationSetHint)}
                  />
                )}
              </group.AppField>
            )}
          </>
        )
      case 'connectedSmtp':
        return (
          <>
            {connection()}
            {shows('from') && (
              <group.AppField name="config.from">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.settings.integrations.fields.from)}
                    description={t(($) => $.settings.integrations.fields.fromHint)}
                    withAsterisk
                  />
                )}
              </group.AppField>
            )}
          </>
        )
    }
    return null
  },
})

const HAS_FROM_NAME: Record<ConnectTile, boolean> = {
  connectedSmtp: true,
  connectedSes: true,
  connectedSms: false,
  connectedTelegram: false,
}

// FromNameField renders the From name of an email sender.
export const FromNameField = withFieldGroup({
  defaultValues: initialConfig,
  props: startingProps,
  render: function Render({ group, section }) {
    const { t } = useTranslation()
    const hasFromName = useSelector(group.store, (state) => {
      const { kind } = state.values.config
      return kind !== 'generic' && HAS_FROM_NAME[kind] && inSection(section, kind, 'fromName')
    })
    return hasFromName ? (
      <group.AppField name="config.fromName">
        {(field) => (
          <field.TextField
            label={t(($) => $.settings.integrations.fields.fromName)}
            description={t(($) => $.settings.integrations.fields.fromNameHint)}
          />
        )}
      </group.AppField>
    ) : null
  },
})
