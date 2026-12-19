import { Button, Menu } from '@mantine/core'
import { IconArchive, IconPlayerPause, IconPlayerPlay } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import {
  siteEventSourcesArchiveMutation,
  siteEventSourcesDisableMutation,
  siteEventSourcesEnableMutation,
  siteEventSourcesUnarchiveMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteEventSourcesEnableData,
  SiteEventSourceResource,
} from '../../../generated/site/types.gen.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'

export type EventSourceInputPath = SiteEventSourcesEnableData['path']

interface LifecycleProps {
  path: EventSourceInputPath
  source: SiteEventSourceResource
}

export function RestoreEventSourceInput({ path }: Pick<LifecycleProps, 'path'>) {
  const { t } = useTranslation()
  const restore = useResourceMutation({
    mutation: siteEventSourcesUnarchiveMutation(),
    errorTitle: t(($) => $.settings.eventSources.restoreError),
  })
  return (
    <Button loading={restore.isPending} onClick={() => restore.mutate({ path })}>
      {t(($) => $.settings.eventSources.restore)}
    </Button>
  )
}

export function EventSourceLifecycleActions({
  path,
  source,
  onArchive,
}: LifecycleProps & { onArchive?: () => void }) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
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
    onDone: () => onArchive?.(),
  })
  const pending = disable.isPending || enable.isPending || archive.isPending

  return (
    <>
      {source.enabled ? (
        <Menu.Item
          leftSection={<IconPlayerPause size={16} />}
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
        <Menu.Item
          leftSection={<IconPlayerPlay size={16} />}
          disabled={pending}
          onClick={() => enable.mutate({ path })}
        >
          {t(($) => $.settings.eventSources.enable)}
        </Menu.Item>
      )}
      <Menu.Divider />
      <Menu.Item
        leftSection={<IconArchive size={16} />}
        disabled={pending}
        onClick={() =>
          confirm({
            title: t(($) => $.settings.eventSources.archiveTitle),
            description: t(($) => $.settings.eventSources.archiveDescription),
            confirmLabel: t(($) => $.settings.eventSources.archive),
            typedName: source.keyPrefix === null ? undefined : source.inputName,
            onConfirm: () => archive.mutate({ path }),
          })
        }
      >
        {t(($) => $.settings.eventSources.archive)}
      </Menu.Item>
    </>
  )
}
