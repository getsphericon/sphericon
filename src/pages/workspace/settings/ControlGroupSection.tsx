import { Button, Group, NumberInput, Stack, Switch, Table, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteWorkspacesGetControlGroupOptions,
  siteWorkspacesGetControlGroupReportOptions,
  siteWorkspacesUpdateControlGroupMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ControlGroupComparison,
  ControlGroupPeriodReport,
  SiteControlGroupResource,
  SiteUpdateControlGroupInput,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { zControlGroupShare } from '../../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { boundsOf } from '../../../utils/bounds.ts'
import { minutesUntil } from '../../../utils/datetime.ts'
import { can } from '../../../utils/permissions.ts'

const shareBounds = boundsOf(zControlGroupShare)

// The console advises a period of at least 30 days before the group is drawn again (ADR 0163).
const advisedPeriodMinutes = 30 * 24 * 60

// The switch, the share and the reset, for an Owner or Admin. A new share and a reset each start a
// new period, so both ask first, and a reset before 30 days says the period is short.
function ControlGroupSettings({
  workspace,
  group,
}: {
  workspace: SiteWorkspaceResource
  group: SiteControlGroupResource
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const [share, setShare] = useState<number>(group.share)
  const mutation = useResourceMutation({
    mutation: siteWorkspacesUpdateControlGroupMutation(),
    successMessage: t(($) => $.settings.controlGroup.saved),
    errorTitle: t(($) => $.settings.controlGroup.errorTitle),
    forbiddenMessage: t(($) => $.settings.controlGroup.forbidden),
    rereadOnError: true,
  })
  const change = (body: Omit<SiteUpdateControlGroupInput, 'revision'>) =>
    mutation.mutate({
      path: { workspaceId: workspace.id },
      body: { revision: group.revision, ...body },
    })
  const short = group.startedAt !== null && -minutesUntil(group.startedAt) < advisedPeriodMinutes
  const newPeriodDescription = short
    ? t(($) => $.settings.controlGroup.newPeriodShort)
    : t(($) => $.settings.controlGroup.newPeriod)

  return (
    <Stack gap="sm">
      <Switch
        label={t(($) => $.settings.controlGroup.switchLabel)}
        checked={group.enabled}
        disabled={mutation.isPending}
        onChange={(event) => change({ enabled: event.currentTarget.checked, share })}
      />
      <Group align="flex-end" gap="sm">
        <NumberInput
          label={t(($) => $.settings.controlGroup.shareLabel)}
          description={t(($) => $.settings.controlGroup.shareDescription)}
          min={shareBounds.min}
          max={shareBounds.max}
          suffix="%"
          allowDecimal={false}
          value={share}
          onChange={(value) => setShare(typeof value === 'number' ? value : group.share)}
          w={200}
        />
        <Button
          variant="default"
          disabled={mutation.isPending || share === group.share}
          onClick={() =>
            group.enabled
              ? confirm({
                  title: t(($) => $.settings.controlGroup.shareConfirmTitle),
                  description: newPeriodDescription,
                  confirmLabel: t(($) => $.settings.controlGroup.changeShare),
                  onConfirm: () => change({ share }),
                })
              : change({ share })
          }
        >
          {t(($) => $.settings.controlGroup.changeShare)}
        </Button>
      </Group>
      {group.enabled ? (
        <Group>
          <Button
            variant="default"
            disabled={mutation.isPending}
            onClick={() =>
              confirm({
                title: t(($) => $.settings.controlGroup.resetConfirmTitle),
                description: newPeriodDescription,
                confirmLabel: t(($) => $.settings.controlGroup.reset),
                onConfirm: () => change({ reset: true }),
              })
            }
          >
            {t(($) => $.settings.controlGroup.reset)}
          </Button>
        </Group>
      ) : null}
    </Stack>
  )
}

// A figure for the Control group and the rest, and the difference with its 95% interval.
function ComparisonCells({
  value,
  format,
}: {
  value: ControlGroupComparison
  format: (n: number) => string
}) {
  const { t } = useTranslation()
  const interval =
    value.lower === null || value.upper === null
      ? '–'
      : t(($) => $.settings.controlGroup.interval, {
          lower: format(value.lower),
          upper: format(value.upper),
        })
  return (
    <>
      <Table.Td>{format(value.controlGroup)}</Table.Td>
      <Table.Td>{format(value.rest)}</Table.Td>
      <Table.Td>
        {format(value.difference)}
        <Text size="xs" c="dimmed">
          {interval}
        </Text>
      </Table.Td>
    </>
  )
}

// One period of the report: its dates and share, then each figure in a row.
function PeriodReport({ period }: { period: ControlGroupPeriodReport }) {
  const { t } = useTranslation()
  const f = useFormat()
  const money = (n: number) =>
    period.reportingCurrency === null ? '–' : f.formatMoney(n, period.reportingCurrency)
  const number = (n: number) => f.formatNumber(Math.round(n * 1000) / 1000)
  const title =
    period.endedAt === null
      ? t(($) => $.settings.controlGroup.periodRunning, {
          start: f.formatDate(period.startedAt),
          share: period.share,
        })
      : t(($) => $.settings.controlGroup.periodEnded, {
          start: f.formatDate(period.startedAt),
          end: f.formatDate(period.endedAt),
          share: period.share,
        })
  return (
    <Stack gap="xs">
      <Text fw={600}>{title}</Text>
      <Table.ScrollContainer minWidth={480}>
        <Table>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>{t(($) => $.settings.controlGroup.figure)}</Table.Th>
              <Table.Th>{t(($) => $.settings.controlGroup.controlGroup)}</Table.Th>
              <Table.Th>{t(($) => $.settings.controlGroup.rest)}</Table.Th>
              <Table.Th>{t(($) => $.settings.controlGroup.difference)}</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            <Table.Tr>
              <Table.Td>{t(($) => $.settings.controlGroup.contacts)}</Table.Td>
              <Table.Td>{f.formatNumber(period.controlGroupContacts)}</Table.Td>
              <Table.Td>{f.formatNumber(period.restContacts)}</Table.Td>
              <Table.Td>{'–'}</Table.Td>
            </Table.Tr>
            <Table.Tr>
              <Table.Td>{t(($) => $.settings.controlGroup.revenuePerContact)}</Table.Td>
              <ComparisonCells value={period.revenuePerContact} format={money} />
            </Table.Tr>
            <Table.Tr>
              <Table.Td>{t(($) => $.settings.controlGroup.orderingShare)}</Table.Td>
              <ComparisonCells value={period.orderingShare} format={f.formatPercent} />
            </Table.Tr>
            <Table.Tr>
              <Table.Td>{t(($) => $.settings.controlGroup.ordersPerContact)}</Table.Td>
              <ComparisonCells value={period.ordersPerContact} format={number} />
            </Table.Tr>
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>
    </Stack>
  )
}

// The group's settings and its report: every member reads them, an Owner or Admin changes them.
function ControlGroup({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const path = { workspaceId: workspace.id }
  const { data: group } = useSuspenseQuery(siteWorkspacesGetControlGroupOptions({ path }))
  const { data: report } = useSuspenseQuery(siteWorkspacesGetControlGroupReportOptions({ path }))
  return (
    <Stack gap="lg">
      {can(workspace, 'revenue:configure') ? (
        <ControlGroupSettings
          // A new read of the group starts the share over from what is stored.
          key={`${group.revision}`}
          workspace={workspace}
          group={group}
        />
      ) : (
        <Text size="sm">
          {group.enabled
            ? t(($) => $.settings.controlGroup.on, { share: group.share })
            : t(($) => $.settings.controlGroup.off)}
        </Text>
      )}
      {report.periods.length === 0 ? (
        <Text size="sm" c="dimmed">
          {t(($) => $.settings.controlGroup.noPeriods)}
        </Text>
      ) : (
        report.periods.map((period) => <PeriodReport key={period.startedAt} period={period} />)
      )}
    </Stack>
  )
}

// ControlGroupSection holds the Workspace's Control group (ADR 0163): a share of its Contacts that
// receives no marketing, and the report that compares their Orders with everyone else's per period.
export function ControlGroupSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={4}>{t(($) => $.settings.controlGroup.title)}</Title>
      <Text size="sm" c="dimmed">
        {t(($) => $.settings.controlGroup.description)}
      </Text>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.controlGroup.loadError)}
      >
        <ControlGroup workspace={workspace} />
      </QueryBoundary>
    </Stack>
  )
}
