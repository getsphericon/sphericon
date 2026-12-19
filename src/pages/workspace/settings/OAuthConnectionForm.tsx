import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { parseSchema } from '../../../forms/schemaForm.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { siteConnectionsStartOAuthMutation } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteStartConnectionOAuthInput } from '../../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'

export function OAuthConnectionForm({
  onBack,
  draft,
  onRedirect,
  workspaceId,
  providerId,
  accountSchema,
}: {
  onBack?: () => void
  draft?: { name: string; account: string } | undefined
  onRedirect?: (authorizationUrl: string, draft: { name: string; account: string }) => void
  workspaceId: string
  providerId: string
  accountSchema: string
}) {
  const { t } = useTranslation()
  const schema = parseSchema(accountSchema)
  const [accountName] = schema.required ?? []
  const fieldSchema = accountName ? schema.properties?.[accountName] : undefined
  const account = typeof fieldSchema === 'object' ? fieldSchema : undefined
  const form = useAppForm({
    defaultValues: { name: draft?.name ?? '', account: draft?.account ?? '', providerId },
    validators: {
      onDynamic: zSiteStartConnectionOAuthInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submit(value)),
    },
  })
  const start = useResourceMutation({
    mutation: siteConnectionsStartOAuthMutation(),
    errorTitle: t(($) => $.settings.connectionOAuth.error),
    form,
    onDone: ({ authorizationUrl }, { body }) => {
      onRedirect?.(authorizationUrl, { name: body.name, account: body.account })
      window.location.assign(authorizationUrl)
    },
  })
  async function submit(body: { name: string; account: string; providerId: string }) {
    await start.mutateAsync({ path: { workspaceId }, body })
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
            {(field) => (
              <field.TextField
                required
                label={account?.title ?? t(($) => $.settings.connectionOAuth.account)}
                description={account?.description}
              />
            )}
          </form.AppField>
          <Group justify="end">
            {onBack && (
              <Button type="button" variant="default" disabled={start.isPending} onClick={onBack}>
                {t(($) => $.settings.connections.back)}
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
