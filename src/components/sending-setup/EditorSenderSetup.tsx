import { Button, Group, Stack } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { IntegrationChannel, SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { InlineHint } from '../InlineHint.tsx'
import { senderDomain } from './senderDomain.ts'
import { senderSetupOptions } from './senderSetup.ts'
import { SenderSetupModal } from './SenderSetupModal.tsx'

// Keep the authoring form mounted while the sender setup saves Workspace settings.
export function EditorSenderSetup({
  channel,
  sender,
  onSelect,
}: {
  channel: IntegrationChannel
  sender: SiteIntegrationResource | undefined
  onSelect: (id: string) => void
}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const workspace = useQuery(workspaceOptions(workspaceId)).data
  const canManage = can(workspace, 'integrations:manage')
  const domain = sender ? senderDomain(sender) : ''
  const { data: progress } = useQuery({
    ...senderSetupOptions(workspaceId),
    enabled: canManage && domain !== '',
  })
  const readiness = progress?.senders.find(({ id }) => id === sender?.id)
  const pendingDNS = readiness?.status === 'pendingDns'
  const canContinue = pendingDNS || readiness?.needsPostalAddress || readiness?.needsConsent
  const [setup, setSetup] = useState<{ senderId?: string } | null>(null)

  if (!canManage) {
    return null
  }

  return (
    <Stack gap="xs" align="start">
      {pendingDNS && (
        <InlineHint>
          {t(($) => $.settings.sendingProviders.draftDomainPending, { domain })}
        </InlineHint>
      )}
      <Group gap="xs">
        {sender && canContinue && (
          <Button
            type="button"
            size="compact-sm"
            variant="light"
            onClick={() => setSetup({ senderId: sender.id })}
          >
            {t(($) => $.settings.sendingProviders.continueSetup)}
          </Button>
        )}
        <Button type="button" size="compact-sm" variant="subtle" onClick={() => setSetup({})}>
          {t(($) => $.settings.sendingProviders.setupSender)}
        </Button>
      </Group>
      {setup && (
        <SenderSetupModal
          workspaceId={workspaceId}
          channel={channel}
          {...setup}
          intendedUse="marketing"
          onClose={() => setSetup(null)}
          onDone={(configured) => {
            onSelect(configured.id)
            setSetup(null)
          }}
        />
      )}
    </Stack>
  )
}
