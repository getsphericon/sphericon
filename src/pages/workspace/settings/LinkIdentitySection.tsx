import { DataList, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useId } from 'react'
import { useTranslation } from 'react-i18next'

import { InlineHint } from '../../../components/InlineHint.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { Setting } from '../../../components/Setting.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { getSiteWorkspacesGetLinkIdentitySuspenseQueryOptions } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { can } from '../../../utils/permissions.ts'
import { useLinkIdentityForm } from './useLinkIdentityForm.ts'

function LinkIdentityForm({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const { t } = useTranslation()
  const needsSiteId = useId()
  const { form, pending, hosts } = useLinkIdentityForm({
    workspaceId,
    errorTitle: t(($) => $.settings.linkIdentity.errorTitle),
    onClose,
  })
  // The server refuses the tokens with no site to add them for.
  const needsSite = hosts.length === 0

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          <Stack gap="xs">
            <form.AppField name="linkIdentityEnabled">
              {(field) => (
                <field.CheckboxField
                  data-autofocus={needsSite ? undefined : true}
                  disabled={needsSite}
                  aria-describedby={needsSite ? needsSiteId : undefined}
                  label={t(($) => $.settings.linkIdentity.enabledLabel)}
                />
              )}
            </form.AppField>
            {needsSite ? (
              <InlineHint id={needsSiteId}>
                {t(($) => $.settings.linkIdentity.needsSite)}
              </InlineHint>
            ) : null}
          </Stack>
          <FormActions onCancel={onClose} loading={pending} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </>
  )
}

// LinkIdentitySection shows the Workspace's Link identity tokens (ADR 0160): whether the click of a
// tracked link to one of its own sites carries the recipient's token, which the tracker there turns
// into the binding of the anonymous visitor. Every member sees the setting; an Owner or Admin
// changes it in a modal, from the pencil beside it.
export function LinkIdentitySection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()

  return (
    <Stack gap="xs">
      <Title order={3}>{t(($) => $.settings.linkIdentity.title)}</Title>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.linkIdentity.description)}
      </Text>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.linkIdentity.loadError)}
      >
        <LinkIdentitySetting workspace={workspace} />
      </QueryBoundary>
    </Stack>
  )
}

function LinkIdentitySetting({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetLinkIdentitySuspenseQueryOptions(workspace.id),
  )
  const hosts = data.linkIdentityHosts

  return (
    <DataList labelWidth="max-content">
      <Setting
        label={t(($) => $.settings.linkIdentity.label)}
        value={
          data.linkIdentityEnabled
            ? t(($) => $.settings.linkIdentity.on, { hosts })
            : t(($) => $.settings.linkIdentity.off)
        }
        editLabel={
          can(workspace, 'workspace:update') ? t(($) => $.settings.linkIdentity.edit) : undefined
        }
        errorTitle={t(($) => $.settings.linkIdentity.loadError)}
        renderForm={(close) => <LinkIdentityForm workspaceId={workspace.id} onClose={close} />}
      />
    </DataList>
  )
}
