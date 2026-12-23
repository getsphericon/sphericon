import { Badge, Card, Group, Stack, Tabs, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { AnchorLink } from '../components/RouterLink.tsx'
import { BlockSkeleton } from '../components/Skeletons.tsx'
import { StatusIndicator } from '../components/StatusIndicator.tsx'
import { StatusLine } from '../components/StatusLine.tsx'
import { StaffPermission } from '../generated/staff-orval/models.ts'
import type { StaffAbuse, StaffSuspension } from '../generated/staffee-orval/models.ts'
import { getStaffWorkspacesGetSuspenseQueryOptions } from '../generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import {
  Route as consoleWorkspaceRoute,
  TABS,
} from '../routes/console/_authed/_enterprise/workspaces.$workspaceId.tsx'
import { Route as consoleWorkspacesRoute } from '../routes/console/_authed/_enterprise/workspaces.index.tsx'
import { AuditLogCard } from './AuditLogCard.tsx'
import { DeliverabilityCard } from './deliverability.tsx'
import { formatDateTime, formatPercent } from './format.ts'
import { HoldsCard } from './HoldsCard.tsx'
import { ExemptionAction, SuspensionActions } from './SuspensionActions.tsx'
import { useStaffAccess } from './useStaffAccess.ts'
import { WorkspaceSendCapCard } from './WorkspaceSendCapCard.tsx'
import { WorkspaceState } from './WorkspaceState.tsx'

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
  suspension,
}: {
  workspaceId: string
  suspension: StaffSuspension | null | undefined
}) {
  const { t } = useTranslation()

  return (
    <Card withBorder>
      <PageHeader
        order={2}
        title={t(($) => $.console.workspace.suspensionTitle)}
        rightSection={
          suspension ? (
            <StatusIndicator type="error">
              {t(($) => $.console.workspaces.suspended)}
            </StatusIndicator>
          ) : (
            <StatusIndicator type="success">
              {t(($) => $.console.workspaces.active)}
            </StatusIndicator>
          )
        }
      />
      {suspension ? (
        <Stack gap="xs">
          <Field label={t(($) => $.console.workspace.suspendedAt)}>
            {formatDateTime(suspension.at)}
          </Field>
          <Field label={t(($) => $.console.workspace.suspendedBy)}>
            {suspension.actor.kind === 'staff' && suspension.actor.id
              ? t(($) => $.console.workspace.actorStaff, { id: suspension.actor.id })
              : t(($) => $.console.workspace.actors[suspension.actor.kind])}
          </Field>
          <Field label={t(($) => $.console.workspace.reason)}>
            {suspension.reason || t(($) => $.console.workspace.noReason)}
          </Field>
        </Stack>
      ) : (
        <Text size="sm" c="dimmed">
          {t(($) => $.console.workspace.notSuspended)}
        </Text>
      )}
      <SuspensionActions workspaceId={workspaceId} suspended={Boolean(suspension)} />
    </Card>
  )
}

// The Workspace's standing with the abuse detector (ADR 0026): whether it is exempt, the
// warning it is in right now (computed live), and when the owners were last told.
function AbuseCard({ workspaceId, abuse }: { workspaceId: string; abuse: StaffAbuse }) {
  const { t } = useTranslation()
  const never = t(($) => $.console.workspace.abuse.never)
  const warning = abuse.warning

  return (
    <Card withBorder>
      <PageHeader
        order={2}
        title={t(($) => $.console.workspace.abuse.title)}
        rightSection={
          abuse.exempt ? (
            <Badge color="grape" variant="light">
              {t(($) => $.console.workspace.abuse.exempt)}
            </Badge>
          ) : (
            <Badge color="gray" variant="light">
              {t(($) => $.console.workspace.abuse.policed)}
            </Badge>
          )
        }
      />
      <Stack gap="xs">
        <Field label={t(($) => $.console.workspace.abuse.warning)}>
          {warning
            ? t(($) => $.console.workspace.abuse.warningDetail, {
                metric: t(($) => $.console.workspace.abuse.metrics[warning.metric]),
                rate: formatPercent(warning.rate),
                events: warning.count,
                total: warning.total,
                domain: warning.domain,
              })
            : t(($) => $.console.workspace.abuse.noWarning)}
        </Field>
        <Field label={t(($) => $.console.workspace.abuse.clearedAt)}>
          {abuse.clearedAt ? formatDateTime(abuse.clearedAt) : never}
        </Field>
        <Field label={t(($) => $.console.workspace.abuse.warningNotifiedAt)}>
          {abuse.warningNotifiedAt ? formatDateTime(abuse.warningNotifiedAt) : never}
        </Field>
        <Field label={t(($) => $.console.workspace.abuse.freezeNotifiedAt)}>
          {abuse.freezeNotifiedAt ? formatDateTime(abuse.freezeNotifiedAt) : never}
        </Field>
      </Stack>
      <ExemptionAction workspaceId={workspaceId} exempt={abuse.exempt} />
    </Card>
  )
}

function WorkspaceTabs({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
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
        trail={
          <AnchorLink to={consoleWorkspacesRoute.to}>
            {t(($) => $.console.nav.workspaces)}
          </AnchorLink>
        }
      />
      {/* Its state and when it was made, on the line under the header (docs/standards/ui.md,
          "Page header"). */}
      <StatusLine status={<WorkspaceState record={workspace} />}>
        <Text size="sm">
          {t(($) => $.console.workspaces.createdAt)} {formatDateTime(workspace.createdAt)}
        </Text>
      </StatusLine>
      {/* Mount the Audit log when its tab opens to defer its separate request. */}
      <Tabs
        key={workspace.id}
        value={tab}
        // A new tab leaves the audit log's page and filter out of the search.
        onChange={(next) => {
          const picked = TABS.find((candidate) => candidate === next)
          if (picked) {
            void navigate({ to: '.', search: { tab: picked }, replace: true })
          }
        }}
        keepMounted={false}
      >
        <Tabs.List aria-label={workspace.name}>
          <Tabs.Tab value="overview">{t(($) => $.console.workspace.tabs.overview)}</Tabs.Tab>
          <Tabs.Tab value="sending">{t(($) => $.console.workspace.tabs.sending)}</Tabs.Tab>
          <Tabs.Tab value="abuse">{t(($) => $.console.workspace.tabs.abuse)}</Tabs.Tab>
          {canReadAuditLog && (
            <Tabs.Tab value="audit">{t(($) => $.console.workspace.auditLog.title)}</Tabs.Tab>
          )}
        </Tabs.List>

        <Tabs.Panel value="overview" pt="md">
          <Stack>
            <Card withBorder>
              <Title order={2} mb="sm">
                {t(($) => $.console.workspace.detailsTitle)}
              </Title>
              <Stack gap="xs">
                <Field label={t(($) => $.console.workspace.id)}>{workspace.id}</Field>
                <Field label={t(($) => $.console.workspaces.createdAt)}>
                  {formatDateTime(workspace.createdAt)}
                </Field>
              </Stack>
            </Card>
            <SuspensionCard workspaceId={workspace.id} suspension={workspace.suspension} />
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
            <AbuseCard workspaceId={workspace.id} abuse={workspace.abuse} />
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
  const { t } = useTranslation()
  const { workspaceId } = consoleWorkspaceRoute.useParams()

  return (
    <Stack>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.console.workspace.loadError)}
      >
        <WorkspaceTabs workspaceId={workspaceId} />
      </QueryBoundary>
    </Stack>
  )
}
