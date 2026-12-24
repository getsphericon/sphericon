import { Button, Group, Stack } from '@mantine/core'
import { omit } from 'es-toolkit'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { placeFieldErrors } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { parseSchema, schemaDefaults, useSchemaParts } from '../../../forms/schemaForm.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  ConnectionSettings as zConnectionSettings,
  SiteStartConnectionOAuthInput as zSiteStartConnectionOAuthInput,
} from '../../../generated/site-orval/forms.ts'
import { useSiteConnectionsCreateOAuthAttempt } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useModalCancel } from '../../../hooks/formModalContext.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { getSiteError } from '../../../utils/apiErrors.ts'

export function OAuthConnectionForm({
  onCancel,
  draft,
  onRedirect,
  workspaceId,
  providerId,
  accountSchema,
  connectionId,
  keepSettings = false,
}: {
  onCancel?: () => void
  draft?: { name: string; account: string } | undefined
  onRedirect?: (authorizationUrl: string, draft: { name: string; account: string }) => void
  workspaceId: string
  providerId: string
  accountSchema: string
  connectionId?: string
  keepSettings?: boolean
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const cancel = useModalCancel(onCancel)
  const schema = parseSchema(accountSchema)
  const identity = z.object({ 'x-identity': z.array(z.string()).optional() }).safeParse(schema)
    .data?.['x-identity']
  const [accountName = ''] = identity?.length === 1 ? identity : (schema.required ?? [])
  const setup = useSchemaParts()
  const form = useAppForm({
    defaultValues: {
      name: draft?.name ?? '',
      account: { ...schemaDefaults(accountSchema), ...(draft && { [accountName]: draft.account }) },
    },
    validators: {
      onDynamic: zSiteStartConnectionOAuthInput.pick({ name: true }).extend({
        account: zConnectionSettings,
      }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        try {
          await submit(value.name, value.account)
          return undefined
        } catch (error) {
          const site = getSiteError(error)
          const fields = Object.fromEntries(
            Object.entries(site?.fields ?? {}).map(([field, message]) => [
              field === 'account'
                ? `account.${accountName}`
                : field.replace(/^settings\./, 'account.'),
              message,
            ]),
          )
          return { form: site?.form ?? 'refused', fields: placeFieldErrors(formApi, fields).fields }
        }
      },
    },
  })
  const start = useSiteConnectionsCreateOAuthAttempt({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connectionOAuth.error),
          form,
        ),
    },
  })
  async function submit(name: string, values: Record<string, string>) {
    const account = values[accountName] ?? ''
    const settings = omit(values, [accountName])
    // A callback of the call: a form that is gone does not send the person to the Provider.
    await start.mutateAsync(
      {
        workspaceId,
        data: {
          name,
          account,
          providerId,
          ...(connectionId && { connectionId }),
          ...(Object.keys(settings).length > 0 && { settings }),
        },
      },
      {
        onSuccess: ({ authorizationUrl }, { data }) => {
          onRedirect?.(authorizationUrl, { name: data.name, account: data.account })
          window.location.assign(authorizationUrl)
        },
      },
    )
  }
  return (
    <>
      <SaveForm form={form} pending={start.isPending}>
        <Stack>
          {!connectionId && (
            <form.AppField name="name">
              {(field) => (
                <field.TextField
                  data-autofocus
                  required
                  label={t(($) => $.settings.connections.name)}
                />
              )}
            </form.AppField>
          )}
          <form.AppField name="account" validators={setup.validators}>
            {(field) => (
              <field.SchemaField
                schema={accountSchema}
                parts={setup.parts}
                editing={
                  keepSettings
                    ? { secretNote: t(($) => $.settings.integrations.fields.secretKeep) }
                    : undefined
                }
              />
            )}
          </form.AppField>
          <Group justify="end">
            {onCancel && (
              <Button type="button" variant="default" disabled={start.isPending} onClick={cancel}>
                {t(($) => $.actions.cancel)}
              </Button>
            )}
            <Button type="submit" loading={start.isPending}>
              {t(($) => $.settings.connectionOAuth.authorize)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <form.AppForm>
        {/* Once started, the page leaves for the Provider with what was typed. */}
        <form.LeaveGuard
          message={t(($) => $.leave.message)}
          pending={start.isPending || start.isSuccess}
        />
      </form.AppForm>
    </>
  )
}
