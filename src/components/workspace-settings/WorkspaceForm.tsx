import { Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { FormActions } from '../../forms/FormActions.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteUpdateWorkspaceInput as zSiteUpdateWorkspaceInput } from '../../generated/site-orval/forms.ts'
import type { SiteWorkspaceUpdateResult } from '../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetSuspenseQueryOptions,
  useSiteWorkspacesUpdate,
} from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { LeaveDialog } from '../LeaveDialog.tsx'
import { PostalAddressFields } from './PostalAddressFields.tsx'
import type { GeneralValues } from './PostalAddressFields.tsx'

// The Workspace's name or its postal address, each a setting of its own: the update sends the
// Workspace as read with the one `setting` changed (ADR 0206), so the other goes back as it was.
// Changing either needs workspace:update (ADR 0043). `onSaved` hands the update's answer to the
// caller, which can keep the postal code advice after the form closes.
export function WorkspaceForm({
  workspaceId,
  setting,
  saved,
  onSaved,
  onClose,
}: {
  workspaceId: string
  setting: 'name' | 'postalAddress'
  saved: SiteWorkspaceUpdateResult | undefined
  onSaved?: (saved: SiteWorkspaceUpdateResult) => void
  onClose?: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()

  const { data } = useSuspenseQuery(getSiteWorkspacesGetSuspenseQueryOptions(workspaceId))
  const values: GeneralValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateWorkspaceInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteWorkspacesUpdate({
    mutation: {
      onSuccess: (answer) => {
        actionFeedback.success(t(($) => $.settings.saved))

        onSaved?.(answer)
        onClose?.()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.errorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: GeneralValues) {
    await mutation.mutateAsync({ workspaceId, data: value })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          {setting === 'name' ? (
            <form.AppField name="name">
              {(field) => (
                <field.TextField
                  aria-label={t(($) => $.settings.nameLabel)}
                  aria-required
                  data-autofocus
                />
              )}
            </form.AppField>
          ) : (
            <PostalAddressFields form={form} saved={saved} />
          )}
          <FormActions onCancel={onClose} loading={mutation.isPending} />
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}
