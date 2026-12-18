import { Select, TextInput } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import type { ComponentProps } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { withFieldGroup } from '../../forms/useAppForm.ts'
import type { zSiteIntegrationConfigInput } from '../../generated/site/zod.gen.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { senderFieldRequired, setupChoices, setupText } from './providerSetup.ts'
import type { ConnectTile } from './providerSetup.ts'
import { SenderConnections } from './SenderConnections.tsx'
import { SenderResourceChoices } from './SenderResourceChoices.tsx'
import { SenderGuideLink } from './SetupGuideLink.tsx'

// An Integration's sender configuration as the form holds it.
type ConfigValues = z.input<typeof zSiteIntegrationConfigInput>

const noConfig: { config: ConfigValues } = { config: { kind: 'inbox' } }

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

const connectionProps: Pick<
  ComponentProps<typeof SenderConnections>,
  'workspaceId' | 'smsFieldsFor'
> = {
  workspaceId: '',
  smsFieldsFor: undefined,
}

// Shared sender settings for creation and editing. Account authorization lives in Connections.
export const ConfigFields = withFieldGroup({
  defaultValues: noConfig,
  props: {
    ...connectionProps,
    ...startingProps,
    fixedConnection: false,
  },
  render: function Render({ group, workspaceId, section, fixedConnection, smsFieldsFor }) {
    const { i18n, t } = useTranslation()
    const currentConfig = useSelector(group.store, (state) => state.values.config)
    const { kind } = currentConfig
    if (kind === 'inbox') {
      return null
    }
    const shows = (name: string) => inSection(section, kind, name)

    // The choice of the sender's Connection and the guide to its Provider. The step that fixes the
    // Connection heads the form with both (ProviderHeader).
    const connection = (listeners: { onChange?: () => void } = {}) =>
      fixedConnection || !shows('connectionId') ? null : (
        <>
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.settings.connections.loadError)}
          >
            <SenderConnections workspaceId={workspaceId} kind={kind} smsFieldsFor={smsFieldsFor}>
              {(options) => (
                <group.AppField name="config.connectionId" listeners={listeners}>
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
          <SenderGuideLink workspaceId={workspaceId} connectionId={currentConfig.connectionId} />
        </>
      )

    switch (kind) {
      case 'connectedTelegram':
        return connection()
      case 'connectedSms': {
        const config = currentConfig
        const fields = smsFieldsFor?.(config.connectionId)
        const senderFrom = fields?.from
        const optionSource = senderFrom?.['x-options']
        const dependencies = config.dependencies ?? {}
        const sender = senderFrom ? setupText(senderFrom, i18n.language) : undefined
        if (!shows('from')) {
          return null
        }
        return (
          <>
            {connection({
              onChange: () => {
                group.setFieldValue('config.from', '')
                group.setFieldValue('config.dependencies', {})
              },
            })}
            {optionSource?.dependsOn.map((name) => {
              const upstream = fields?.[name]
              if (!upstream) {
                return null
              }
              const wording = setupText(upstream, i18n.language)
              const common = {
                label: wording.title ?? name,
                description: wording.description,
                value: dependencies[name] ?? '',
                required: true,
              }
              const change = (value: string) =>
                group.setFieldValue('config', {
                  ...config,
                  dependencies: { ...dependencies, [name]: value },
                  from: '',
                })
              return upstream.enum?.length ? (
                <Select
                  key={name}
                  {...common}
                  // Mantine's Select clears the text it shows on null, and keeps it on ''.
                  value={dependencies[name] || null}
                  data={setupChoices(upstream)}
                  onChange={(value) => change(value ?? '')}
                />
              ) : (
                <TextInput
                  key={name}
                  {...common}
                  onChange={(event) => change(event.currentTarget.value)}
                />
              )
            })}
            {optionSource ? (
              <group.AppField name="config.from">
                {(field) => (
                  <SenderResourceChoices
                    key={JSON.stringify([config.connectionId, dependencies])}
                    workspaceId={workspaceId}
                    connectionId={config.connectionId}
                    dependencies={dependencies}
                    ready={optionSource.dependsOn.every((name) =>
                      Boolean(dependencies[name]?.trim()),
                    )}
                    value={config.from}
                    label={sender?.title ?? t(($) => $.settings.integrations.fields.smsFrom)}
                    description={sender?.description}
                    render={(props) => <field.SelectField {...props} />}
                  />
                )}
              </group.AppField>
            ) : (
              <group.AppField name="config.from">
                {(field) =>
                  senderFrom?.enum?.length ? (
                    <field.SelectField
                      label={sender?.title ?? t(($) => $.settings.integrations.fields.smsFrom)}
                      description={sender?.description}
                      data={setupChoices(senderFrom)}
                      allowDeselect={false}
                      required
                    />
                  ) : (
                    <field.TextField
                      label={sender?.title ?? t(($) => $.settings.integrations.fields.smsFrom)}
                      description={sender?.description}
                      disabled={!senderFrom}
                      required
                    />
                  )
                }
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
  defaultValues: noConfig,
  props: startingProps,
  render: function Render({ group, section }) {
    const { t } = useTranslation()
    const hasFromName = useSelector(group.store, (state) => {
      const { kind } = state.values.config
      return kind !== 'inbox' && HAS_FROM_NAME[kind] && inSection(section, kind, 'fromName')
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
