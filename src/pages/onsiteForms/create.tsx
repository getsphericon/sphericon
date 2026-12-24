import { Button, Group, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteOnsiteFormCreateInput as zSiteOnsiteFormCreateInput } from '../../generated/site-orval/forms.ts'
import { getSiteBrandKitGetSuspenseQueryOptions } from '../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import { useSiteOnsiteFormsCreate } from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { useModalCancel } from '../../hooks/formModalContext.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/onsite-forms.tsx'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/edit.tsx'
import { starterDocument } from './document.ts'

const createPopup = zSiteOnsiteFormCreateInput.pick({ name: true }).extend({
  name: zSiteOnsiteFormCreateInput.shape.name.trim().min(1),
})
type CreatePopupValues = z.infer<typeof createPopup>

// The dialog is over the list, at an address of its own (ADR 0348).
export function NewOnsiteFormModal() {
  const { t } = useTranslation()
  const { workspaceId } = listRoute.useParams()
  return (
    <RoutedDialog list={listRoute.to} title={t(($) => $.onsiteForms.create)}>
      {(close) => (
        <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.onsiteForms.loadError)}>
          <CreatePopupBody onClose={() => close()} workspaceId={workspaceId} />
        </QueryBoundary>
      )}
    </RoutedDialog>
  )
}

function CreatePopupBody({ onClose, workspaceId }: { onClose: () => void; workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const cancel = useModalCancel(onClose)
  const navigate = useNavigate()
  const { data: kit } = useSuspenseQuery(getSiteBrandKitGetSuspenseQueryOptions(workspaceId))
  const blank: CreatePopupValues = { name: '' }
  const form = useAppForm({
    defaultValues: blank,
    validators: {
      onDynamic: createPopup,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, create(value)),
    },
  })
  const mutation = useSiteOnsiteFormsCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.onsiteForms.created)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.onsiteForms.saveError),
          form,
        ),
    },
  })
  async function create(value: CreatePopupValues) {
    await mutation.mutateAsync(
      {
        workspaceId,
        data: {
          ...value,
          format: 'popup',
          definition: {
            content: starterDocument(t, {
              background: kit.backgroundColor,
              text: kit.textColor,
              accent: kit.accentColor,
              accentText: kit.buttonTextColor,
            }),
            audience: 'anonymous',
            priority: 'normal',
            closeFrequency: 'afterDays',
            closeFrequencyDays: 7,
          },
        },
      },
      {
        // Opens the new draft's editor. A callback of the call, so it does not run once the dialog
        // is gone.
        onSuccess: (created) =>
          void navigate({
            to: editRoute.to,
            params: { workspaceId, onsiteFormId: created.id },
            replace: true,
            ignoreBlocker: true,
          }),
      },
    )
  }

  // Still pending once created, until the draft's editor opens.
  const pending = mutation.isPending || mutation.isSuccess

  return (
    <SaveForm form={form} pending={pending}>
      <Stack>
        <form.AppField name="name">
          {(field) => (
            <field.TextField label={t(($) => $.onsiteForms.name)} withAsterisk data-autofocus />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={cancel}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={pending}>
            {t(($) => $.actions.continue)}
          </Button>
        </Group>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </SaveForm>
  )
}
