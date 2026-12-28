import { Alert, Button, Card, Group, Stack, Switch, Text, Title } from '@mantine/core'
import { usePrefetchQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../components/Skeletons.tsx'
import { ReleaseAlert } from '../components/UpdateBanner.tsx'
import { StaffInstanceTelemetryLock, StaffPermission } from '../generated/staff-orval/models.ts'
import type { StaffInstanceState } from '../generated/staff-orval/models.ts'
import {
  getStaffInstanceGetLicenseSuspenseQueryOptions,
  getStaffInstanceGetStateSuspenseQueryOptions,
  getStaffInstanceGetWriteOptionsSuspenseQueryOptions,
  useStaffInstanceSetTelemetry,
  useStaffInstanceAcknowledgeNotice,
} from '../generated/staff-orval/staffmember-instance/staffmember-instance.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { ActivityDestinationCard } from './ActivityDestinationCard.tsx'
import { BuildCard } from './BuildCard.tsx'
import { DefaultSendCapCard, NoDefaultSendCapAlert } from './DefaultSendCapCard.tsx'
import { EmailFiguresCard } from './EmailFiguresCard.tsx'
import { formatLongDate } from './format.ts'
import { InstanceAuditLogCard } from './InstanceAuditLogCard.tsx'
import { SignUpCard } from './SignUpCard.tsx'
import { TelemetryReportActions } from './TelemetryReportActions.tsx'
import { useStaffAccess } from './useStaffAccess.ts'

function useSetTelemetry() {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  return useStaffInstanceSetTelemetry({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.console.instance.telemetry.saved)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.instance.telemetry.errorTitle),
        ),
    },
  })
}

// The switch of the anonymous Telemetry report (ADR 0032). When the deployment decides (the saas
// Mode or SPHERICON_DO_NOT_TRACK), it is read-only and says why.
function TelemetrySection({ state, canWrite }: { state: StaffInstanceState; canWrite: boolean }) {
  const { t } = useTranslation()
  const { telemetry } = state
  const mutation = useSetTelemetry()

  return (
    <Card withBorder>
      <Stack gap="sm">
        <Title order={2}>{t(($) => $.console.instance.telemetry.title)}</Title>
        <Text c="dimmed" size="sm">
          {t(($) => $.console.instance.telemetry.description)}
        </Text>
        <TelemetryReportActions schemaUrl={state.telemetrySchemaUrl} />
        <Switch
          label={t(($) => $.console.instance.telemetry.switchLabel)}
          checked={telemetry.enabled}
          disabled={!canWrite || telemetry.locked || mutation.isPending}
          onChange={(event) => mutation.mutate({ data: { enabled: event.currentTarget.checked } })}
        />
        {telemetry.locked ? (
          <Text size="sm">
            {telemetry.lockedBy === StaffInstanceTelemetryLock.do_not_track
              ? t(($) => $.console.instance.telemetry.lockedDoNotTrack)
              : t(($) => $.console.instance.telemetry.lockedEnvironment)}
          </Text>
        ) : null}
      </Stack>
    </Card>
  )
}

// What the Instance tells its Staff member about itself: a newer release the Release check found,
// a License key that expired (ADR 0035), shown here only, never to a Workspace, and, on an Instance
// that has Send caps, that new Workspaces start with none while no default is set (ADR 0067).
function InstanceAlerts({ state }: { state: StaffInstanceState }) {
  const { t } = useTranslation()
  const license = useSuspenseQuery(getStaffInstanceGetLicenseSuspenseQueryOptions()).data
  const expiredOn = license.expiredAt ? formatLongDate(license.expiredAt) : null

  return (
    <>
      {expiredOn ? (
        <Alert color="yellow" title={t(($) => $.console.instance.licenseExpired.title)}>
          <Text size="sm">
            {t(($) => $.console.instance.licenseExpired.description, { date: expiredOn })}
          </Text>
        </Alert>
      ) : null}
      {state.latestRelease ? (
        <ReleaseAlert version={state.latestRelease} running={state.build.version} />
      ) : null}
      {state.defaultSendCap && (state.defaultSendCap.perDay ?? null) === null ? (
        <NoDefaultSendCapAlert />
      ) : null}
    </>
  )
}

// The sections that read the Instance state; the page's boundary shows the load and its failure.
function InstanceState() {
  // The alerts read the License once the state is in: ask for it beside the state.
  usePrefetchQuery(getStaffInstanceGetLicenseSuspenseQueryOptions())
  const state = useSuspenseQuery(getStaffInstanceGetStateSuspenseQueryOptions()).data
  const canWrite = useStaffAccess()(StaffPermission.instance_settingswrite)

  return (
    <>
      <InstanceAlerts state={state} />
      <BuildCard build={state.build} />
      {state.defaultSendCap ? (
        <DefaultSendCapCard defaultSendCap={state.defaultSendCap} readOnly={!canWrite} />
      ) : null}
      <SignUpCard signUp={state.signUp} readOnly={!canWrite} />
      <TelemetrySection state={state} canWrite={canWrite} />
    </>
  )
}

// A writer without the read grant gets deployment capabilities and explicit write controls.
function InstanceWriteControls() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const options = useSuspenseQuery(getStaffInstanceGetWriteOptionsSuspenseQueryOptions()).data
  const telemetry = useSetTelemetry()
  const acknowledge = useStaffInstanceAcknowledgeNotice({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.console.instance.notice.saved)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.instance.notice.errorTitle),
        ),
    },
  })

  return (
    <>
      {options.defaultSendCapAvailable && <DefaultSendCapCard readOnly={false} />}
      {(options.telemetryEditable || options.noticeAvailable) && (
        <Card withBorder>
          <Stack gap="sm">
            <Title order={2}>{t(($) => $.console.instance.telemetry.title)}</Title>
            <Text size="sm" c="dimmed">
              {t(($) => $.console.instance.telemetry.description)}
            </Text>
            <Group>
              {options.telemetryEditable && (
                <>
                  <Button
                    variant="default"
                    disabled={telemetry.isPending}
                    onClick={() => telemetry.mutate({ data: { enabled: true } })}
                  >
                    {t(($) => $.console.instance.telemetry.enable)}
                  </Button>
                  <Button
                    variant="default"
                    disabled={telemetry.isPending}
                    onClick={() => telemetry.mutate({ data: { enabled: false } })}
                  >
                    {t(($) => $.console.instance.telemetry.disable)}
                  </Button>
                </>
              )}
              {options.noticeAvailable && (
                <Button
                  variant="default"
                  loading={acknowledge.isPending}
                  onClick={() => acknowledge.mutate()}
                >
                  {t(($) => $.console.instance.notice.acknowledgeAction)}
                </Button>
              )}
            </Group>
          </Stack>
        </Card>
      )}
    </>
  )
}

// The Instance settings and audit log have separate read grants.
export function ConsoleInstancePage() {
  const { t } = useTranslation()
  const can = useStaffAccess()
  const canRead = can(StaffPermission.instance_settingsread)

  return (
    <Stack maw={720}>
      <PageHeader title={t(($) => $.console.instance.title)} />
      {(canRead || can(StaffPermission.instance_settingswrite)) && (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.console.instance.loadError)}
        >
          {canRead ? <InstanceState /> : <InstanceWriteControls />}
        </QueryBoundary>
      )}
      {canRead && (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.console.instance.emailFigures.loadError)}
        >
          <EmailFiguresCard />
        </QueryBoundary>
      )}
      {can(StaffPermission.instance_activity_destinationwrite) && (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.console.instance.activity.loadDestinationError)}
        >
          <ActivityDestinationCard />
        </QueryBoundary>
      )}
      {can(StaffPermission.instance_audit_logread) && <InstanceAuditLogCard />}
    </Stack>
  )
}
