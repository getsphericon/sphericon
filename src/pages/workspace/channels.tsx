import { Group, Stack, Table } from '@mantine/core'
import {
  IconBrandTelegram,
  IconBrandWhatsapp,
  IconBrowser,
  IconDeviceMobile,
  IconMail,
  IconMessage,
} from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DetailsBadge } from '../../components/DetailsBadge.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { siteIntegrationsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zIntegrationChannel } from '../../generated/site/zod.gen.ts'
import { Route } from '../../routes/workspaces/$workspaceId/settings/channels/index.tsx'
import { channelRoutes } from '../../utils/channelRoutes.ts'
import { SendCapSection } from './SendCapSection.tsx'
import { SettingsFrame } from './settings/SettingsFrame.tsx'

const channelIcons = { email: IconMail, sms: IconMessage, telegram: IconBrandTelegram }
const statusColors = { empty: 'gray', disabled: 'yellow', enabled: 'green', planned: 'blue' }

function ChannelStatus({ status }: { status: keyof typeof statusColors }) {
  const { t } = useTranslation()
  const labels = {
    empty: t(($) => $.channelDirectory.empty),
    disabled: t(($) => $.channelDirectory.disabled),
    enabled: t(($) => $.channelDirectory.enabled),
    planned: t(($) => $.channelDirectory.planned),
  }
  return (
    <DetailsBadge color={statusColors[status]} variant="light">
      {labels[status]}
    </DetailsBadge>
  )
}

function ChannelSettings({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(siteIntegrationsListOptions({ path: { workspaceId } }))
  const navigate = Route.useNavigate()
  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.nav.channels)}>
      {(workspace) => (
        <Stack>
          <TableRefresh
            queryKey={siteIntegrationsListOptions({ path: { workspaceId } }).queryKey}
          />
          <Table striped withTableBorder verticalSpacing="sm" aria-label={t(($) => $.nav.channels)}>
            <Table.Tbody>
              {zIntegrationChannel.options.map((channel) => {
                const providers = data.filter((provider) => provider.channel === channel)
                const Icon = channelIcons[channel]
                let status: keyof typeof statusColors = 'empty'
                if (providers.length > 0) {
                  status = providers.some((provider) => provider.enabled) ? 'enabled' : 'disabled'
                }
                return (
                  <Table.Tr
                    key={channel}
                    data-hover
                    styles={{ tr: { cursor: 'var(--mantine-cursor-type)' } }}
                    onClick={() =>
                      void navigate({ to: channelRoutes[channel], params: { workspaceId } })
                    }
                  >
                    <Table.Td>
                      <Group gap="xs" wrap="nowrap">
                        <Icon size={18} aria-hidden />
                        <AnchorLink
                          c="inherit"
                          fw={500}
                          underline="never"
                          onClick={(event) => event.stopPropagation()}
                          to={channelRoutes[channel]}
                          params={{ workspaceId }}
                        >
                          {t(($) => $.settings.integrations.channels[channel])}
                        </AnchorLink>
                      </Group>
                    </Table.Td>
                    <Table.Td>
                      <ChannelStatus status={status} />
                    </Table.Td>
                  </Table.Tr>
                )
              })}
              {[
                { label: t(($) => $.channelDirectory.webPush), icon: IconBrowser },
                { label: t(($) => $.channelDirectory.whatsApp), icon: IconBrandWhatsapp },
                { label: t(($) => $.channelDirectory.mobilePush), icon: IconDeviceMobile },
              ].map(({ label, icon: Icon }) => (
                <Table.Tr key={label}>
                  <Table.Td>
                    <Group gap="xs" wrap="nowrap">
                      <Icon size={18} aria-hidden />
                      {label}
                    </Group>
                  </Table.Td>
                  <Table.Td>
                    <ChannelStatus status="planned" />
                  </Table.Td>
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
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
