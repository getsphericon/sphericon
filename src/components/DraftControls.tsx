import { Badge, Button, Group } from '@mantine/core'
import { IconArrowBackUp, IconUpload } from '@tabler/icons-react'
import type { UseMutationOptions } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { draftState } from '../utils/draftState.ts'
import type { DraftStatus } from '../utils/draftState.ts'
import { headerControl } from './headerControl.ts'

// Publish names the revision its review was read on (ADR 0205), which `beforePublish` hands it;
// Revert names none, and the last write wins.
interface ResourcePath {
  path: { workspaceId: string; id: string }
}
interface PublishVariables extends ResourcePath {
  body: { revision: number }
}

// DraftControls shows what an Automation or a Rule has beside its live version (ADR 0065): a
// pending-draft badge, Publish and Revert, which run the generated mutations it is given (each
// refreshes its resource's queries). A never-published draft is not offered Revert.
// `beforePublish` takes Publish over to show the review first, and runs the publish it is handed
// with the revision that review was read on to go ahead; Publish is pending while `reviewing`, the
// read of that review, is.
// `children` are the page's other header controls (Deactivate, Edit): they join Revert in one
// button group after Publish (docs/standards/ui.md, "Page header").
export function DraftControls<TPublished, TPublishError, TReverted, TRevertError>({
  workspaceId,
  resource,
  publishMutation,
  revertMutation,
  messages,
  beforePublish,
  reviewing,
  children,
}: {
  workspaceId: string
  resource: {
    id: string
    status: DraftStatus
    live: object | null
    draft: object | null
  }
  publishMutation: UseMutationOptions<TPublished, TPublishError, PublishVariables>
  revertMutation: UseMutationOptions<TReverted, TRevertError, ResourcePath>
  messages: { published: string; reverted: string; errorTitle: string }
  beforePublish: (publish: (revision: number) => void) => void
  reviewing: boolean
  children?: ReactNode
}) {
  const path = { workspaceId, id: resource.id }
  const publish = useResourceMutation({
    mutation: publishMutation,
    successMessage: messages.published,
    errorTitle: messages.errorTitle,
  })
  const revert = useResourceMutation({
    mutation: revertMutation,
    successMessage: messages.reverted,
    errorTitle: messages.errorTitle,
  })
  const { pending, publishable } = draftState({
    active: resource.status === 'active',
    hasLive: resource.live !== null,
    hasDraft: resource.draft !== null,
    dirty: false,
  })

  return (
    <DraftActions
      pending={pending}
      publishable={publishable}
      publishing={publish.isPending || reviewing}
      reverting={revert.isPending}
      onPublish={() => beforePublish((revision) => publish.mutate({ path, body: { revision } }))}
      onRevert={() => revert.mutate({ path })}
    >
      {children}
    </DraftActions>
  )
}

// The draft actions of an editor that runs its own Publish and Revert mutations (a Rule's edit
// page, the Automation builder). While the editor holds unsaved edits, `unsaved` is its leave
// dialog's message, and Revert asks first in those words: it discards them.
export function DraftActions({
  pending,
  publishable,
  publishing,
  reverting,
  disabled = false,
  unsaved,
  onPublish,
  onRevert,
  children,
}: {
  pending: boolean
  publishable: boolean
  publishing: boolean
  reverting: boolean
  disabled?: boolean
  unsaved?: string
  onPublish: () => void
  onRevert: () => void
  children?: ReactNode
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const revert = () => {
    if (unsaved === undefined) {
      onRevert()
      return
    }
    confirm({
      title: t(($) => $.draft.revertUnsavedTitle),
      description: unsaved,
      confirmLabel: t(($) => $.draft.revert),
      destructive: true,
      cancelLabel: t(($) => $.leave.stay),
      onConfirm: onRevert,
    })
  }
  return (
    <Group gap="xs" wrap="nowrap">
      {pending && (
        <Badge color="yellow" variant="light">
          {t(($) => $.draft.pending)}
        </Badge>
      )}
      {/* Publish is the page's one filled button: the action of its state, first. */}
      <Button
        leftSection={<IconUpload size={14} aria-hidden />}
        disabled={disabled || !publishable}
        loading={publishing}
        onClick={onPublish}
      >
        {t(($) => $.draft.publish)}
      </Button>
      {/* Revert and the page's other controls (`children`: Deactivate, Edit) are one group. */}
      {pending || children ? (
        <Button.Group>
          {pending && (
            <Button
              {...headerControl}
              leftSection={<IconArrowBackUp size={14} aria-hidden />}
              loading={reverting}
              disabled={disabled}
              onClick={revert}
            >
              {t(($) => $.draft.revert)}
            </Button>
          )}
          {children}
        </Button.Group>
      ) : null}
    </Group>
  )
}
