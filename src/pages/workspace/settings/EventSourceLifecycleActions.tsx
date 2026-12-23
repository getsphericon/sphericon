import { Button, Menu } from '@mantine/core'
import { IconArchive, IconPlayerPause, IconPlayerPlay } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../../components/Icon.tsx'
import type { SiteEventSourceResource } from '../../../generated/site-orval/models.ts'
import type { SiteEventSourcesEnableMutationVariables as EventSourceInputPath } from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import {
  useSiteEventSourcesUnarchive,
  useSiteEventSourcesDisable,
  useSiteEventSourcesEnable,
  useSiteEventSourcesArchive,
} from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

export type { SiteEventSourcesEnableMutationVariables as EventSourceInputPath } from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'

interface LifecycleProps {
  path: EventSourceInputPath
  source: SiteEventSourceResource
}

export function RestoreEventSourceInput({ path }: Pick<LifecycleProps, 'path'>) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const restore = useSiteEventSourcesUnarchive({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.restoreError),
        ),
    },
  })
  return (
    <Button
      loading={restore.isPending}
      onClick={() => restore.mutate({ workspaceId: path.workspaceId, inputId: path.inputId })}
    >
      {t(($) => $.settings.eventSources.restore)}
    </Button>
  )
}

export function EventSourceLifecycleActions({
  path,
  source,
  onArchive,
}: LifecycleProps & { onArchive?: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const disable = useSiteEventSourcesDisable({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.disableError),
        ),
    },
  })
  const enable = useSiteEventSourcesEnable({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.enableError),
        ),
    },
  })
  const archive = useSiteEventSourcesArchive({
    mutation: {
      onSuccess: () => onArchive?.(),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.archiveError),
        ),
    },
  })
  const pending = disable.isPending || enable.isPending || archive.isPending

  return (
    <>
      {source.enabled ? (
        <Menu.Item
          leftSection={<Icon icon={IconPlayerPause} />}
          disabled={pending}
          onClick={() =>
            confirm({
              title: t(($) => $.settings.eventSources.disableTitle),
              description: t(($) => $.settings.eventSources.disableDescription),
              confirmLabel: t(($) => $.settings.eventSources.disable),
              onConfirm: () =>
                disable.mutate({ workspaceId: path.workspaceId, inputId: path.inputId }),
            })
          }
        >
          {t(($) => $.settings.eventSources.disable)}
        </Menu.Item>
      ) : (
        <Menu.Item
          leftSection={<Icon icon={IconPlayerPlay} />}
          disabled={pending}
          onClick={() => enable.mutate({ workspaceId: path.workspaceId, inputId: path.inputId })}
        >
          {t(($) => $.settings.eventSources.enable)}
        </Menu.Item>
      )}
      <Menu.Divider />
      <Menu.Item
        leftSection={<Icon icon={IconArchive} />}
        disabled={pending}
        onClick={() =>
          confirm({
            title: t(($) => $.settings.eventSources.archiveTitle),
            description: t(($) => $.settings.eventSources.archiveDescription),
            confirmLabel: t(($) => $.settings.eventSources.archive),
            typedName: source.keyPrefix === null ? undefined : source.inputName,
            onConfirm: () =>
              archive.mutate({ workspaceId: path.workspaceId, inputId: path.inputId }),
          })
        }
      >
        {t(($) => $.settings.eventSources.archive)}
      </Menu.Item>
    </>
  )
}
