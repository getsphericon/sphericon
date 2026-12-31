import { DataList, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { Setting } from '../../../components/Setting.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteSetExcludedReferrersInput as zSiteSetExcludedReferrersInput } from '../../../generated/site-orval/forms.ts'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetExcludedReferrersSuspenseQueryOptions,
  useSiteWorkspacesSetExcludedReferrers,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { maxItemsOf } from '../../../utils/bounds.ts'
import { can } from '../../../utils/permissions.ts'

const EXCLUDED_REFERRERS = maxItemsOf(zSiteSetExcludedReferrersInput.shape.excludedReferrers)

// The setting as the form holds it: the update's input, which the read singleton is (ADR 0206).
type ExcludedReferrersValues = z.input<typeof zSiteSetExcludedReferrersInput>

// The hosts over the singleton as read. A Save the server accepts closes the modal.
function ExcludedReferrersForm({
  workspaceId,
  onClose,
}: {
  workspaceId: string
  onClose: () => void
}) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetExcludedReferrersSuspenseQueryOptions(workspaceId),
  )
  const values: ExcludedReferrersValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteSetExcludedReferrersInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteWorkspacesSetExcludedReferrers({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.saved))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.excludedReferrers.errorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: ExcludedReferrersValues) {
    await mutation.mutateAsync({ workspaceId, data: value })
  }

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="excludedReferrers">
            {(field) => (
              <field.TagsField
                data-autofocus
                label={t(($) => $.settings.excludedReferrers.hostsLabel)}
                description={t(($) => $.settings.excludedReferrers.hostsDescription)}
                maxTags={EXCLUDED_REFERRERS}
                splitChars={[',', ' ']}
                acceptValueOnBlur
              />
            )}
          </form.AppField>
          <FormActions onCancel={onClose} loading={mutation.isPending} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </>
  )
}

// ExcludedReferrersSection shows the hosts of payment and sign-in pages the Workspace leaves out of the
// Sources of its Contacts (ADR 0425). Every member sees them; an Owner or Admin changes them in a modal,
// from the pencil beside them.
export function ExcludedReferrersSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.settings.excludedReferrers.title)}</Title>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.excludedReferrers.description)}
      </Text>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.excludedReferrers.loadError)}
      >
        <ExcludedReferrersSetting workspace={workspace} />
      </QueryBoundary>
    </Stack>
  )
}

function ExcludedReferrersSetting({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetExcludedReferrersSuspenseQueryOptions(workspace.id),
  )
  const hosts = data.excludedReferrers

  return (
    <DataList labelWidth="max-content">
      <Setting
        label={t(($) => $.settings.excludedReferrers.label)}
        value={
          hosts.length > 0
            ? t(($) => $.settings.excludedReferrers.list, { hosts })
            : t(($) => $.settings.excludedReferrers.none)
        }
        editLabel={
          can(workspace, 'workspace:update')
            ? t(($) => $.settings.excludedReferrers.edit)
            : undefined
        }
        errorTitle={t(($) => $.settings.excludedReferrers.loadError)}
        renderForm={(close) => <ExcludedReferrersForm workspaceId={workspace.id} onClose={close} />}
      />
    </DataList>
  )
}
