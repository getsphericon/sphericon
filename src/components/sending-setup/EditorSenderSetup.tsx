import { Button, Group, Stack } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { IntegrationChannel, SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { InlineHint } from '../InlineHint.tsx'
import { senderDomain, senderDomainOptions } from './senderDomain.ts'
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
  const domainQuery = useQuery({
    ...senderDomainOptions(workspaceId, domain),
    enabled: canManage && domain !== '',
  })
  const pending = sender && domainQuery.isSuccess && !domainQuery.data?.verified ? sender : null
  const [setup, setSetup] = useState<{ senderId?: string } | null>(null)

  if (!canManage) {
    return null
  }

  return (
    <Stack gap="xs" align="start">
      {pending && (
        <InlineHint>
          {t(($) => $.settings.sendingProviders.draftDomainPending, { domain })}
        </InlineHint>
      )}
      <Group gap="xs">
        {pending && (
          <Button
            type="button"
            size="compact-sm"
            variant="light"
            onClick={() => setSetup({ senderId: pending.id })}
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
