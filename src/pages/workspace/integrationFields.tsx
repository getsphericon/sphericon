import { Group, SegmentedControl, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { withFieldGroup } from '../../forms/useAppForm.ts'
import type { zSiteIntegrationConfigInput } from '../../generated/site/zod.gen.ts'

// An Integration's config as a form holds it: the write's, which a read is (ADR 0206).
export type ConfigValues = z.input<typeof zSiteIntegrationConfigInput>

// A Twilio account's config: its kind is the credential it sends with (ADR 0234).
type TwilioValues = Extract<ConfigValues, { kind: 'twilioApiKey' | 'twilioAuthToken' }>
type TwilioKind = TwilioValues['kind']

// The config of the other credential, keeping the account, the secret and the sender. Each kind is
// a closed shape, so the one left is rebuilt rather than relabelled.
function withCredential(config: TwilioValues, kind: TwilioKind): TwilioValues {
  const { accountSid, secret, from } = config
  return kind === 'twilioApiKey'
    ? { kind, accountSid, apiKeySid: '', secret, from }
    : { kind, accountSid, secret, from }
}

// The values the group is typed by: a form's `config`, whichever kind it is.
const noConfig: { config: ConfigValues } = { config: { kind: 'inbox' } }

// The fields of an Integration's credentials, shared by the form that connects a provider and the
// one that saves an Integration's credentials again (`stored`). A secret is never read back: the
// second shows each blank, and a blank one keeps the stored secret, which its description says. A
// form renders it with `fields={{ config: 'config' }}`; an SES-compatible service (the kind
// `sesCompatible`) shows its endpoint, and a Twilio account that sends with an API key shows `authToken` (the
// signing Auth Token, which only a new account asks for here) after its key.
export const ConfigFields = withFieldGroup({
  defaultValues: noConfig,
  props: {
    stored: false,
    accessKeyIdLast4: '',
    authToken: undefined as ReactNode,
  },
  render: function Render({ group, stored, accessKeyIdLast4, authToken }) {
    const { t } = useTranslation()
    const kind = useSelector(group.store, (state) => state.values.config.kind)
    // What each way of sending is called: keyed by every Twilio kind, so one the contract adds
    // fails to compile until it has one.
    const credentialLabels: Record<TwilioKind, string> = {
      twilioApiKey: t(($) => $.settings.integrations.fields.twilioApiKey),
      twilioAuthToken: t(($) => $.settings.integrations.fields.twilioAuthTokenOnly),
    }
    const keep = stored ? t(($) => $.settings.integrations.fields.secretKeep) : undefined
    // A secret is required to connect a provider, and kept when left blank once stored.
    const secret = (hint?: string) => ({
      type: 'password',
      withAsterisk: !stored,
      description: [hint, keep].filter(Boolean).join(' ') || undefined,
    })

    if (kind === 'telegram') {
      return (
        <group.AppField name="config.token">
          {(field) => (
            <field.TextField
              label={t(($) => $.settings.integrations.fields.token)}
              {...secret(t(($) => $.settings.integrations.fields.tokenHint))}
            />
          )}
        </group.AppField>
      )
    }
    if (kind === 'twilioApiKey' || kind === 'twilioAuthToken') {
      return (
        <>
          <group.AppField name="config.accountSid">
            {(field) => (
              <field.TextField
                label={t(($) => $.settings.integrations.fields.accountSid)}
                placeholder="AC…"
                withAsterisk
              />
            )}
          </group.AppField>
          <group.AppField name="config">
            {(field) => {
              const config = field.state.value
              return config.kind === 'twilioApiKey' || config.kind === 'twilioAuthToken' ? (
                // The credential is the config's kind, so a switch replaces the config (a plain
                // field of `kind` would leave the other kind's fields in a closed shape).
                <SegmentedControl
                  aria-label={t(($) => $.settings.integrations.fields.twilioCredential)}
                  value={config.kind}
                  data={Object.entries(credentialLabels).map(([value, label]) => ({
                    value,
                    label,
                  }))}
                  onChange={(value) =>
                    field.handleChange(
                      withCredential(
                        config,
                        value === 'twilioApiKey' ? 'twilioApiKey' : 'twilioAuthToken',
                      ),
                    )
                  }
                />
              ) : null
            }}
          </group.AppField>
          {kind === 'twilioApiKey' ? (
            <>
              <Group grow align="flex-start">
                <group.AppField name="config.apiKeySid">
                  {(field) => (
                    <field.TextField
                      label={t(($) => $.settings.integrations.fields.apiKeySid)}
                      placeholder="SK…"
                      withAsterisk
                    />
                  )}
                </group.AppField>
                <group.AppField name="config.secret">
                  {(field) => (
                    <field.TextField
                      label={t(($) => $.settings.integrations.fields.apiKeySecret)}
                      {...secret()}
                    />
                  )}
                </group.AppField>
              </Group>
              {authToken}
            </>
          ) : (
            <group.AppField name="config.secret">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.fields.authToken)}
                  {...secret(t(($) => $.settings.integrations.fields.authTokenSendsHint))}
                />
              )}
            </group.AppField>
          )}
          <group.AppField name="config.from">
            {(field) => (
              <field.TextField
                label={t(($) => $.settings.integrations.fields.smsFrom)}
                description={t(($) => $.settings.integrations.fields.smsFromHint)}
                withAsterisk
              />
            )}
          </group.AppField>
          <Text variant="description" c="dimmed" size="sm">
            {t(($) => $.settings.integrations.carrierRegistration)}
          </Text>
        </>
      )
    }
    if (kind === 'ses' || kind === 'sesCompatible') {
      return (
        <>
          {kind === 'sesCompatible' ? (
            <group.AppField name="config.endpoint">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.fields.endpoint)}
                  description={t(($) => $.settings.integrations.fields.endpointHint)}
                  placeholder="https://email.example.com"
                  withAsterisk
                />
              )}
            </group.AppField>
          ) : null}
          <Group grow align="flex-start">
            <group.AppField name="config.region">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.fields.region)}
                  withAsterisk
                />
              )}
            </group.AppField>
            <group.AppField name="config.accessKeyId">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.fields.accessKeyId)}
                  description={
                    accessKeyIdLast4
                      ? t(($) => $.settings.integrations.fields.accessKeyIdStored, {
                          last4: accessKeyIdLast4,
                        })
                      : undefined
                  }
                  withAsterisk={!stored}
                />
              )}
            </group.AppField>
            <group.AppField name="config.secretAccessKey">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.fields.secretAccessKey)}
                  {...secret()}
                />
              )}
            </group.AppField>
          </Group>
          <group.AppField name="config.from">
            {(field) => (
              <field.TextField label={t(($) => $.settings.integrations.fields.from)} withAsterisk />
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
    }
    if (kind === 'smtp') {
      return (
        <>
          <Group grow>
            <group.AppField name="config.host">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.fields.host)}
                  withAsterisk
                />
              )}
            </group.AppField>
            <group.AppField name="config.port">
              {(field) => (
                <field.NumberField
                  label={t(($) => $.settings.integrations.fields.port)}
                  withAsterisk
                  // A port is a number that names, not a quantity: it is never grouped.
                  thousandSeparator={false}
                  allowDecimal={false}
                />
              )}
            </group.AppField>
          </Group>
          <Group grow align="flex-start">
            <group.AppField name="config.username">
              {(field) => (
                <field.TextField label={t(($) => $.settings.integrations.fields.username)} />
              )}
            </group.AppField>
            <group.AppField name="config.password">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.fields.password)}
                  {...secret()}
                  withAsterisk={false}
                />
              )}
            </group.AppField>
          </Group>
          <group.AppField name="config.from">
            {(field) => (
              <field.TextField label={t(($) => $.settings.integrations.fields.from)} withAsterisk />
            )}
          </group.AppField>
        </>
      )
    }
    return null
  },
})

// FromNameField is an email provider's From name, which the connect form keeps in its advanced
// settings and the credentials form shows last.
export const FromNameField = withFieldGroup({
  defaultValues: noConfig,
  render: function Render({ group }) {
    const { t } = useTranslation()
    const email = useSelector(
      group.store,
      (state) =>
        state.values.config.kind === 'smtp' ||
        state.values.config.kind === 'ses' ||
        state.values.config.kind === 'sesCompatible',
    )
    return email ? (
      <group.AppField name="config.fromName">
        {(field) => <field.TextField label={t(($) => $.settings.integrations.fields.fromName)} />}
      </group.AppField>
    ) : null
  },
})
