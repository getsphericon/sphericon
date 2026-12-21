import { Button, Modal, Skeleton, Stack, Text, TextInput } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  CustomFieldType as zCustomFieldType,
  SiteUpdateCustomFieldInput as zSiteUpdateCustomFieldInput,
} from '../../generated/site-orval/forms.ts'
import type { CustomFieldType } from '../../generated/site-orval/models.ts'
import {
  getSiteCustomFieldsGetSuspenseQueryOptions,
  getSiteCustomFieldsUnreadCountSuspenseQueryOptions,
  useSiteCustomFieldsUpdate,
} from '../../generated/site-orval/site-custom-fields/site-custom-fields.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'

// The Custom field the form edits is the /site Custom field as it is (ADR 0203, ADR 0206): its name
// and its type are edited, its key never changes, and the update takes the read's other members
// and ignores them.
type CustomFieldValues = z.input<typeof zSiteUpdateCustomFieldInput>

// The edit of a Custom field, in a modal over the list: `id` is the field's, or null while the
// modal is closed. A Save the server accepts closes it.
export function CustomFieldEditModal({ id, onClose }: { id: string | null; onClose: () => void }) {
  const { t } = useTranslation()
  return (
    <Modal opened={id !== null} onClose={onClose} title={t(($) => $.customFields.editTitle)}>
      {id !== null && (
        <QueryBoundary
          fallback={<PageSkeleton />}
          errorTitle={t(($) => $.alerts.customFieldLoadErrorTitle)}
        >
          <CustomFieldEdit key={id} id={id} onClose={onClose} />
        </QueryBoundary>
      )}
    </Modal>
  )
}

function CustomFieldEdit({ id, onClose }: { id: string; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const path = { workspaceId, customFieldId: id }
  const { data } = useSuspenseQuery(
    getSiteCustomFieldsGetSuspenseQueryOptions(path.workspaceId, path.customFieldId),
  )
  // The read field is the form's values as it is; it is typed as the values its fields edit.
  const values: CustomFieldValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateCustomFieldInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteCustomFieldsUpdate({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.notifications.customFieldUpdated))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.customFields.updateError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: CustomFieldValues) {
    await mutation.mutateAsync({
      workspaceId: path.workspaceId,
      customFieldId: path.customFieldId,
      data: value,
    })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const candidate = useSelector(form.store, (state) => state.values.type)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="name">
            {(field) => (
              <field.TextField
                label={t(($) => $.customFields.nameLabel)}
                withAsterisk
                data-autofocus
              />
            )}
          </form.AppField>
          <form.AppField name="type">
            {(field) => (
              <field.SelectField
                label={t(($) => $.customFields.typeLabel)}
                description={t(($) => $.customFields.typeHint)}
                allowDeselect={false}
                data={zCustomFieldType.options.map((type) => ({
                  value: type,
                  label: t(($) => $.customFields.types[type]),
                }))}
              />
            )}
          </form.AppField>
          {candidate !== undefined && (
            <QueryBoundary
              fallback={<Skeleton height={20} />}
              errorTitle={t(($) => $.alerts.customFieldUnreadCountErrorTitle)}
            >
              <UnreadCount path={path} type={candidate} />
            </QueryBoundary>
          )}
          <TextInput label={t(($) => $.customFields.keyLabel)} value={data.key} readOnly />
          <Button type="submit" loading={mutation.isPending}>
            {t(($) => $.actions.save)}
          </Button>
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

// How many Contacts hold a stored value the selected type does not read (ADR 0247): what the
// retype leaves out of the field's tests. It is read again when the type changes.
function UnreadCount({
  path,
  type,
}: {
  path: { workspaceId: string; customFieldId: string }
  type: CustomFieldType
}) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteCustomFieldsUnreadCountSuspenseQueryOptions(path.workspaceId, path.customFieldId, {
      type,
    }),
  )
  return <Text size="sm">{t(($) => $.customFields.unreadCount, { count: data.count })}</Text>
}
