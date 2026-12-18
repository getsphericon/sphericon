import { Badge, Button, Group, Tooltip } from '@mantine/core'
import { IconArrowBackUp, IconUpload } from '@tabler/icons-react'
import type { UseMutationOptions } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { draftState } from '../utils/draftState.ts'
import type { ActivityState } from '../utils/draftState.ts'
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
// `children` are the page's other header controls (Edit, its menu): they join Revert in one
// button group after Publish (docs/standards/ui.md, "Page header").
export function DraftControls<TPublished, TPublishError, TReverted, TRevertError>({
  workspaceId,
  resource,
  publishMutation,
  revertMutation,
  messages,
  handlePublishError,
  beforePublish,
  reviewing,
  publishUnavailable,
  children,
}: {
  workspaceId: string
  resource: {
    id: string
    activityState: ActivityState
    live: object | null
    draft: object | null
  }
  publishMutation: UseMutationOptions<TPublished, TPublishError, PublishVariables>
  revertMutation: UseMutationOptions<TReverted, TRevertError, ResourcePath>
  messages: { published: string; reverted: string; errorTitle: string }
  // Takes over a refused Publish before its toast: true when it dealt with the error itself.
  handlePublishError?: (error: TPublishError) => boolean
  beforePublish: (publish: (revision: number) => void) => void
  reviewing: boolean
  publishUnavailable?: string | undefined
  children?: ReactNode
}) {
  const path = { workspaceId, id: resource.id }
  const publish = useResourceMutation({
    mutation: publishMutation,
    successMessage: messages.published,
    errorTitle: messages.errorTitle,
    ...(handlePublishError && { handleError: handlePublishError }),
  })
  const revert = useResourceMutation({
    mutation: revertMutation,
    successMessage: messages.reverted,
    errorTitle: messages.errorTitle,
  })
  const { pending, publishable } = draftState({
    active: resource.activityState === 'active',
    hasLive: resource.live !== null,
    hasDraft: resource.draft !== null,
    dirty: false,
  })

  return (
    <DraftActions
      pending={pending}
      publishable={publishable}
      publishUnavailable={publishUnavailable}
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
// page, the Automation builder). Revert asks first: the draft it drops cannot be got back
// (docs/standards/ui.md, "Deleting").
export function DraftActions({
  pending,
  publishable,
  publishing,
  reverting,
  disabled = false,
  publishUnavailable,
  onPublish,
  onRevert,
  children,
}: {
  pending: boolean
  publishable: boolean
  publishing: boolean
  reverting: boolean
  disabled?: boolean
  publishUnavailable?: string | undefined
  onPublish: () => void
  onRevert: () => void
  children?: ReactNode
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const revert = () =>
    confirm({
      title: t(($) => $.draft.revertTitle),
      description: t(($) => $.draft.revertDescription),
      confirmLabel: t(($) => $.draft.revert),
      onConfirm: onRevert,
    })
  return (
    <Group gap="xs" wrap="nowrap">
      {pending && (
        <Badge color="yellow" variant="light">
          {t(($) => $.draft.pending)}
        </Badge>
      )}
      {/* Publish is the page's one filled button: the action of its state, first. While an
          editor holds an edit it is disabled, and the editor's Save is the next step. With
          nothing to publish it stays in view, looks disabled and says when it is available
          (docs/standards/ui.md, "Disabled actions"): `data-disabled` rather than `disabled`, so
          the Tooltip shows on hover and focus (Mantine's "Disabled button with Tooltip"). */}
      {publishUnavailable === undefined && (publishable || disabled) ? (
        <Button
          leftSection={<IconUpload size={14} aria-hidden />}
          disabled={disabled}
          loading={publishing}
          onClick={onPublish}
        >
          {t(($) => $.draft.publish)}
        </Button>
      ) : (
        <Tooltip
          label={publishUnavailable ?? t(($) => $.draft.nothingToPublish)}
          events={{ hover: true, focus: true, touch: true }}
        >
          <Button
            leftSection={<IconUpload size={14} aria-hidden />}
            data-disabled
            aria-disabled
            onClick={(event) => event.preventDefault()}
          >
            {t(($) => $.draft.publish)}
          </Button>
        </Tooltip>
      )}
      {/* Revert and the page's other controls (`children`: Edit, its menu) are one group. */}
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
