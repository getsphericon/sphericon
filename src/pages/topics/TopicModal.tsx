import { Button, Modal, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { LeaveDialog, UnsavedChangesDialog } from '../../components/LeaveDialog.tsx'
import { placeRefusals } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteTopicsCreateBody, SiteTopicsUpdateBody } from '../../generated/site-orval/forms.ts'
import type { SiteTopicResource } from '../../generated/site-orval/models.ts'
import {
  useSiteTopicsCreate,
  useSiteTopicsUpdate,
} from '../../generated/site-orval/site-topics/site-topics.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { isSecondFactorRequiredError } from '../../utils/apiErrors.ts'

type TopicToRename = Pick<SiteTopicResource, 'id' | 'name'>

export function TopicModal({
  opened,
  topic,
  onClose,
}: {
  opened: boolean
  topic: TopicToRename | null
  onClose: () => void
}) {
  return opened && <TopicForm key={topic?.id ?? 'new'} topic={topic} onClose={onClose} />
}

function TopicForm({ topic, onClose }: { topic: TopicToRename | null; onClose: () => void }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const notify = useNotify()
  const apiErrorMessage = useApiErrorMessage()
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
            await rename.mutateAsync({ workspaceId, topicId: topic.id, data: value })
          } else {
            await create.mutateAsync({ workspaceId, data: value })
          }
          onClose()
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
  const pending = useSelector(form.store, (state) => state.isSubmitting)
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  const requestClose = () => {
    if (pending || confirmClose) {
      return
    }
    if (changed) {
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
        closeOnEscape={!confirmClose && !pending}
        closeOnClickOutside={!confirmClose && !pending}
        closeButtonProps={{
          disabled: pending,
          size: 'md',
          'aria-label': t(($) => $.actions.close),
        }}
        trapFocus={!confirmClose}
      >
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
      </Modal>
      <UnsavedChangesDialog
        opened={confirmClose}
        message={t(($) => $.leave.message)}
        onStay={() => setConfirmClose(false)}
        onDiscard={onClose}
      />
      <LeaveDialog dirty={changed && !pending} message={t(($) => $.leave.message)} />
    </>
  )
}
