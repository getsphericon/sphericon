import { Select, TextInput } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { withFieldGroup } from '../../forms/useAppForm.ts'
import type { zSiteIntegrationConfigInput } from '../../generated/site/zod.gen.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { setupChoices, setupText } from './providerSetup.ts'
import type { SetupField } from './providerSetup.ts'
import { SenderConnections } from './SenderConnections.tsx'
import { SenderResourceChoices } from './SenderResourceChoices.tsx'
import { SenderGuideLink } from './SetupGuideLink.tsx'

// An Integration's sender configuration as the form holds it.
type ConfigValues = z.input<typeof zSiteIntegrationConfigInput>

const noConfig: { config: ConfigValues } = { config: { kind: 'inbox' } }

// Shared sender settings for creation and editing. Account authorization lives in Connections.
export const ConfigFields = withFieldGroup({
  defaultValues: noConfig,
  props: {
    workspaceId: '',
    fixedConnection: false,
    smsFieldsFor: undefined as
      | ((connectionId: string) => Record<string, SetupField> | undefined)
      | undefined,
  },
  render: function Render({ group, workspaceId, fixedConnection, smsFieldsFor }) {
    const { i18n, t } = useTranslation()
    const currentConfig = useSelector(group.store, (state) => state.values.config)
    const { kind } = currentConfig

    switch (kind) {
      case 'connectedTelegram':
        return (
          <>
            {!fixedConnection && (
              <QueryBoundary
                fallback={<BlockSkeleton />}
                errorTitle={t(($) => $.settings.connections.loadError)}
              >
                <SenderConnections workspaceId={workspaceId} provider="telegram">
                  {(options) => (
                    <group.AppField name="config.connectionId">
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
            )}
            <SenderGuideLink
              workspaceId={workspaceId}
              connectionId={currentConfig.connectionId}
              hidden={fixedConnection}
            />
          </>
        )
      case 'connectedSms': {
        const config = currentConfig
        const fields = smsFieldsFor?.(config.connectionId)
        const senderFrom = fields?.from
        const optionSource = senderFrom?.['x-options']
        const dependencies = config.dependencies ?? {}
        const sender = senderFrom ? setupText(senderFrom, i18n.language) : undefined
        return (
          <>
            {!fixedConnection && (
              <QueryBoundary
                fallback={<BlockSkeleton />}
                errorTitle={t(($) => $.settings.connections.loadError)}
              >
                <SenderConnections
                  workspaceId={workspaceId}
                  accepts={(id) => Boolean(smsFieldsFor?.(id))}
                >
                  {(options) => (
                    <group.AppField
                      name="config.connectionId"
                      listeners={{
                        onChange: () => {
                          group.setFieldValue('config.from', '')
                          group.setFieldValue('config.dependencies', {})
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
            )}
            <SenderGuideLink
              workspaceId={workspaceId}
              connectionId={currentConfig.connectionId}
              hidden={fixedConnection}
            />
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
            {!fixedConnection && (
              <QueryBoundary
                fallback={<BlockSkeleton />}
                errorTitle={t(($) => $.settings.connections.loadError)}
              >
                <SenderConnections workspaceId={workspaceId} provider="ses">
                  {(options) => (
                    <group.AppField name="config.connectionId">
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
            )}
            <SenderGuideLink
              workspaceId={workspaceId}
              connectionId={currentConfig.connectionId}
              hidden={fixedConnection}
            />
            <group.AppField name="config.from">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.fields.from)}
                  description={t(($) => $.settings.integrations.fields.fromHint)}
                  required
                />
              )}
            </group.AppField>
            <group.AppField name="config.configurationSet">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.fields.configurationSet)}
                  description={t(($) => $.settings.integrations.fields.configurationSetHint)}
                />
              )}
            </group.AppField>
          </>
        )
      case 'connectedSmtp':
        return (
          <>
            {!fixedConnection && (
              <QueryBoundary
                fallback={<BlockSkeleton />}
                errorTitle={t(($) => $.settings.connections.loadError)}
              >
                <SenderConnections
                  workspaceId={workspaceId}
                  providers={['smtp', 'mailgun', 'postmark']}
                >
                  {(options) => (
                    <group.AppField name="config.connectionId">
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
            )}
            <SenderGuideLink
              workspaceId={workspaceId}
              connectionId={currentConfig.connectionId}
              hidden={fixedConnection}
            />
            <group.AppField name="config.from">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.fields.from)}
                  description={t(($) => $.settings.integrations.fields.fromHint)}
                  withAsterisk
                />
              )}
            </group.AppField>
          </>
        )
      case 'inbox':
        break
    }
    return null
  },
})

const HAS_FROM_NAME: Record<ConfigValues['kind'], boolean> = {
  connectedSmtp: true,
  connectedSes: true,
  connectedSms: false,
  inbox: false,
  connectedTelegram: false,
}

// FromNameField renders the From name of an email sender.
export const FromNameField = withFieldGroup({
  defaultValues: noConfig,
  render: function Render({ group }) {
    const { t } = useTranslation()
    const hasFromName = useSelector(group.store, (state) => HAS_FROM_NAME[state.values.config.kind])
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
