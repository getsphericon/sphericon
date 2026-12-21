import { DataList, Stack, Text, Title } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteSetLinkIdentityInput as zSiteSetLinkIdentityInput } from '../../../generated/site-orval/forms.ts'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetLinkIdentitySuspenseQueryOptions,
  useSiteWorkspacesSetLinkIdentity,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { maxItemsOf } from '../../../utils/bounds.ts'
import { can } from '../../../utils/permissions.ts'
import { Setting } from './Setting.tsx'

const LINK_IDENTITY_HOSTS = maxItemsOf(zSiteSetLinkIdentityInput.shape.linkIdentityHosts)

// The settings as the form holds them: the update's input, which the read singleton is (ADR 0206).
type LinkIdentityValues = z.input<typeof zSiteSetLinkIdentityInput>

// The switch and the hostnames of the Workspace's own sites, where its tracker runs, over the
// singleton as read. A Save the server accepts closes the modal.
function LinkIdentityForm({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()

  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetLinkIdentitySuspenseQueryOptions(workspaceId),
  )
  const values: LinkIdentityValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteSetLinkIdentityInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteWorkspacesSetLinkIdentity({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.saved))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.linkIdentity.errorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: LinkIdentityValues) {
    await mutation.mutateAsync({ workspaceId, data: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="linkIdentityEnabled">
            {(field) => (
              <field.SwitchField
                data-autofocus
                label={t(($) => $.settings.linkIdentity.enabledLabel)}
              />
            )}
          </form.AppField>
          <form.AppField name="linkIdentityHosts">
            {(field) => (
              <field.TagsField
                label={t(($) => $.settings.linkIdentity.hostsLabel)}
                description={t(($) => $.settings.linkIdentity.hostsDescription)}
                maxTags={LINK_IDENTITY_HOSTS}
                splitChars={[',', ' ']}
                acceptValueOnBlur
              />
            )}
          </form.AppField>
          <FormActions onCancel={onClose} loading={mutation.isPending} />
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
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
      <Title order={4}>{t(($) => $.settings.linkIdentity.title)}</Title>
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
  const hosts = data.linkIdentityHosts.join(', ')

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
