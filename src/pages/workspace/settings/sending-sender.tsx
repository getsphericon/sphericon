import { Badge, Group, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import { deliveryFeedback, isBuiltInConfig } from '../../../components/sending-setup/senderSetup.ts'
import { SenderSetupSections } from '../../../components/sending-setup/SenderSetupSections.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteIntegrationsGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { useProviderEntry } from '../../../hooks/useProviderEntry.ts'
import { Route as providersRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as providerRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId.tsx'
import { Route as noticesRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/delivery-notifications.tsx'
import { Route as editSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/edit.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { can } from '../../../utils/permissions.ts'
import { ProviderIssueBadge, ProviderIssuesModal } from '../ProviderIssues.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { SingleSenderSettings } from './SingleSenderSettings.tsx'

export function SendingSenderPage() {
  const { workspaceId, senderId } = Route.useParams()
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.integrations.loadError)}
      renderError={(error) => (hasErrorStatus(error, [404]) ? <NotFoundPage /> : undefined)}
    >
      <SenderDetails key={senderId} workspaceId={workspaceId} id={senderId} />
    </QueryBoundary>
  )
}

function SenderDetails({ workspaceId, id }: { workspaceId: string; id: string }) {
  const { t } = useTranslation()
  const { data: sender } = useSuspenseQuery(
    siteIntegrationsGetOptions({ path: { workspaceId, id } }),
  )
  const { config } = sender
  const provider = useProviderEntry(workspaceId, sender.provider)
  const openRecord = !sender.discardedAt

  return (
    <SettingsFrame workspaceId={workspaceId} title={sender.name}>
      {(workspace) => {
        const canManage = openRecord && can(workspace, 'integrations:manage')
        return (
          <Stack>
            <AnchorLink to={providersRoute.to} params={{ workspaceId }}>
              {t(($) => $.settings.sendingProviders.accounts)}
            </AnchorLink>
            <SenderHealth workspaceId={workspaceId} sender={sender} canManage={canManage} />
            {'from' in config && <Text>{config.from}</Text>}
            {config.kind === 'connectedSms' && <Text>{config.settings.from}</Text>}
            {'username' in config && sender.channel === 'telegram' && (
              <Text>{`@${config.username}`}</Text>
            )}
            {'connectionId' in config && (
              <AnchorLink
                to={accountRoute.to}
                params={{ workspaceId, connectionId: config.connectionId }}
              >
                {t(($) => $.settings.sendingProviders.account.title)}
              </AnchorLink>
            )}
            {isBuiltInConfig(config) && (
              <BuiltInProviderLink workspaceId={workspaceId} providerId={config.providerId} />
            )}
            {canManage && (sender.editableSettings ?? sender.attachmentSettings) && (
              <ButtonLink
                to={editSenderRoute.to}
                params={{ workspaceId, senderId: id }}
                variant="default"
                w="fit-content"
              >
                {t(($) => $.settings.integrations.credentials.editSender)}
              </ButtonLink>
            )}
            <SingleSenderSettings workspaceId={workspaceId} sender={sender} canManage={canManage} />
            {canManage &&
              sender.channel === 'email' &&
              !('connectionId' in config) &&
              !isBuiltInConfig(config) && (
                <SenderSetupSections
                  workspace={workspace}
                  senders={[sender]}
                  steps={provider?.setupSteps ?? []}
                />
              )}
          </Stack>
        )
      }}
    </SettingsFrame>
  )
}

// A Built-in provider's sender has no account: it leads back to the Provider's own page.
function BuiltInProviderLink({
  workspaceId,
  providerId,
}: {
  workspaceId: string
  providerId: string
}) {
  const provider = useProviderEntry(workspaceId, providerId)
  return (
    <AnchorLink to={providerRoute.to} params={{ workspaceId, providerId }}>
      {provider?.displayName ?? providerId}
    </AnchorLink>
  )
}

function SenderHealth({
  workspaceId,
  sender,
  canManage,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  canManage: boolean
}) {
  const { t } = useTranslation()
  const [showIssues, issues] = useDisclosure()
  return (
    <>
      <Group>
        <ProviderIssueBadge
          workspaceId={workspaceId}
          record={sender}
          onOpen={issues.open}
          fallback={
            <Badge color={sender.enabled ? 'green' : 'gray'}>
              {sender.enabled
                ? t(($) => $.settings.integrations.senderStatus.enabled)
                : t(($) => $.settings.integrations.senderStatus.disabled)}
            </Badge>
          }
        />
        {canManage && deliveryFeedback(sender)?.canSetUp && (
          <ButtonLink
            size="compact-xs"
            variant="subtle"
            to={noticesRoute.to}
            params={{ workspaceId, senderId: sender.id }}
          >
            {t(($) => $.settings.integrations.feedback.repair)}
          </ButtonLink>
        )}
      </Group>
      {showIssues && (
        <ProviderIssuesModal
          workspaceId={workspaceId}
          record={sender}
          canManage={canManage}
          onClose={issues.close}
        />
      )}
    </>
  )
}
