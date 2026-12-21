import { Button, Modal, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { placeRefusals } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteTopicsCreateBody } from '../../generated/site-orval/forms.ts'
import type { SiteTopicResource } from '../../generated/site-orval/models.ts'
import {
  useSiteTopicsCreate,
  useSiteTopicsUpdate,
} from '../../generated/site-orval/site-topics/site-topics.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { isSecondFactorRequiredError } from '../../utils/apiErrors.ts'

// A Topic has one value, its name, so a create and a rename take the same body.
type TopicValues = z.input<typeof SiteTopicsCreateBody>

// A new Topic or the rename of one, in a modal over the list: `topic` is the Topic to rename, null
// to make a new one, and `opened` is whether the modal shows. A Save the server accepts closes it.
export function TopicModal({
  opened,
  topic,
  onClose,
}: {
  opened: boolean
  topic: SiteTopicResource | null
  onClose: () => void
}) {
  const { t } = useTranslation()
  return (
    <Modal
      opened={opened}
      onClose={onClose}
      title={topic ? t(($) => $.topics.renameTitle) : t(($) => $.topics.createTitle)}
    >
      {/* Another Topic's rename is a form of its own, not this one with other values. */}
      {opened && <TopicForm key={topic?.id ?? 'new'} topic={topic} onClose={onClose} />}
    </Modal>
  )
}

function TopicForm({ topic, onClose }: { topic: SiteTopicResource | null; onClose: () => void }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const notify = useNotify()
  const apiErrorMessage = useApiErrorMessage()
  const successTitle = t(($) => $.notifications.successTitle)
  const create = useSiteTopicsCreate({
    mutation: {
      onSuccess: () => {
        notify({
          outcome: 'success',
          title: successTitle,
          message: t(($) => $.notifications.topicCreated),
        })
        onClose()
      },
    },
  })
  const rename = useSiteTopicsUpdate({
    mutation: {
      onSuccess: () => {
        notify({
          outcome: 'success',
          title: successTitle,
          message: t(($) => $.notifications.topicUpdated),
        })
        onClose()
      },
    },
  })
  const form = useAppForm({
    defaultValues: { name: topic?.name ?? '' } satisfies TopicValues,
    validators: {
      onDynamic: SiteTopicsCreateBody,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        try {
          if (topic) {
            await rename.mutateAsync({ workspaceId, topicId: topic.id, data: value })
          } else {
            await create.mutateAsync({ workspaceId, data: value })
          }
          return undefined
        } catch (error) {
          const refusal = placeRefusals(formApi, error)
          if (refusal.unplaced !== undefined && !isSecondFactorRequiredError(error)) {
            notify({
              outcome: 'error',
              title: t(($) => $.alerts.topicSaveErrorTitle),
              message:
                refusal.unplacedMessage ??
                apiErrorMessage(
                  error,
                  t(($) => $.notifications.errorMessage),
                ),
            })
          }
          return {
            form: refusal.unplaced === undefined ? undefined : (refusal.form ?? 'refused'),
            fields: refusal.fields,
          }
        }
      },
    },
  })
  const pending = create.isPending || rename.isPending
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          <form.AppField name="name">
            {(field) => (
              <field.TextField
                label={t(($) => $.topics.nameLabel)}
                description={t(($) => $.topics.nameDescription)}
                withAsterisk
                data-autofocus
              />
            )}
          </form.AppField>
          <Button type="submit" loading={pending}>
            {t(($) => $.actions.save)}
          </Button>
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !pending} message={t(($) => $.leave.message)} />
    </>
  )
}
