import { Alert, Group, Stack, Table, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { CenteredEmptyState } from '../../../components/CenteredEmptyState.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import {
  siteAnalyticsClicksByLinkOptions,
  siteAnalyticsClicksByLinkQueryKey,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteAnalyticsLinkOwner,
  SiteAnalyticsRange,
} from '../../../generated/site/types.gen.ts'
import { useAnalyticsChannelNames } from '../../../hooks/useAnalyticsChannelNames.ts'
import { useAnalyticsRange } from '../../../hooks/useAnalyticsRange.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as clicksByLinkRoute } from '../../../routes/workspaces/$workspaceId/analytics/clicks-by-link.tsx'
import { Route as automationReportRoute } from '../../../routes/workspaces/$workspaceId/automations/$automationId/report.tsx'
import { broadcastRoutes } from '../../../utils/broadcastRoutes.ts'
import { ReportBoundary } from './ReportBoundary.tsx'

// The window is `<days>d`; the retention note compares its days with the instance's retention.
function windowDays(range: SiteAnalyticsRange): number {
  return Number.parseInt(range, 10)
}

// Owner is one Broadcast or Automation that carried a link, linked to its report, with its clicks.
// A Broadcast names its Channel; an Automation spans Channels and names none.
function Owner({ workspaceId, owner }: { workspaceId: string; owner: SiteAnalyticsLinkOwner }) {
  const { t } = useTranslation()
  const channelNames = useAnalyticsChannelNames()
  const kind = t(($) => $.analytics.clicksByLink[owner.kind])
  let link: ReactNode
  let caption: string
  switch (owner.kind) {
    case 'broadcast':
      link = (
        <AnchorLink
          to={broadcastRoutes[owner.channel].report}
          params={{ workspaceId, broadcastId: owner.id }}
          size="sm"
        >
          {owner.name}
        </AnchorLink>
      )
      caption = t(($) => $.analytics.clicksByLink.channelOwnerClicks, {
        kind,
        channel: channelNames[owner.channel],
        clicks: owner.clicks,
      })
      break
    case 'automation':
      link = (
        <AnchorLink
          to={automationReportRoute.to}
          params={{ workspaceId, automationId: owner.id }}
          size="sm"
        >
          {owner.name}
        </AnchorLink>
      )
      caption = t(($) => $.analytics.clicksByLink.ownerClicks, { kind, clicks: owner.clicks })
      break
  }
  return (
    <Group gap="xs" wrap="nowrap">
      {link}
      <Text size="xs" c="dimmed">
        {caption}
      </Text>
    </Group>
  )
}

// ClicksByLinkPage is the Clicks by link report: every clicked link of the Workspace in the
// section's window, split by the Broadcast or Automation that carried it.
export function ClicksByLinkPage() {
  return (
    <ReportBoundary tableQueryKeyFor={siteAnalyticsClicksByLinkQueryKey}>
      <ClicksByLinkReport />
    </ReportBoundary>
  )
}

function ClicksByLinkReport() {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const { workspaceId } = clicksByLinkRoute.useParams()
  const range = useAnalyticsRange()

  const report = useSuspenseQuery(
    siteAnalyticsClicksByLinkOptions({ path: { workspaceId }, query: { range } }),
  ).data
  const retentionDays = report.eventsRetentionDays

  return (
    <Stack flex={1}>
      {retentionDays > 0 && retentionDays < windowDays(range) && (
        <Alert color="yellow">
          {t(($) => $.analytics.clicksByLink.retentionNote, { days: retentionDays })}
        </Alert>
      )}

      {report.links.length === 0 ? (
        <CenteredEmptyState title={t(($) => $.analytics.clicksByLink.empty)} />
      ) : (
        <Stack gap="xs">
          <Text size="sm" c="dimmed">
            {t(($) => $.analytics.clicksByLink.hint)}
          </Text>
          <Table.ScrollContainer minWidth={480}>
            <Table>
              <Table.Thead>
                <Table.Tr>
                  <Table.Th>{t(($) => $.analytics.clicksByLink.url)}</Table.Th>
                  <Table.Th>{t(($) => $.analytics.clicksByLink.clicks)}</Table.Th>
                  <Table.Th>{t(($) => $.analytics.clicksByLink.carriedBy)}</Table.Th>
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {report.links.map((link) => (
                  <Table.Tr key={link.url}>
                    <Table.Td>
                      <Text size="sm" lineClamp={1}>
                        {link.url}
                      </Text>
                    </Table.Td>
                    <Table.Td>{formatNumber(link.clicks)}</Table.Td>
                    <Table.Td>
                      <Stack gap={2}>
                        {link.owners.map((owner) => (
                          <Owner
                            key={`${owner.kind}-${owner.id}`}
                            workspaceId={workspaceId}
                            owner={owner}
                          />
                        ))}
                      </Stack>
                    </Table.Td>
                  </Table.Tr>
                ))}
              </Table.Tbody>
            </Table>
          </Table.ScrollContainer>
        </Stack>
      )}
    </Stack>
  )
}
