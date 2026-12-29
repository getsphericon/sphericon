import { Menu } from '@mantine/core'
import {
  IconArchive,
  IconArchiveOff,
  IconBan,
  IconKey,
  IconKeyOff,
  IconPlayerPause,
  IconPlayerPlay,
} from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../../components/Icon.tsx'
import type { SiteEventSourceResource } from '../../../generated/site-orval/models.ts'
import {
  useSiteEventSourcesArchive,
  useSiteEventSourcesCreateKey,
  useSiteEventSourcesCreateKeyRotation,
  useSiteEventSourcesDisable,
  useSiteEventSourcesEnable,
  useSiteEventSourcesRetireKey,
  useSiteEventSourcesRevokeKeys,
  useSiteEventSourcesUnarchive,
} from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import type { SiteEventSourcesEnableMutationVariables as EventSourceInputPath } from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { useShowIssuedKey } from './useShowIssuedKey.ts'

export type { EventSourceInputPath }

interface ActionProps {
  path: EventSourceInputPath
  source: SiteEventSourceResource
}

// What each state of an input allows, with its confirmations and writes (ADR 0300): the items of a
// row's menu and of the input's dialog. The rename and the server-only switch are settings of the
// dialog, with writes of their own.
export function EventSourceInputActions({ path, source }: ActionProps) {
  switch (source.state) {
    case 'archived':
      return <RestoreItem path={path} />
    case 'active':
      return (
        <KeptInputItems path={path} source={source}>
          <DisableItem path={path} source={source} />
        </KeptInputItems>
      )
    case 'disabled':
      return (
        <KeptInputItems path={path} source={source}>
          <EnableItem path={path} />
        </KeptInputItems>
      )
  }
}

// The items of an input that is not archived; `children` turns its intake on or off.
function KeptInputItems({ path, source, children }: ActionProps & { children: ReactNode }) {
  return (
    <>
      {source.keyPrefix === null && <IssueKeyItem path={path} />}
      {source.keyPrefix !== null && !source.previousKey && <RotateKeyItem path={path} />}
      {source.previousKey && (
        <RetireKeyItem path={path} source={source} keyId={source.previousKey.id} />
      )}
      {children}
      <Menu.Divider />
      {source.keyPrefix !== null && <RevokeItem path={path} source={source} />}
      <ArchiveItem path={path} source={source} />
    </>
  )
}

function IssueKeyItem({ path }: Pick<ActionProps, 'path'>) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const showKey = useShowIssuedKey()
  const issue = useSiteEventSourcesCreateKey({
    mutation: {
      gcTime: 0,
      onSuccess: showKey,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.issueError),
        ),
    },
  })
  return (
    <Menu.Item
      leftSection={<Icon icon={IconKey} />}
      disabled={issue.isPending}
      onClick={() => issue.mutate(path)}
    >
      {t(($) => $.settings.eventSources.issueNewKey)}
    </Menu.Item>
  )
}

function RotateKeyItem({ path }: Pick<ActionProps, 'path'>) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const showKey = useShowIssuedKey()
  const rotate = useSiteEventSourcesCreateKeyRotation({
    mutation: {
      gcTime: 0,
      onSuccess: showKey,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.rotateError),
        ),
    },
  })
  return (
    <Menu.Item
      leftSection={<Icon icon={IconKey} />}
      disabled={rotate.isPending}
      onClick={() => rotate.mutate(path)}
    >
      {t(($) => $.settings.eventSources.rotateKey)}
    </Menu.Item>
  )
}

function RetireKeyItem({ path, source, keyId }: ActionProps & { keyId: string }) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const retire = useSiteEventSourcesRetireKey({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.retireError),
        ),
    },
  })
  return (
    <Menu.Item
      leftSection={<Icon icon={IconKeyOff} />}
      disabled={retire.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.settings.eventSources.retireConfirmTitle),
          description: t(($) => $.settings.eventSources.retireConfirmDescription),
          confirmLabel: t(($) => $.settings.eventSources.retireKey),
          typedName: source.inputName,
          onConfirm: () => retire.mutate({ ...path, keyId }),
        })
      }
    >
      {t(($) => $.settings.eventSources.retireKey)}
    </Menu.Item>
  )
}

function RevokeItem({ path, source }: ActionProps) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const revoke = useSiteEventSourcesRevokeKeys({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.disconnectError),
        ),
    },
  })
  return (
    <Menu.Item
      leftSection={<Icon icon={IconBan} />}
      disabled={revoke.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.settings.eventSources.disconnectConfirmTitle),
          description: t(($) => $.settings.eventSources.disconnectConfirmDescription),
          confirmLabel: t(($) => $.settings.eventSources.revokeAccess),
          typedName: source.inputName,
          onConfirm: () => revoke.mutate(path),
        })
      }
    >
      {t(($) => $.settings.eventSources.revokeAccess)}
    </Menu.Item>
  )
}

function DisableItem({ path, source }: ActionProps) {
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
  return (
    <Menu.Item
      leftSection={<Icon icon={IconPlayerPause} />}
      disabled={disable.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.settings.eventSources.disableTitle),
          name: source.inputName,
          description: t(($) => $.settings.eventSources.disableDescription),
          confirmLabel: t(($) => $.settings.eventSources.disable),
          onConfirm: () => disable.mutate(path),
        })
      }
    >
      {t(($) => $.settings.eventSources.disable)}
    </Menu.Item>
  )
}

function EnableItem({ path }: Pick<ActionProps, 'path'>) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const enable = useSiteEventSourcesEnable({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.enableError),
        ),
    },
  })
  return (
    <Menu.Item
      leftSection={<Icon icon={IconPlayerPlay} />}
      disabled={enable.isPending}
      onClick={() => enable.mutate(path)}
    >
      {t(($) => $.settings.eventSources.enable)}
    </Menu.Item>
  )
}

function ArchiveItem({ path, source }: ActionProps) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const archive = useSiteEventSourcesArchive({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.archiveError),
        ),
    },
  })
  return (
    <Menu.Item
      leftSection={<Icon icon={IconArchive} />}
      disabled={archive.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.settings.eventSources.archiveTitle),
          name: source.inputName,
          description: t(($) => $.settings.eventSources.archiveDescription),
          confirmLabel: t(($) => $.settings.eventSources.archive),
          typedName: source.keyPrefix === null ? undefined : source.inputName,
          onConfirm: () => archive.mutate(path),
        })
      }
    >
      {t(($) => $.settings.eventSources.archive)}
    </Menu.Item>
  )
}

function RestoreItem({ path }: Pick<ActionProps, 'path'>) {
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
    <Menu.Item
      leftSection={<Icon icon={IconArchiveOff} />}
      disabled={restore.isPending}
      onClick={() => restore.mutate(path)}
    >
      {t(($) => $.settings.eventSources.restore)}
    </Menu.Item>
  )
}
