import { Button, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { FormModal } from '../../components/FormModal.tsx'
import { placeRefusals, submitRefusal } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  SiteTopicsCreateBody,
  SiteTopicsCreateResponse,
  SiteTopicsUpdateBody,
} from '../../generated/site-orval/forms.ts'
import type { SiteTopicResource } from '../../generated/site-orval/models.ts'
import {
  useSiteTopicsCreate,
  useSiteTopicsUpdate,
} from '../../generated/site-orval/site-topics/site-topics.ts'
import { useCloseDialog } from '../../hooks/useCloseDialog.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as topicsRoute } from '../../routes/workspaces/$workspaceId/topics.tsx'

type TopicToRename = Pick<SiteTopicResource, 'id' | 'name'>

// The new Topic's dialog is over the list, at an address of its own (ADR 0348).
export function NewTopicModal() {
  const close = useCloseDialog(topicsRoute.to)
  return (
    <TopicModal topic={null} onClose={() => close()} onSaved={() => close({ replace: true })} />
  )
}

// TopicModal creates a Topic (`topic` null) or renames one.
export function TopicModal({
  topic,
  onClose,
  onSaved = onClose,
}: {
  topic: TopicToRename | null
  onClose: () => void
  onSaved?: () => void
}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const feedback = useMutationFeedback()
  const create = useSiteTopicsCreate()
  const rename = useSiteTopicsUpdate()
  const form = useAppForm({
    defaultValues: { name: topic?.name ?? '' },
    validators: {
      onDynamic: topic ? SiteTopicsUpdateBody : SiteTopicsCreateBody,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> => {
        try {
          if (topic) {
            await rename.mutateAsync(
              { workspaceId, topicId: topic.id, data: value },
              { onSuccess: () => onSaved() },
            )
          } else {
            // A callback of the call: it does not run once the dialog is gone. An unreadable
            // answer keeps the dialog open, and the parse below reports it.
            const created = await create.mutateAsync(
              { workspaceId, data: value },
              {
                onSuccess: (answer) => {
                  if (SiteTopicsCreateResponse.safeParse(answer).success) {
                    onSaved()
                  }
                },
              },
            )
            SiteTopicsCreateResponse.parse(created)
          }
          return undefined
        } catch (error) {
          feedback.error(
            error,
            t(($) => $.alerts.topicSaveErrorTitle),
            formApi,
          )
          return submitRefusal(placeRefusals(formApi, error))
        }
      },
    },
  })
  const pending = useSelector(form.store, (state) => state.isSubmitting)
  return (
    // Nothing closes the dialog while the write is pending.
    <FormModal
      opened
      onClose={() => {
        if (!pending) {
          onClose()
        }
      }}
      title={topic ? t(($) => $.topics.renameTitle) : t(($) => $.topics.createTitle)}
      closeOnEscape={!pending}
      closeOnClickOutside={!pending}
      closeButtonProps={{
        disabled: pending,
        size: 'md',
        'aria-label': t(($) => $.actions.close),
      }}
    >
      <SaveForm form={form} pending={pending}>
        <Stack>
          {topic === null ? (
            <Text variant="description" size="sm" c="dimmed">
              {t(($) => $.topics.createDescription)}
            </Text>
          ) : null}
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
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </FormModal>
  )
}
