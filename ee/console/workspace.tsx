import { Badge, Card, Group, Stack, Tabs, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '#core/components/PageHeader.tsx'
import { QueryBoundary } from '#core/components/QueryBoundary.tsx'
import { AnchorLink } from '#core/components/RouterLink.tsx'
import { BlockSkeleton } from '#core/components/Skeletons.tsx'
import { formatDateTime, formatPercent } from '#core/console/format.ts'
import { useStaffAccess } from '#core/console/useStaffAccess.ts'
import { StaffPermission } from '#core/generated/staff-orval/models.ts'
import { isOneOf } from '#core/utils/oneOf.ts'

import { AuditLogCard } from './AuditLogCard.tsx'
import { DeliverabilityCard } from './deliverability.tsx'
import type { StaffAbuse, StaffSuspension } from './generated/staffee-orval/models.ts'
import { getStaffWorkspacesGetSuspenseQueryOptions } from './generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import { HoldsCard } from './HoldsCard.tsx'
import {
  Route as consoleWorkspaceRoute,
  TABS,
} from './routes/console/_authed/_enterprise/workspaces.$workspaceId.tsx'
import { Route as consoleWorkspacesRoute } from './routes/console/_authed/_enterprise/workspaces.index.tsx'
import { ExemptionAction, SuspensionActions } from './SuspensionActions.tsx'
import { WorkspaceSendCapCard } from './WorkspaceSendCapCard.tsx'
import { SuspensionStatus, WorkspaceState } from './WorkspaceState.tsx'

function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Group gap="xs" wrap="nowrap" align="baseline">
      <Text size="sm" c="dimmed" w={110} flex="none">
        {label}
      </Text>
      <Text size="sm">{children}</Text>
    </Group>
  )
}

function SuspensionCard({
  workspaceId,
  name,
  suspension,
}: {
  workspaceId: string
  name: string
  suspension: StaffSuspension | null | undefined
}) {
  const { t } = useTranslation('edition')

  return (
    <Card withBorder>
      <PageHeader
        order={2}
        title={t(($) => $.workspace.suspensionTitle)}
        rightSection={<SuspensionStatus suspended={Boolean(suspension)} />}
      />
      {suspension ? (
        <Stack gap="xs">
          <Field label={t(($) => $.workspace.suspendedAt)}>{formatDateTime(suspension.at)}</Field>
          <Field label={t(($) => $.workspace.suspendedBy)}>
            {suspension.actor.kind === 'staff' && suspension.actor.id
              ? t(($) => $.workspace.actorStaff, { id: suspension.actor.id })
              : t(($) => $.workspace.actors[suspension.actor.kind])}
          </Field>
          <Field label={t(($) => $.workspace.reason)}>
            {suspension.reason || t(($) => $.workspace.noReason)}
          </Field>
        </Stack>
      ) : (
        <Text size="sm" c="dimmed">
          {t(($) => $.workspace.notSuspended)}
        </Text>
      )}
      <SuspensionActions workspaceId={workspaceId} name={name} suspended={Boolean(suspension)} />
    </Card>
  )
}

// The Workspace's standing with the abuse detector (ADR 0026): whether it is exempt, the
// warning it is in right now (computed live), and when the owners were last told.
function AbuseCard({
  workspaceId,
  name,
  abuse,
}: {
  workspaceId: string
  name: string
  abuse: StaffAbuse
}) {
  const { t } = useTranslation('edition')
  const when = (at: string | null | undefined) =>
    at ? formatDateTime(at) : t(($) => $.workspace.abuse.never)
  const warning = abuse.warning

  return (
    <Card withBorder>
      <PageHeader
        order={2}
        title={t(($) => $.workspace.abuse.title)}
        rightSection={
          abuse.exempt ? (
            <Badge color="grape" variant="light">
              {t(($) => $.workspace.abuse.exempt)}
            </Badge>
          ) : (
            <Badge color="gray" variant="light">
              {t(($) => $.workspace.abuse.policed)}
            </Badge>
          )
        }
      />
      <Stack gap="xs">
        <Field label={t(($) => $.workspace.abuse.warning)}>
          {warning
            ? t(($) => $.workspace.abuse.warningDetail, {
                metric: t(($) => $.workspace.abuse.metrics[warning.metric]),
                rate: formatPercent(warning.rate),
                events: warning.count,
                total: warning.total,
                domain: warning.domain,
              })
            : t(($) => $.workspace.abuse.noWarning)}
        </Field>
        <Field label={t(($) => $.workspace.abuse.clearedAt)}>{when(abuse.clearedAt)}</Field>
        <Field label={t(($) => $.workspace.abuse.warningNotifiedAt)}>
          {when(abuse.warningNotifiedAt)}
        </Field>
        <Field label={t(($) => $.workspace.abuse.freezeNotifiedAt)}>
          {when(abuse.freezeNotifiedAt)}
        </Field>
      </Stack>
      <ExemptionAction workspaceId={workspaceId} name={name} exempt={abuse.exempt} />
    </Card>
  )
}

function WorkspaceTabs({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation('edition')
  const can = useStaffAccess()
  const options = getStaffWorkspacesGetSuspenseQueryOptions(workspaceId)
  const workspace = useSuspenseQuery(options).data
  const canReadAuditLog = can(StaffPermission.workspace_audit_logread)
  const navigate = useNavigate()
  const { tab } = consoleWorkspaceRoute.useSearch()

  return (
    <>
      <PageHeader
        title={workspace.name}
        rightSection={<WorkspaceState record={workspace} />}
        trail={<AnchorLink to={consoleWorkspacesRoute.to}>{t(($) => $.nav.workspaces)}</AnchorLink>}
      />
      {/* Mount the Audit log when its tab opens to defer its separate request. */}
      <Tabs
        key={workspace.id}
        value={tab}
        // A new tab leaves the audit log's page and filter out of the search.
        onChange={(next) => {
          if (isOneOf(TABS, next)) {
            void navigate({ to: '.', search: { tab: next }, replace: true })
          }
        }}
        keepMounted={false}
      >
        <Tabs.List aria-label={workspace.name}>
          <Tabs.Tab value="overview">{t(($) => $.workspace.tabs.overview)}</Tabs.Tab>
          <Tabs.Tab value="sending">{t(($) => $.workspace.tabs.sending)}</Tabs.Tab>
          <Tabs.Tab value="abuse">{t(($) => $.workspace.tabs.abuse)}</Tabs.Tab>
          {canReadAuditLog && (
            <Tabs.Tab value="audit">{t(($) => $.workspace.auditLog.title)}</Tabs.Tab>
          )}
        </Tabs.List>

        <Tabs.Panel value="overview" pt="md">
          <Stack>
            <Card withBorder>
              <Title order={2} mb="sm">
                {t(($) => $.workspace.detailsTitle)}
              </Title>
              <Stack gap="xs">
                <Field label={t(($) => $.workspace.id)}>{workspace.id}</Field>
                <Field label={t(($) => $.workspaces.createdAt)}>
                  {formatDateTime(workspace.createdAt)}
                </Field>
              </Stack>
            </Card>
            <SuspensionCard
              workspaceId={workspace.id}
              name={workspace.name}
              suspension={workspace.suspension}
            />
          </Stack>
        </Tabs.Panel>
        <Tabs.Panel value="sending" pt="md">
          <Stack>
            {workspace.sendCap ? (
              <WorkspaceSendCapCard
                workspaceId={workspace.id}
                sendCap={workspace.sendCap}
                readOnly={!can(StaffPermission.workspace_send_capswrite)}
              />
            ) : null}
            <DeliverabilityCard deliverability={workspace.deliverability} />
          </Stack>
        </Tabs.Panel>
        <Tabs.Panel value="abuse" pt="md">
          <Stack>
            <AbuseCard workspaceId={workspace.id} name={workspace.name} abuse={workspace.abuse} />
            <HoldsCard
              workspaceId={workspace.id}
              canManage={can(StaffPermission.workspace_holdswrite)}
              holds={workspace.holds}
              refreshQueryKey={options.queryKey}
            />
          </Stack>
        </Tabs.Panel>
        {canReadAuditLog && (
          <Tabs.Panel value="audit" pt="md">
            <AuditLogCard workspaceId={workspace.id} />
          </Tabs.Panel>
        )}
      </Tabs>
    </>
  )
}

export function ConsoleWorkspacePage() {
  const { t } = useTranslation('edition')
  const { workspaceId } = consoleWorkspaceRoute.useParams()

  return (
    <Stack>
      <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.workspace.loadError)}>
        <WorkspaceTabs workspaceId={workspaceId} />
      </QueryBoundary>
    </Stack>
  )
}
