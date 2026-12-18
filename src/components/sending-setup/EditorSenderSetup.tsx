import { Group, Stack, VisuallyHidden } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { IntegrationChannel, SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as sendingProvidersRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as accountRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { InlineHint } from '../InlineHint.tsx'
import { ButtonLink } from '../RouterLink.tsx'
import { senderDomain } from './senderDomain.ts'
import { senderSetupOptions } from './senderSetup.ts'

// A link that opens in a new tab says so to a screen reader (WCAG 3.2.5).
function NewTabLabel({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <>
      {children} <VisuallyHidden>{t(($) => $.accessibility.opensInNewTab)}</VisuallyHidden>
    </>
  )
}

// Sender setup is a page of its own and opens in a new tab, so the unsaved draft in this one stays
// as it is (ADR 0299). The sender it makes shows in the editor's list when the person returns: the
// list is read again when the window regains focus, as every query of the app is once it is stale.
export function EditorSenderSetup({
  channel,
  sender,
}: {
  channel: IntegrationChannel
  sender: SiteIntegrationResource | undefined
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
  const params = { workspaceId }
  const newTab = { target: '_blank', rel: 'noreferrer' } as const

  if (!canManage) {
    return null
  }

  const connectionId =
    sender && 'connectionId' in sender.config ? sender.config.connectionId : undefined
  const continueLabel = (
    <NewTabLabel>{t(($) => $.settings.sendingProviders.continueSetup)}</NewTabLabel>
  )

  return (
    <Stack gap="xs" align="start">
      {pendingDNS && (
        <InlineHint>
          {t(($) => $.settings.sendingProviders.draftDomainPending, { domain })}
        </InlineHint>
      )}
      <Group gap="xs">
        {sender &&
          canContinue &&
          (connectionId === undefined ? (
            <ButtonLink
              {...newTab}
              size="compact-sm"
              variant="light"
              to={sendingProvidersRoute.to}
              params={params}
              search={{ sender: sender.id }}
            >
              {continueLabel}
            </ButtonLink>
          ) : (
            <ButtonLink
              {...newTab}
              size="compact-sm"
              variant="light"
              to={accountRoute.to}
              params={{ workspaceId, connectionId }}
            >
              {continueLabel}
            </ButtonLink>
          ))}
        <ButtonLink
          {...newTab}
          size="compact-sm"
          variant="subtle"
          to={sendingProvidersRoute.to}
          params={params}
          search={{ setup: channel }}
        >
          <NewTabLabel>{t(($) => $.settings.sendingProviders.setupSender)}</NewTabLabel>
        </ButtonLink>
      </Group>
    </Stack>
  )
}
