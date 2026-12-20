import { Button, Modal, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteTopicsCreateMutation,
  siteTopicsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteTopicResource } from '../../generated/site/types.gen.ts'
import { zCreateTopicInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'

// A Topic has one value, its name, so a create and a rename take the same body.
type TopicValues = z.input<typeof zCreateTopicInput>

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
  const form = useAppForm({
    defaultValues: { name: topic?.name ?? '' } satisfies TopicValues,
    validators: {
      onDynamic: zCreateTopicInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const create = useResourceMutation({
    mutation: siteTopicsCreateMutation(),
    successMessage: t(($) => $.notifications.topicCreated),
    errorTitle: t(($) => $.alerts.topicSaveErrorTitle),
    form,
    onDone: onClose,
  })
  const rename = useResourceMutation({
    mutation: siteTopicsUpdateMutation(),
    successMessage: t(($) => $.notifications.topicUpdated),
    errorTitle: t(($) => $.alerts.topicSaveErrorTitle),
    form,
    onDone: onClose,
  })
  // The form's submit and the mutations each name the other: a function declaration is hoisted.
  async function save(value: TopicValues) {
    if (topic) {
      await rename.mutateAsync({ path: { workspaceId, topicId: topic.id }, body: value })
    } else {
      await create.mutateAsync({ path: { workspaceId }, body: value })
    }
  }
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
