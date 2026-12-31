import { Button, Group, Modal, Select, Stack, Table, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQueries } from '@tanstack/react-query'
import { round } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { TableRefresh } from '../../../components/TableRefresh.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { ControlGroupShare as zControlGroupShare } from '../../../generated/site-orval/forms.ts'
import type {
  ControlGroupComparison,
  ControlGroupPeriodReport,
  SiteControlGroupResource,
  SiteUpdateControlGroupInput,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetControlGroupSuspenseQueryOptions,
  getSiteWorkspacesGetControlGroupReportSuspenseQueryOptions,
  useSiteWorkspacesUpdateControlGroup,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as controlGroupRoute } from '../../../routes/workspaces/$workspaceId/analytics/control-group.tsx'
import { boundsOf } from '../../../utils/bounds.ts'
import { minutesUntil } from '../../../utils/datetime.ts'
import { can } from '../../../utils/permissions.ts'
import { SettingsFrame } from '../settings/SettingsFrame.tsx'

const shareBounds = boundsOf(zControlGroupShare)

// The frontend advises a period of at least 30 days before the group is drawn again (ADR 0163).
const advisedPeriodMinutes = 30 * 24 * 60

// What a new period asks first; one before 30 days says the period is short.
function useNewPeriodWarning(group: SiteControlGroupResource) {
  const { t } = useTranslation()
  const short = group.startedAt !== null && -minutesUntil(group.startedAt) < advisedPeriodMinutes
  return short
    ? t(($) => $.settings.controlGroup.newPeriodShort)
    : t(($) => $.settings.controlGroup.newPeriod)
}

// The form of the share a period holds back, in a modal: the share to turn the group on with, or a
// new share, which starts a new period (the text above the input says so). The contract's bounds judge it, with
// one message for each way a share can miss them, a blank input included.
function ShareForm({
  workspaceId,
  group,
  onDone,
}: {
  workspaceId: string
  group: SiteControlGroupResource
  onDone: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const newPeriod = useNewPeriodWarning(group)
  const boundsError = t(($) => $.settings.controlGroup.shareInvalid, shareBounds)
  const schema = z.object({
    share: z
      .int({ error: boundsError })
      .gte(shareBounds.min, { error: boundsError })
      .lte(shareBounds.max, { error: boundsError }),
  })
  const form = useAppForm({
    defaultValues: { share: group.share },
    validators: {
      onDynamic: schema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value.share)),
    },
  })
  const mutation = useSiteWorkspacesUpdateControlGroup({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.controlGroup.saved))
        return onDone()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.controlGroup.errorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  // It names no revision: the last write wins (ADR 0205).
  async function save(share: number) {
    await mutation.mutateAsync({
      workspaceId,
      data: group.enabled ? { share } : { enabled: true, share },
    })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <Text variant="description" size="sm" c="dimmed">
          {group.enabled ? newPeriod : t(($) => $.settings.controlGroup.turnOnDescription)}
        </Text>
        <form.AppField name="share">
          {(field) => (
            <field.NumberField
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
            />
          )}
        </form.AppField>
        <FormActions
          submitLabel={
            group.enabled
              ? t(($) => $.settings.controlGroup.changeShare)
              : t(($) => $.settings.controlGroup.turnOn)
          }
          loading={mutation.isPending}
          onCancel={onDone}
        />
      </Stack>
    </SaveForm>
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
// each asks first.
function ControlGroupSettings({
  workspace,
  group,
}: {
  workspace: SiteWorkspaceResource
  group: SiteControlGroupResource
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const [opened, { open, close }] = useDisclosure(false)
  const mutation = useSiteWorkspacesUpdateControlGroup({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.controlGroup.saved)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.controlGroup.errorTitle),
        ),
    },
  })
  const change = (body: SiteUpdateControlGroupInput) =>
    mutation.mutate({ workspaceId: workspace.id, data: body })
  const newPeriod = useNewPeriodWarning(group)

  return (
    <Stack gap="sm">
      <GroupStatus group={group} />
      <Group>
        <Button variant="default" onClick={open}>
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
              variant="default"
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
        <ShareForm workspaceId={workspace.id} group={group} onDone={close} />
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
      ? '-'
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
    period.reportingCurrency === null ? '-' : f.formatMoney(n, period.reportingCurrency)
  const number = (n: number) => f.formatNumber(round(n, 3))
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
      <Group justify="space-between">
        <Text variant="strong">{title}</Text>
      </Group>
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
              <Table.Td>{'-'}</Table.Td>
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
            {period.results.map((result) => (
              <Table.Tr key={result.resultId}>
                <Table.Td>{result.name}</Table.Td>
                <ComparisonCells value={result.contactShare} format={f.formatPercent} />
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>
    </Stack>
  )
}

// The group's settings and its report: every member reads them, an Owner or Admin changes them.
function ControlGroup({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const reportOptions = getSiteWorkspacesGetControlGroupReportSuspenseQueryOptions(workspace.id)
  // The report does not depend on the group's settings, so both are read at once.
  const [{ data: group }, { data: report }] = useSuspenseQueries({
    queries: [getSiteWorkspacesGetControlGroupSuspenseQueryOptions(workspace.id), reportOptions],
  })
  const [startedAt, setStartedAt] = useState<string | null>(null)
  const { formatDate } = useFormat()
  const periods = report.periods.filter((period) => !startedAt || period.startedAt === startedAt)
  return (
    <Stack gap="lg">
      {can(workspace, 'revenue:configure') ? (
        <ControlGroupSettings workspace={workspace} group={group} />
      ) : (
        <GroupStatus group={group} />
      )}
      <Group>
        <Select
          size="xs"
          clearable
          aria-label={t(($) => $.settings.controlGroup.filterPeriod)}
          placeholder={t(($) => $.settings.controlGroup.filterPeriod)}
          value={startedAt}
          onChange={setStartedAt}
          data={report.periods.map((period) => ({
            value: period.startedAt,
            label: formatDate(period.startedAt),
          }))}
        />
        <TableRefresh queryKey={reportOptions.queryKey} />
      </Group>
      {periods.length === 0 ? (
        <Group>
          <Text size="sm" c="dimmed">
            {t(($) => $.settings.controlGroup.noPeriods)}
          </Text>
        </Group>
      ) : (
        periods.map((period) => <PeriodReport key={period.startedAt} period={period} />)
      )}
    </Stack>
  )
}

// ControlGroupPage is the Workspace's Control group (ADR 0163): a share of its Contacts that
// receives no marketing, and the report that compares their Orders and Results with everyone else's
// per period.
export function ControlGroupPage() {
  const { t } = useTranslation()
  const { workspaceId } = controlGroupRoute.useParams()
  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.controlGroup.title)}>
      {(workspace) => (
        <>
          <Text variant="description" size="sm" c="dimmed">
            {t(($) => $.settings.controlGroup.description)}
          </Text>
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.settings.controlGroup.loadError)}
          >
            <ControlGroup workspace={workspace} />
          </QueryBoundary>
        </>
      )}
    </SettingsFrame>
  )
}
