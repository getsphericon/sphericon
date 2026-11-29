import { Group, Paper, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { siteIntegrationsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zIntegrationChannel } from '../../generated/site/zod.gen.ts'
import { Route } from '../../routes/workspaces/$workspaceId/settings/channels.tsx'
import { can } from '../../utils/permissions.ts'
import { IntegrationsSection } from './IntegrationsSection.tsx'
import { SendCapSection } from './SendCapSection.tsx'
import { SendingDomainsSection } from './SendingDomainsSection.tsx'
import { ConfirmedOptInSection } from './settings/ConfirmedOptInSection.tsx'
import { SettingsFrame } from './settings/SettingsFrame.tsx'

function ChannelSettings({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(siteIntegrationsListOptions({ path: { workspaceId } }))
  const { channel: requestedChannel, integration } = Route.useSearch()
  const navigate = Route.useNavigate()
  const selected = data.find((record) => record.id === integration)?.channel ?? requestedChannel
  if (selected) {
    return (
      <SettingsFrame
        workspaceId={workspaceId}
        title={t(($) => $.settings.integrations.channels[selected])}
      >
        {(workspace) => (
          <Stack gap="xl">
            <IntegrationsSection
              key={selected}
              workspace={workspace}
              channelFilter={selected}
              linkedId={integration}
              onLinkedClosed={() => void navigate({ search: { channel: selected }, replace: true })}
            />
            {selected === 'email' && (
              <>
                <SendingDomainsSection
                  workspaceId={workspaceId}
                  canEdit={can(workspace, 'sending_domains:manage')}
                />
                <ConfirmedOptInSection workspace={workspace} />
              </>
            )}
          </Stack>
        )}
      </SettingsFrame>
    )
  }
  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.nav.channels)}>
      {(workspace) => (
        <Stack>
          {zIntegrationChannel.options.map((channel) => {
            const providers = data.filter((provider) => provider.channel === channel)
            let status: string = t(($) => $.channelDirectory.empty)
            if (providers.length > 0) {
              status = providers.some((provider) => provider.enabled)
                ? t(($) => $.channelDirectory.enabled)
                : t(($) => $.channelDirectory.disabled)
            }
            return (
              <Paper key={channel} withBorder p="md">
                <Group justify="space-between">
                  <AnchorLink to={Route.to} params={{ workspaceId }} search={{ channel }}>
                    {t(($) => $.settings.integrations.channels[channel])}
                  </AnchorLink>
                  <Text size="sm">{status}</Text>
                </Group>
              </Paper>
            )
          })}
          {[
            t(($) => $.channelDirectory.webPush),
            t(($) => $.channelDirectory.whatsApp),
            t(($) => $.channelDirectory.mobilePush),
          ].map((label) => (
            <Paper key={label} withBorder p="md">
              <Group justify="space-between">
                <Text>{label}</Text>
                <Text size="sm">{t(($) => $.channelDirectory.planned)}</Text>
              </Group>
            </Paper>
          ))}
          <SendCapSection sendCap={workspace.sendCap} />
        </Stack>
      )}
    </SettingsFrame>
  )
}

export function ChannelsPage() {
  const { t } = useTranslation()
  const { workspaceId } = Route.useParams()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.integrations.loadError)}
    >
      <ChannelSettings workspaceId={workspaceId} />
    </QueryBoundary>
  )
}
