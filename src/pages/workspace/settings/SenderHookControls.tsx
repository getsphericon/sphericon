import { Button, Group, Stack, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ReadOnlyValue } from '../../../components/ReadOnlyValue.tsx'
import type {
  HookOwnership,
  SiteIntegrationResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteIntegrationsInspectHookQueryOptions,
  useSiteIntegrationsConfigureHook,
} from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

export function SenderHookControls({
  workspaceId,
  sender,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
}) {
  const path = { workspaceId, integrationId: sender.id }
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const [checked, setChecked] = useState(false)
  const feedback = useMutationFeedback()
  const status = useQuery(
    getSiteIntegrationsInspectHookQueryOptions(workspaceId, sender.id, {
      query: { enabled: checked, retry: false },
    }),
  )
  const change = useSiteIntegrationsConfigureHook({
    mutation: {
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.integrations.hook.updateError),
        ),
    },
  })
  const ownership = status.isError ? 'unknown' : status.data?.ownership
  const descriptions: Record<HookOwnership, string> = {
    free: t(($) => $.settings.integrations.hook.ownership.free),
    owned: t(($) => $.settings.integrations.hook.ownership.owned),
    held: t(($) => $.settings.integrations.hook.ownership.held),
    manual: t(($) => $.settings.integrations.hook.ownership.manual),
    unknown: t(($) => $.settings.integrations.hook.ownership.unknown),
    unavailable: t(($) => $.settings.integrations.hook.ownership.unavailable),
  }
  const pending = status.isFetching || change.isPending

  function release() {
    confirm({
      title: t(($) => $.settings.integrations.hook.releaseTitle),
      name: sender.name,
      description: t(($) => $.settings.integrations.hook.releaseBody),
      confirmLabel: t(($) => $.settings.integrations.hook.release),
      onConfirm: () => change.mutate({ ...path, data: { action: 'release' } }),
    })
  }

  return (
    <Stack gap={4} mt="md">
      {ownership && (
        <Text component="output" size="sm">
          {descriptions[ownership]}
        </Text>
      )}
      {ownership === 'manual' && (
        <ReadOnlyValue
          value={sender.hookUrl}
          copyLabel={t(($) => $.settings.integrations.inbound.hookUrl)}
        />
      )}
      <Group>
        <Button
          size="compact-sm"
          variant="default"
          disabled={change.isPending}
          loading={status.isFetching}
          onClick={() => {
            if (checked) {
              void status.refetch()
            } else {
              setChecked(true)
            }
          }}
        >
          {t(($) => $.settings.integrations.hook.check)}
        </Button>
        {/* The same action records an address found set on a sender stored as manual, and repairs the
            account's own address, whatever holds the sender's. */}
        {(ownership === 'free' ||
          (ownership === 'owned' && sender.config.callbackSetup === 'manual') ||
          (ownership !== undefined && sender.config.accountCallback?.setup === 'manual')) &&
          sender.enabled && (
            <Button
              size="compact-sm"
              variant="default"
              disabled={pending}
              onClick={() => change.mutate({ ...path, data: { action: 'register' } })}
            >
              {t(($) => $.settings.integrations.hook.register)}
            </Button>
          )}
        {ownership === 'owned' && (
          <Button size="compact-sm" variant="default" disabled={pending} onClick={release}>
            {t(($) => $.settings.integrations.hook.release)}
          </Button>
        )}
      </Group>
    </Stack>
  )
}
