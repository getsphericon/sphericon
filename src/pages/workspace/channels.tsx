import { Group, Stack } from '@mantine/core'
import { IconBrandWhatsapp, IconBrowser, IconDeviceMobile } from '@tabler/icons-react'
import type { Icon } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import type { LinkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { DetailsBadge } from '../../components/DetailsBadge.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowLink } from '../../components/RowLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { siteIntegrationsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zIntegrationChannel } from '../../generated/site/zod.gen.ts'
import { Route } from '../../routes/workspaces/$workspaceId/settings/channels/index.tsx'
import { channelIcons } from '../../utils/channelIcons.ts'
import { channelRoutes } from '../../utils/channelRoutes.ts'
import { SendCapSection } from './SendCapSection.tsx'
import { SettingsFrame } from './settings/SettingsFrame.tsx'

const statusColors = { empty: 'gray', disabled: 'yellow', enabled: 'green', planned: 'blue' }

type ChannelState = keyof typeof statusColors

interface ChannelRow {
  key: string
  label: string
  icon: Icon
  status: ChannelState
  link: LinkOptions | null
}

function ChannelStatus({ status }: { status: ChannelState }) {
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
  // Each Channel the app sends on opens its settings; one still in development has none.
  const rows: ChannelRow[] = [
    ...zIntegrationChannel.options.map((channel) => {
      const providers = data.filter((provider) => provider.channel === channel)
      let status: ChannelState = 'empty'
      if (providers.length > 0) {
        status = providers.some((provider) => provider.enabled) ? 'enabled' : 'disabled'
      }
      return {
        key: channel,
        label: t(($) => $.settings.integrations.channels[channel]),
        icon: channelIcons[channel],
        status,
        link: linkOptions({ to: channelRoutes[channel], params: { workspaceId } }),
      }
    }),
    ...[
      { key: 'webPush', label: t(($) => $.channelDirectory.webPush), icon: IconBrowser },
      { key: 'whatsApp', label: t(($) => $.channelDirectory.whatsApp), icon: IconBrandWhatsapp },
      { key: 'mobilePush', label: t(($) => $.channelDirectory.mobilePush), icon: IconDeviceMobile },
    ].map((row) => ({ ...row, status: 'planned' as const, link: null })),
  ]
  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.nav.channels)}>
      {(workspace) => (
        <Stack>
          <TableRefresh
            queryKey={siteIntegrationsListOptions({ path: { workspaceId } }).queryKey}
          />
          <DataTable
            striped
            aria-label={t(($) => $.nav.channels)}
            data={rows}
            rowClick={{ link: (row) => row.link }}
            columns={[
              {
                accessorKey: 'label',
                header: t(($) => $.channelDirectory.channelColumn),
                cell: ({ row: { original: channel } }) => (
                  <Group gap="xs" wrap="nowrap">
                    <channel.icon size={18} aria-hidden />
                    <RowLink link={channel.link}>{channel.label}</RowLink>
                  </Group>
                ),
              },
              {
                accessorKey: 'status',
                header: t(($) => $.channelDirectory.statusColumn),
                cell: ({ row: { original: channel } }) => <ChannelStatus status={channel.status} />,
              },
            ]}
          />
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
