import { Button, Modal, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { UnsavedChangesDialog } from '../../components/LeaveDialog.tsx'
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
  const [confirmClose, setConfirmClose] = useState(false)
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
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  // Nothing closes the dialog while the write is pending or the discard question is up.
  const locked = pending || confirmClose

  // A rename protects dirty edits on dismissal as well as on navigation. A dialog with an address
  // drops what was typed without asking (ADR 0348).
  const requestClose = () => {
    if (locked) {
      return
    }
    if (topic && changed) {
      setConfirmClose(true)
    } else {
      onClose()
    }
  }

  return (
    <>
      <Modal
        opened
        onClose={requestClose}
        title={topic ? t(($) => $.topics.renameTitle) : t(($) => $.topics.createTitle)}
        closeOnEscape={!locked}
        closeOnClickOutside={!locked}
        closeButtonProps={{
          disabled: pending,
          size: 'md',
          'aria-label': t(($) => $.actions.close),
        }}
        trapFocus={!confirmClose}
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
      </Modal>
      <UnsavedChangesDialog
        opened={confirmClose}
        message={t(($) => $.leave.message)}
        onStay={() => setConfirmClose(false)}
        onDiscard={onClose}
      />
    </>
  )
}
