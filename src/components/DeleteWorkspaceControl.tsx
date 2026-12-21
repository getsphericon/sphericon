import { Button, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useSiteWorkspacesDelete } from '../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useActionModal } from '../hooks/useActionModal.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { TypedConfirmation } from './TypedConfirmation.tsx'

// DeleteWorkspaceControl deletes a Workspace once its name is typed (ADR 0043): a button that
// opens the confirmation, which warns what the deletion freezes. The typed name is the dialog's
// alone: the server checks none (ADR 0330). onDone runs once the Workspace is deleted.
export function DeleteWorkspaceControl({
  workspace,
  label,
  onDone,
}: {
  workspace: { id: string; name: string }
  label: string
  onDone: () => void | Promise<void>
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const deleteMutation = useSiteWorkspacesDelete({
    mutation: {
      onSuccess: async () => {
        actionFeedback.success(t(($) => $.settings.danger.deleted))
        await onDone()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.danger.errorTitle),
        ),
    },
  })

  const { open, modal } = useActionModal(
    t(($) => $.settings.danger.modalTitle),
    (close) => (
      <TypedConfirmation
        warning={t(($) => $.settings.danger.warning)}
        inputLabel={t(($) => $.settings.danger.confirmLabel, { name: workspace.name })}
        name={workspace.name}
        confirmLabel={t(($) => $.settings.danger.confirmButton)}
        loading={deleteMutation.isPending}
        onCancel={close}
        onConfirm={() => deleteMutation.mutate({ workspaceId: workspace.id })}
      />
    ),
  )

  return (
    <Stack gap={0} align="flex-start">
      <Button variant="default" onClick={open}>
        {label}
      </Button>
      {modal}
    </Stack>
  )
}
