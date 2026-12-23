import { Button, Group, Tooltip } from '@mantine/core'
import { IconArrowBackUp, IconUpload } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { SitePublicationDecision } from '../generated/site-orval/models.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import {
  offersPublication,
  publicationLabel,
  publicationUnavailable,
} from '../utils/publicationDecision.ts'
import { headerControl } from './headerControl.ts'
import { StatusIndicator } from './StatusIndicator.tsx'

// The draft actions of an editor that runs its own Publish and Revert mutations (a Rule's edit
// page, the Automation builder). Revert asks first: the draft it drops cannot be got back
// (docs/standards/ui.md, "Deleting").
export function DraftActions({
  pending,
  decision,
  publishing,
  reverting,
  disabled = false,
  onPublish,
  onRevert,
  children,
}: {
  pending: boolean
  decision: SitePublicationDecision
  publishing: boolean
  reverting: boolean
  disabled?: boolean
  onPublish: () => void
  onRevert: () => void
  children?: ReactNode
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const unavailable = publicationUnavailable(t, decision)
  const revert = () =>
    confirm({
      title: t(($) => $.draft.revertTitle),
      description: t(($) => $.draft.revertDescription),
      confirmLabel: t(($) => $.draft.revert),
      onConfirm: onRevert,
    })
  return (
    <Group gap="xs" wrap="nowrap">
      {pending && <StatusIndicator type="info">{t(($) => $.draft.pending)}</StatusIndicator>}
      {/* Publish is the page's one filled button: the action of its state, first. While an
          editor holds an edit it is disabled, and the editor's Save is the next step. With
          nothing to publish it stays in view, looks disabled and says when it is available
          (docs/standards/ui.md, "Disabled actions"): `data-disabled` rather than `disabled`, so
          the Tooltip shows on hover and focus (Mantine's "Disabled button with Tooltip"). */}
      {unavailable === undefined && offersPublication(decision) ? (
        <Button
          leftSection={<IconUpload size={14} aria-hidden />}
          disabled={disabled}
          loading={publishing}
          onClick={onPublish}
        >
          {publicationLabel(t, decision)}
        </Button>
      ) : (
        <Tooltip label={unavailable} events={{ hover: true, focus: true, touch: true }}>
          <Button
            leftSection={<IconUpload size={14} aria-hidden />}
            disabled={disabled}
            data-disabled
            aria-disabled
            onClick={(event) => event.preventDefault()}
          >
            {publicationLabel(t, decision)}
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
