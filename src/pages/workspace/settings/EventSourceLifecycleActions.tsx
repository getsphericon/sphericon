import { Button, Menu } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import {
  siteEventSourcesArchiveMutation,
  siteEventSourcesDisableMutation,
  siteEventSourcesEnableMutation,
  siteEventSourcesUnarchiveMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteEventSourceResource } from '../../../generated/site/types.gen.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'

interface LifecycleProps {
  workspaceId: string
  source: SiteEventSourceResource
}

export function RestoreEventSourceInput({ workspaceId, source }: LifecycleProps) {
  const { t } = useTranslation()
  const restore = useResourceMutation({
    mutation: siteEventSourcesUnarchiveMutation(),
    errorTitle: t(($) => $.settings.eventSources.restoreError),
  })
  const path = { workspaceId, platform: source.platform, inputId: source.inputId }
  return (
    <Button loading={restore.isPending} onClick={() => restore.mutate({ path })}>
      {t(($) => $.settings.eventSources.restore)}
    </Button>
  )
}

export function EventSourceLifecycleActions({
  workspaceId,
  source,
  onArchive,
}: LifecycleProps & { onArchive: () => void }) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const path = { workspaceId, platform: source.platform, inputId: source.inputId }
  const disable = useResourceMutation({
    mutation: siteEventSourcesDisableMutation(),
    errorTitle: t(($) => $.settings.eventSources.disableError),
  })
  const enable = useResourceMutation({
    mutation: siteEventSourcesEnableMutation(),
    errorTitle: t(($) => $.settings.eventSources.enableError),
  })
  const archive = useResourceMutation({
    mutation: siteEventSourcesArchiveMutation(),
    errorTitle: t(($) => $.settings.eventSources.archiveError),
    onDone: onArchive,
  })
  const pending = disable.isPending || enable.isPending || archive.isPending

  return (
    <>
      {source.enabled ? (
        <Menu.Item
          disabled={pending}
          onClick={() =>
            confirm({
              title: t(($) => $.settings.eventSources.disableTitle),
              description: t(($) => $.settings.eventSources.disableDescription),
              confirmLabel: t(($) => $.settings.eventSources.disable),
              onConfirm: () => disable.mutate({ path }),
            })
          }
        >
          {t(($) => $.settings.eventSources.disable)}
        </Menu.Item>
      ) : (
        <Menu.Item disabled={pending} onClick={() => enable.mutate({ path })}>
          {t(($) => $.settings.eventSources.enable)}
        </Menu.Item>
      )}
      <Menu.Item
        disabled={pending}
        onClick={() =>
          confirm({
            title: t(($) => $.settings.eventSources.archiveTitle),
            description: t(($) => $.settings.eventSources.archiveDescription),
            confirmLabel: t(($) => $.settings.eventSources.archive),
            onConfirm: () => archive.mutate({ path }),
          })
        }
      >
        {t(($) => $.settings.eventSources.archive)}
      </Menu.Item>
    </>
  )
}
