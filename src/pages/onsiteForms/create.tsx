import { Button, Group, Modal, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteOnsiteFormCreateInput as zSiteOnsiteFormCreateInput } from '../../generated/site-orval/forms.ts'
import { getSiteBrandKitGetSuspenseQueryOptions } from '../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import { useSiteOnsiteFormsCreate } from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/onsite-forms/$onsiteFormId/edit.tsx'
import { starterDocument } from './document.ts'

const createPopup = zSiteOnsiteFormCreateInput.pick({ name: true }).extend({
  name: zSiteOnsiteFormCreateInput.shape.name.trim().min(1),
})
type CreatePopupValues = z.infer<typeof createPopup>

export function OnsiteFormCreateModal({
  opened,
  onClose,
  workspaceId,
}: {
  opened: boolean
  onClose: () => void
  workspaceId: string
}) {
  const { t } = useTranslation()
  return (
    <Modal opened={opened} onClose={onClose} title={t(($) => $.onsiteForms.create)}>
      <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.onsiteForms.loadError)}>
        <CreatePopupBody onClose={onClose} workspaceId={workspaceId} />
      </QueryBoundary>
    </Modal>
  )
}

function CreatePopupBody({ onClose, workspaceId }: { onClose: () => void; workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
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
      onSuccess: async (created) => {
        actionFeedback.success(t(($) => $.onsiteForms.created))

        await navigate({ to: editRoute.to, params: { workspaceId, onsiteFormId: created.id } })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.onsiteForms.saveError),
          form,
        ),
    },
  })
  async function create(value: CreatePopupValues) {
    await mutation.mutateAsync({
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
    })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="name">
          {(field) => (
            <field.TextField label={t(($) => $.onsiteForms.name)} withAsterisk data-autofocus />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={mutation.isPending}>
            {t(($) => $.actions.continue)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}
