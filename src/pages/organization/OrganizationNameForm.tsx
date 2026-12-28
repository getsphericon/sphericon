import { Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { FormActions } from '../../forms/FormActions.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteUpdateOrganizationInput as zSiteUpdateOrganizationInput } from '../../generated/site-orval/forms.ts'
import type { SiteUpdateOrganizationInput } from '../../generated/site-orval/models.ts'
import {
  getSiteOrganizationsGetSuspenseQueryOptions,
  useSiteOrganizationsUpdate,
} from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

// The rename of the Organization: the read sent back with its name changed (ADR 0206). The server
// compares its revision, so a rename of a name someone else changed meanwhile is refused.
export function OrganizationNameForm({
  organizationId,
  onClose,
}: {
  organizationId: string
  onClose: () => void
}) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(getSiteOrganizationsGetSuspenseQueryOptions(organizationId))
  const values: SiteUpdateOrganizationInput = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateOrganizationInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteOrganizationsUpdate({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.organization.saved))
        onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.errorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: SiteUpdateOrganizationInput) {
    await mutation.mutateAsync({ organizationId, data: value })
  }

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="name">
            {(field) => (
              <field.TextField
                aria-label={t(($) => $.organization.nameLabel)}
                aria-required
                data-autofocus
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
