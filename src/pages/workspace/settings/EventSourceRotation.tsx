import { Menu, Stack, Text } from '@mantine/core'
import { useInterval } from '@mantine/hooks'
import { IconKey, IconKeyOff } from '@tabler/icons-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { RelativeTime } from '../../../components/RelativeTime.tsx'
import type {
  SiteEventSourceKeyResponse,
  SiteEventSourcePreviousKey,
  SiteEventSourceResource,
} from '../../../generated/site-orval/models.ts'
import {
  useSiteEventSourcesRotateKey,
  useSiteEventSourcesRetireKey,
} from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { minutesUntil } from '../../../utils/datetime.ts'
import type { EventSourceInputPath } from './EventSourceLifecycleActions.tsx'

export function EventSourceRotationActions({
  source,
  path,
  onKeyChange,
}: {
  source: SiteEventSourceResource
  path: EventSourceInputPath
  onKeyChange: (issued: SiteEventSourceKeyResponse) => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const rotate = useSiteEventSourcesRotateKey({
    mutation: {
      onSuccess: onKeyChange,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.rotateError),
        ),
    },
  })
  const retire = useSiteEventSourcesRetireKey({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.retireError),
        ),
    },
  })

  const previousKey = source.previousKey
  if (previousKey) {
    return (
      <Menu.Item
        leftSection={<IconKeyOff size={16} />}
        disabled={retire.isPending}
        onClick={() =>
          confirm({
            title: t(($) => $.settings.eventSources.retireConfirmTitle),
            description: t(($) => $.settings.eventSources.retireConfirmDescription),
            confirmLabel: t(($) => $.settings.eventSources.retireKey),
            typedName: source.inputName,
            onConfirm: () =>
              retire.mutate({
                workspaceId: { ...path, keyId: previousKey.id }.workspaceId,
                inputId: { ...path, keyId: previousKey.id }.inputId,
                keyId: previousKey.id,
              }),
          })
        }
      >
        {t(($) => $.settings.eventSources.retireKey)}
      </Menu.Item>
    )
  }

  return (
    <Menu.Item
      leftSection={<IconKey size={16} />}
      disabled={rotate.isPending}
      onClick={() => rotate.mutate({ workspaceId: path.workspaceId, inputId: path.inputId })}
    >
      {t(($) => $.settings.eventSources.rotateKey)}
    </Menu.Item>
  )
}

export function PreviousKeyMetadata({ previousKey }: { previousKey: SiteEventSourcePreviousKey }) {
  const { t } = useTranslation()
  const { formatDuration } = useFormat()
  const [remaining, setRemaining] = useState(() => minutesUntil(previousKey.expiresAt))
  useInterval(() => setRemaining(minutesUntil(previousKey.expiresAt)), 60_000, { autoInvoke: true })
  return (
    <Stack gap="xs">
      <Text size="sm" fw={600}>
        {t(($) => $.settings.eventSources.previousKeyPrefix, { prefix: previousKey.prefix })}
      </Text>
      <Text size="sm">
        {t(($) => $.settings.eventSources.keyIssued)} <RelativeTime value={previousKey.issuedAt} />
      </Text>
      <Text size="sm">
        {t(($) => $.settings.eventSources.overlapRemaining, {
          duration: formatDuration(Math.ceil(remaining) * 60),
        })}
      </Text>
      <Text size="sm">
        {previousKey.lastUsedAt === null ? (
          t(($) => $.settings.eventSources.keyNotUsed)
        ) : (
          <>
            {t(($) => $.settings.eventSources.keyLastUsed)}{' '}
            <RelativeTime value={previousKey.lastUsedAt} />
          </>
        )}
      </Text>
    </Stack>
  )
}
