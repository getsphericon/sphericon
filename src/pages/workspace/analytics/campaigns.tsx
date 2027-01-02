import { Alert, Badge, Group, Stack, Stat, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../../components/PagedTable.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import type {
  SiteCampaignAmount,
  SiteCampaignFigures,
  SiteCampaignRow,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteAnalyticsCampaignsQueryOptions,
  getSiteAnalyticsCampaignsSuspenseQueryOptions,
} from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsPeriod } from '../../../hooks/useAnalyticsPeriod.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as adSpendRoute } from '../../../routes/workspaces/$workspaceId/analytics/ad-spend.tsx'
import { Route as campaignsRoute } from '../../../routes/workspaces/$workspaceId/analytics/campaigns.tsx'
import { Route as settingsRoute } from '../../../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import { withPage } from '../../../searchSchemas.ts'
import { DeletedVisitorsNote } from './DeletedVisitorsNote.tsx'
import { ReportBoundary } from './ReportBoundary.tsx'

const ofNoCampaign = ({ kind }: SiteCampaignRow) =>
  kind === 'visits_without_campaign' || kind === 'orders_without_source'

// CampaignsPage is the report of campaigns (ADR 0427): what each cost and brought in the section's
// period, by a rule of its own, which it names.
export function CampaignsPage() {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader title={t(($) => $.analytics.campaigns.title)} />
      <ReportBoundary errorTitle={t(($) => $.analytics.campaigns.loadError)}>
        <CampaignsReport />
      </ReportBoundary>
    </>
  )
}

function CampaignsReport() {
  const { t } = useTranslation()
  const { formatMoney, formatNumber } = useFormat()
  const { workspaceId } = campaignsRoute.useParams()
  const { page } = campaignsRoute.useSearch()
  const navigate = campaignsRoute.useNavigate()
  const params = { ...useAnalyticsPeriod(), page }
  const report = useSuspenseQuery(
    getSiteAnalyticsCampaignsSuspenseQueryOptions(workspaceId, params),
  ).data
  const currency = report.reportingCurrency
  // Every revenue is zero until the Workspace has a Reporting currency.
  const money = (amount: string) => (currency === null ? '-' : formatMoney(amount, currency))
  const count = (value: number | null) => (value === null ? '-' : formatNumber(value))

  return (
    <Stack flex={1}>
      <Stack gap={4}>
        <Text variant="description" size="sm" c="dimmed">
          {t(($) => $.analytics.campaigns.rule, { count: report.adWindowDays })}{' '}
          <AnchorLink to={settingsRoute.to} params={{ workspaceId }} size="sm">
            {t(($) => $.analytics.campaigns.changeWindow)}
          </AnchorLink>
        </Text>
        <Text variant="description" size="sm" c="dimmed">
          {t(($) => $.analytics.campaigns.days)}
        </Text>
        {!report.allVisitsRead && (
          <Text variant="description" size="sm" c="dimmed">
            {t(($) => $.analytics.campaigns.visitsNotAllRead)}
          </Text>
        )}
        <DeletedVisitorsNote upTo={report.visitorsDeletedUpTo} />
      </Stack>
      {report.overlappingCampaigns > 0 && (
        <Alert color="yellow" title={t(($) => $.analytics.campaigns.overlapTitle)}>
          {t(($) => $.analytics.campaigns.overlap, { count: report.overlappingCampaigns })}{' '}
          <AnchorLink to={adSpendRoute.to} params={{ workspaceId }} size="sm">
            {t(($) => $.analytics.campaigns.checkSpend)}
          </AnchorLink>
        </Alert>
      )}
      {currency !== null &&
        report.otherCurrencyOrders.map((other) => (
          <Alert key={other.currency} color="yellow">
            {t(($) => $.overview.revenue.otherCurrency, {
              count: other.orders,
              currency: other.currency,
              reportingCurrency: currency,
            })}
          </Alert>
        ))}
      {report.totalItems > 0 && <Total total={report.total} money={money} />}
      <PagedTable
        options={getSiteAnalyticsCampaignsQueryOptions(workspaceId, params)}
        onPageChange={(next) => void navigate({ search: withPage(next) })}
        loadErrorTitle={t(($) => $.analytics.campaigns.loadError)}
        collection={t(($) => $.analytics.campaigns.title)}
        showToolbarTitle={false}
        empty={{
          title: t(($) => $.analytics.campaigns.empty),
          description: t(($) => $.analytics.campaigns.emptyHint),
        }}
        rowClick="none"
        columns={[
          {
            id: 'campaign',
            accessorFn: (row) => row.campaignName ?? row.campaignId ?? row.kind,
            header: t(($) => $.analytics.campaigns.campaign),
            cell: ({ row: { original: row } }) => <Campaign row={row} />,
          },
          {
            id: 'spend',
            header: t(($) => $.analytics.campaigns.spend),
            meta: { align: 'end' },
            // A row of no campaign has nothing to spend on; a campaign's spend may be unknown.
            cell: ({ row: { original: row } }) =>
              row.spend.length === 0 && ofNoCampaign(row) ? '-' : <Spend spend={row.spend} />,
          },
          {
            accessorKey: 'impressions',
            header: t(($) => $.analytics.campaigns.impressions),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => count(row.impressions),
          },
          {
            accessorKey: 'clicks',
            header: t(($) => $.analytics.campaigns.clicks),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => count(row.clicks),
          },
          {
            accessorKey: 'newContacts',
            header: t(($) => $.analytics.campaigns.newContacts),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => formatNumber(row.newContacts),
          },
          {
            accessorKey: 'newBuyers',
            header: t(($) => $.analytics.campaigns.newBuyers),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => formatNumber(row.newBuyers),
          },
          {
            accessorKey: 'costOfNewBuyer',
            header: t(($) => $.analytics.campaigns.costOfNewBuyer),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) =>
              row.costOfNewBuyer === null ? '-' : money(row.costOfNewBuyer),
          },
          {
            accessorKey: 'orders',
            header: t(($) => $.analytics.campaigns.orders),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => formatNumber(row.orders),
          },
          {
            accessorKey: 'revenue',
            header: t(($) => $.analytics.campaigns.revenue),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) => money(row.revenue),
          },
          {
            accessorKey: 'returnOnAdSpend',
            header: t(($) => $.analytics.campaigns.returnOnAdSpend),
            meta: { align: 'end' },
            cell: ({ row: { original: row } }) =>
              row.returnOnAdSpend === null ? '-' : `${formatNumber(row.returnOnAdSpend)}×`,
          },
        ]}
      />
    </Stack>
  )
}

// Campaign names a row, with what a person should know of it: that no visit names the campaign, or
// that its spend may be there twice, and on which days, or that other campaigns have its name.
function Campaign({ row }: { row: SiteCampaignRow }) {
  const { t } = useTranslation()
  const { formatDay } = useFormat()
  const days = row.overlap?.days.map(({ from, to }) =>
    from === to ? formatDay(from) : `${formatDay(from)} – ${formatDay(to)}`,
  )
  const note = {
    campaign: null,
    spend_without_visits: {
      name: t(($) => $.analytics.campaigns.kinds.spend_without_visits),
      hint: t(($) => $.analytics.campaigns.kindHints.spend_without_visits),
    },
    visits_without_campaign: {
      name: t(($) => $.analytics.campaigns.kinds.visits_without_campaign),
      hint: t(($) => $.analytics.campaigns.kindHints.visits_without_campaign),
    },
    orders_without_source: {
      name: t(($) => $.analytics.campaigns.kinds.orders_without_source),
      hint: t(($) => $.analytics.campaigns.kindHints.orders_without_source),
    },
  }[row.kind]
  return (
    <Stack gap={0}>
      <Group gap="xs">
        <Text size="sm">
          {ofNoCampaign(row) ? note?.name : (row.campaignName ?? row.campaignId)}
        </Text>
        {row.kind === 'spend_without_visits' && <Badge color="yellow">{note?.name}</Badge>}
      </Group>
      {row.campaignId !== null && row.campaignName !== null && (
        <Text size="xs" c="dimmed">
          {t(($) => $.adSpend.campaignIdOf, { campaignId: row.campaignId })}
        </Text>
      )}
      {note && (
        <Text size="xs" c="dimmed">
          {note.hint}
        </Text>
      )}
      {row.nameShared && (
        <Text size="xs" c="dimmed">
          {t(($) => $.analytics.campaigns.nameShared)}
        </Text>
      )}
      {row.overlap && days && (
        <Text size="xs" c="dimmed">
          {t(($) => $.analytics.campaigns.overlapDays, {
            origins: row.overlap.origins
              .map((origin) => t(($) => $.adSpend.origins[origin]))
              .join(', '),
            days: days.join(', '),
          })}
        </Text>
      )}
    </Stack>
  )
}

// Spend is an amount for each currency, never added up, or that it is unknown, which is not zero.
function Spend({ spend }: { spend: SiteCampaignAmount[] }) {
  const { t } = useTranslation()
  const { formatMoney } = useFormat()
  if (spend.length === 0) {
    return t(($) => $.analytics.campaigns.unknown)
  }
  return (
    <Stack gap={0}>
      {spend.map(({ currency, amount }) => (
        <span key={currency}>{formatMoney(amount, currency)}</span>
      ))}
    </Stack>
  )
}

// Total is the rows of every page together. It has no return: the revenue of the visits without a
// campaign is no ad's.
function Total({
  total,
  money,
}: {
  total: SiteCampaignFigures
  money: (amount: string) => string
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const figures = [
    { label: t(($) => $.analytics.campaigns.spend), value: <Spend spend={total.spend} /> },
    {
      label: t(($) => $.analytics.campaigns.newContacts),
      value: formatNumber(total.newContacts),
    },
    { label: t(($) => $.analytics.campaigns.newBuyers), value: formatNumber(total.newBuyers) },
    { label: t(($) => $.analytics.campaigns.orders), value: formatNumber(total.orders) },
    { label: t(($) => $.analytics.campaigns.revenue), value: money(total.revenue) },
  ]
  return (
    <Group
      component="section"
      gap="xl"
      align="flex-start"
      aria-label={t(($) => $.analytics.campaigns.total)}
    >
      {figures.map(({ label, value }) => (
        <Stat key={label} size="xs">
          <Stat.Label>{label}</Stat.Label>
          <Stat.Value component="div">{value}</Stat.Value>
        </Stat>
      ))}
    </Group>
  )
}
