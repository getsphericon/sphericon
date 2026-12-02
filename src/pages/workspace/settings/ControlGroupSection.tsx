import { Button, Group, Modal, NumberInput, Stack, Table, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { TableRefresh } from '../../../components/TableRefresh.tsx'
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
import { useSchemaForm } from '../../../resources/schemaForm.ts'
import { boundsOf } from '../../../utils/bounds.ts'
import { minutesUntil } from '../../../utils/datetime.ts'
import { can } from '../../../utils/permissions.ts'

const shareBounds = boundsOf(zControlGroupShare)

// The console advises a period of at least 30 days before the group is drawn again (ADR 0163).
const advisedPeriodMinutes = 30 * 24 * 60

// The form of the share a period holds back, in a modal: the share to turn the group on with, or a
// new share, which starts a new period (description says so). The contract's bounds judge it.
function ShareForm({
  share,
  description,
  submitLabel,
  pending,
  onSubmit,
  onCancel,
}: {
  share: number
  description: string
  submitLabel: string
  pending: boolean
  onSubmit: (share: number) => void
  onCancel: () => void
}) {
  const { t } = useTranslation()
  const schema = z.object({
    share: z
      .union([z.number(), z.literal('')])
      .refine((value) => zControlGroupShare.safeParse(value).success, {
        error: t(($) => $.settings.controlGroup.shareInvalid, shareBounds),
      })
      .transform(Number),
  })
  const form = useSchemaForm(schema, { share })
  return (
    <form onSubmit={form.onSubmit((values) => onSubmit(values.share))}>
      <Stack>
        <Text size="sm" c="dimmed">
          {description}
        </Text>
        <NumberInput
          label={t(($) => $.settings.controlGroup.shareLabel)}
          description={t(($) => $.settings.controlGroup.shareDescription, shareBounds)}
          withAsterisk
          data-autofocus
          suffix="%"
          allowDecimal={false}
          allowNegative={false}
          min={shareBounds.min}
          max={shareBounds.max}
          clampBehavior="none"
          {...form.getInputProps('share')}
        />
        <Group justify="flex-end">
          <Button variant="default" onClick={onCancel}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={pending}>
            {submitLabel}
          </Button>
        </Group>
      </Stack>
    </form>
  )
}

// GroupStatus says whether the group is on, and since when with which share.
function GroupStatus({ group }: { group: SiteControlGroupResource }) {
  const { t } = useTranslation()
  const f = useFormat()
  return (
    <Text size="sm">
      {group.startedAt === null
        ? t(($) => $.settings.controlGroup.off)
        : t(($) => $.settings.controlGroup.onSince, {
            share: group.share,
            start: f.formatDate(group.startedAt),
          })}
    </Text>
  )
}

// What an Owner or Admin does with the group: turn it on with a share, change the share, reset it or
// turn it off. A new share and a reset start a new period, and turning it off ends the period, so
// each asks first; one before 30 days says the period is short.
function ControlGroupSettings({
  workspace,
  group,
}: {
  workspace: SiteWorkspaceResource
  group: SiteControlGroupResource
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const [opened, { open, close }] = useDisclosure(false)
  const mutation = useResourceMutation({
    mutation: siteWorkspacesUpdateControlGroupMutation(),
    successMessage: t(($) => $.settings.controlGroup.saved),
    errorTitle: t(($) => $.settings.controlGroup.errorTitle),
    forbiddenMessage: t(($) => $.settings.controlGroup.forbidden),
    rereadOnError: true,
    onDone: close,
  })
  const change = (body: Omit<SiteUpdateControlGroupInput, 'revision'>) =>
    mutation.mutate({
      path: { workspaceId: workspace.id },
      body: { revision: group.revision, ...body },
    })
  const short = group.startedAt !== null && -minutesUntil(group.startedAt) < advisedPeriodMinutes
  const newPeriod = short
    ? t(($) => $.settings.controlGroup.newPeriodShort)
    : t(($) => $.settings.controlGroup.newPeriod)

  return (
    <Stack gap="sm">
      <GroupStatus group={group} />
      <Group>
        <Button variant="light" onClick={open}>
          {group.enabled
            ? t(($) => $.settings.controlGroup.changeShare)
            : t(($) => $.settings.controlGroup.turnOn)}
        </Button>
        {group.enabled ? (
          <>
            <Button
              variant="default"
              loading={mutation.isPending}
              onClick={() =>
                confirm({
                  title: t(($) => $.settings.controlGroup.resetConfirmTitle),
                  description: newPeriod,
                  confirmLabel: t(($) => $.settings.controlGroup.reset),
                  onConfirm: () => change({ reset: true }),
                })
              }
            >
              {t(($) => $.settings.controlGroup.reset)}
            </Button>
            <Button
              variant="subtle"
              color="red"
              loading={mutation.isPending}
              onClick={() =>
                confirm({
                  title: t(($) => $.settings.controlGroup.turnOffConfirmTitle),
                  description: t(($) => $.settings.controlGroup.turnOffDescription),
                  confirmLabel: t(($) => $.settings.controlGroup.turnOff),
                  onConfirm: () => change({ enabled: false }),
                })
              }
            >
              {t(($) => $.settings.controlGroup.turnOff)}
            </Button>
          </>
        ) : null}
      </Group>
      <Modal
        opened={opened}
        onClose={close}
        title={
          group.enabled
            ? t(($) => $.settings.controlGroup.shareConfirmTitle)
            : t(($) => $.settings.controlGroup.turnOnTitle)
        }
      >
        <ShareForm
          share={group.share}
          description={
            group.enabled ? newPeriod : t(($) => $.settings.controlGroup.turnOnDescription)
          }
          submitLabel={
            group.enabled
              ? t(($) => $.settings.controlGroup.changeShare)
              : t(($) => $.settings.controlGroup.turnOn)
          }
          pending={mutation.isPending}
          onSubmit={(share) => change(group.enabled ? { share } : { enabled: true, share })}
          onCancel={close}
        />
      </Modal>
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
  // The report does not depend on the group's settings, so both are read at once.
  const [{ data: group }, { data: report }] = useSuspenseQueries({
    queries: [
      siteWorkspacesGetControlGroupOptions({ path }),
      siteWorkspacesGetControlGroupReportOptions({ path }),
    ],
  })
  return (
    <Stack gap="lg">
      {can(workspace, 'revenue:configure') ? (
        <ControlGroupSettings workspace={workspace} group={group} />
      ) : (
        <GroupStatus group={group} />
      )}
      <TableRefresh queryKey={siteWorkspacesGetControlGroupReportOptions({ path }).queryKey} />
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
