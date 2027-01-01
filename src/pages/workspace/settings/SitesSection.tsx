import { DataList, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { Setting } from '../../../components/Setting.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { SiteSetLinkIdentityInput as zSiteSetLinkIdentityInput } from '../../../generated/site-orval/forms.ts'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { getSiteWorkspacesGetLinkIdentitySuspenseQueryOptions } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { maxItemsOf } from '../../../utils/bounds.ts'
import { can } from '../../../utils/permissions.ts'
import { useLinkIdentityForm } from './useLinkIdentityForm.ts'

const SITES = maxItemsOf(zSiteSetLinkIdentityInput.shape.linkIdentityHosts)

function SitesForm({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const { t } = useTranslation()
  const { form, pending } = useLinkIdentityForm({
    workspaceId,
    errorTitle: t(($) => $.settings.sites.errorTitle),
    onClose,
  })

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          <form.AppField name="linkIdentityHosts">
            {(field) => (
              <field.TagsField
                data-autofocus
                label={t(($) => $.settings.sites.hostsLabel)}
                description={t(($) => $.settings.sites.hostsDescription)}
                maxTags={SITES}
                splitChars={[',', ' ']}
                acceptValueOnBlur
              />
            )}
          </form.AppField>
          <FormActions onCancel={onClose} loading={pending} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </>
  )
}

// SitesSection shows the hostnames of the Workspace's own sites, where its tracker runs: a Visitor is handed
// over between them (ADR 0431), a Link identity token goes only to them (ADR 0160), and they are never a
// Source (ADR 0425). Every member sees them; an Owner or Admin changes them in a modal, from the pencil
// beside them.
export function SitesSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()

  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.settings.sites.title)}</Title>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.sites.description)}
      </Text>
      <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.settings.sites.loadError)}>
        <SitesSetting workspace={workspace} />
      </QueryBoundary>
    </Stack>
  )
}

function SitesSetting({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetLinkIdentitySuspenseQueryOptions(workspace.id),
  )
  const hosts = data.linkIdentityHosts

  return (
    <DataList labelWidth="max-content">
      <Setting
        label={t(($) => $.settings.sites.label)}
        value={
          hosts.length > 0
            ? t(($) => $.settings.sites.list, { hosts })
            : t(($) => $.settings.sites.none)
        }
        editLabel={can(workspace, 'workspace:update') ? t(($) => $.settings.sites.edit) : undefined}
        errorTitle={t(($) => $.settings.sites.loadError)}
        renderForm={(close) => <SitesForm workspaceId={workspace.id} onClose={close} />}
      />
    </DataList>
  )
}
