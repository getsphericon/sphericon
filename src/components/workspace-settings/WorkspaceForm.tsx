import { Stack } from '@mantine/core'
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
import { TIME_ZONES } from '../../utils/datetime.ts'
import { PostalAddressFields } from './PostalAddressFields.tsx'
import type { GeneralValues } from './PostalAddressFields.tsx'

// The Workspace's name, postal address or time zone, each a setting of its own: the update sends the
// Workspace as read with the one `setting` changed (ADR 0206), so the others go back as they were.
// The time zone (ADR 0057), which every report counts its days in, needs workspace:timezone; the
// other two need workspace:update (ADR 0043). `onSaved` hands the update's answer to the caller,
// which can keep the postal code advice after the form closes.
export function WorkspaceForm({
  workspaceId,
  setting,
  saved,
  onSaved,
  onClose,
}: {
  workspaceId: string
  setting: 'name' | 'postalAddress' | 'timezone'
  saved?: SiteWorkspaceUpdateResult | undefined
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
          ) : null}
          {setting === 'postalAddress' ? <PostalAddressFields form={form} saved={saved} /> : null}
          {setting === 'timezone' ? (
            <form.AppField name="timezone">
              {(field) => (
                <field.SelectField
                  aria-label={t(($) => $.settings.timezoneLabel)}
                  description={t(($) => $.settings.timezoneDescription)}
                  data={TIME_ZONES}
                  searchable
                  allowDeselect={false}
                />
              )}
            </form.AppField>
          ) : null}
          <FormActions onCancel={onClose} loading={mutation.isPending} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </>
  )
}
