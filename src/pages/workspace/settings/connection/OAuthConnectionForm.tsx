import { Button, Group, Stack, useModalCloseGuard } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { refusedBy } from '../../../../forms/refusals.ts'
import type { Refused } from '../../../../forms/refusals.ts'
import { SaveForm } from '../../../../forms/SaveForm.tsx'
import { parseSchema, schemaDefaults, useSchemaParts } from '../../../../forms/schemaForm.ts'
import { useAppForm } from '../../../../forms/useAppForm.ts'
import {
  ConnectionSettings as zConnectionSettings,
  SiteStartConnectionOAuthInput as zSiteStartConnectionOAuthInput,
} from '../../../../generated/site-orval/forms.ts'
import type { AccountPage } from '../../../../utils/storeOAuth.ts'
import { accountProperty } from './accountProperty.ts'
import { useStartAuthorization } from './useStartAuthorization.ts'
import type { AuthorizationDraft } from './useStartAuthorization.ts'

export function OAuthConnectionForm({
  onCancel,
  draft,
  page,
  workspaceId,
  providerId,
  accountSchema,
  connectionId,
  keepSettings = false,
}: {
  onCancel?: () => void
  draft?: AuthorizationDraft | undefined
  // Where the return from the Provider leads.
  page?: AccountPage | undefined
  workspaceId: string
  providerId: string
  accountSchema: string
  // The Connection authorized again; none makes a new one.
  connectionId?: string
  keepSettings?: boolean
}) {
  const { t } = useTranslation()
  const cancel = useModalCloseGuard()
  const account = accountProperty(parseSchema(accountSchema))
  const setup = useSchemaParts()
  const form = useAppForm({
    defaultValues: {
      name: draft?.name ?? '',
      authorization: {
        ...schemaDefaults(accountSchema),
        ...(draft && { [account]: draft.account }),
      },
    },
    validators: {
      onDynamic: zSiteStartConnectionOAuthInput.pick({ name: true }).extend({
        authorization: zConnectionSettings,
      }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submit(value.name, value.authorization)),
    },
  })
  const authorization = useStartAuthorization({ workspaceId, page, form })
  async function submit(name: string, values: Record<string, string>) {
    await authorization.startAndWait(
      {
        name,
        providerId,
        authorization: values,
        ...(connectionId && { connectionId }),
      },
      // A Connection that exists has nothing to type again.
      connectionId ? undefined : { name, account: values[account] ?? '' },
    )
  }
  return (
    <>
      <SaveForm form={form} pending={authorization.isPending}>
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
          <form.AppField name="authorization" validators={setup.validators}>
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
              <Button
                type="button"
                variant="default"
                disabled={authorization.isPending}
                onClick={cancel}
              >
                {t(($) => $.actions.cancel)}
              </Button>
            )}
            <Button type="submit" loading={authorization.isPending}>
              {t(($) => $.settings.connectionOAuth.authorize)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <form.AppForm>
        {/* Once started, the page leaves for the Provider with what was typed. */}
        <form.LeaveGuard
          message={t(($) => $.leave.message)}
          pending={authorization.isPending || authorization.isSuccess}
        />
      </form.AppForm>
    </>
  )
}
