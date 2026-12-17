import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { readSetup, setupText } from '../../../components/sending-setup/providerSetup.ts'
import { SetupGuideLink } from '../../../components/sending-setup/SetupGuideLink.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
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
  const { i18n, t } = useTranslation()
  const shop = readSetup(accountSchema)?.properties.shop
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
          <SetupGuideLink workspaceId={workspaceId} providerId={providerId} />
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
                label={t(($) => $.settings.connectionOAuth.account)}
                description={
                  shop && setupText(shop, i18n.resolvedLanguage ?? i18n.language).description
                }
                placeholder="example.myshopify.com"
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
