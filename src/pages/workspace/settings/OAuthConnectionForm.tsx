import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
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
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { getSiteError } from '../../../utils/apiErrors.ts'

export function OAuthConnectionForm({
  onCancel,
  draft,
  onRedirect,
  workspaceId,
  providerId,
  accountSchema,
}: {
  onCancel?: () => void
  draft?: { name: string; account: string } | undefined
  onRedirect?: (authorizationUrl: string, draft: { name: string; account: string }) => void
  workspaceId: string
  providerId: string
  accountSchema: string
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const schema = parseSchema(accountSchema)
  const [accountName = ''] = schema.required ?? []
  const setup = useSchemaParts()
  const form = useAppForm({
    defaultValues: {
      name: draft?.name ?? '',
      account: draft ? { [accountName]: draft.account } : schemaDefaults(accountSchema),
    },
    validators: {
      onDynamic: zSiteStartConnectionOAuthInput.pick({ name: true }).extend({
        account: zConnectionSettings,
      }),
      ...setup.validators,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        try {
          await submit(value.name, value.account[accountName] ?? '')
          return undefined
        } catch (error) {
          const site = getSiteError(error)
          const fields = Object.fromEntries(
            Object.entries(site?.fields ?? {}).map(([field, message]) => [
              field === 'account' ? `account.${accountName}` : field,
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
      onSuccess: ({ authorizationUrl }, { data }) => {
        onRedirect?.(authorizationUrl, { name: data.name, account: data.account })
        window.location.assign(authorizationUrl)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connectionOAuth.error),
          form,
        ),
    },
  })
  async function submit(name: string, account: string) {
    await start.mutateAsync({ workspaceId, data: { name, account, providerId } })
  }
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  return (
    <>
      <SaveForm form={form} pending={start.isPending}>
        <Stack>
          <form.AppField name="name">
            {(field) => (
              <field.TextField
                data-autofocus
                required
                label={t(($) => $.settings.connections.name)}
              />
            )}
          </form.AppField>
          <form.AppField name="account">
            {(field) => <field.SchemaField schema={accountSchema} parts={setup.parts} />}
          </form.AppField>
          <Group justify="end">
            {onCancel && (
              <Button type="button" variant="default" disabled={start.isPending} onClick={onCancel}>
                {t(($) => $.actions.cancel)}
              </Button>
            )}
            <Button type="submit" loading={start.isPending}>
              {t(($) => $.settings.connectionOAuth.authorize)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !start.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}
