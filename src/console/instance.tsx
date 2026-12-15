import { Alert, Button, Card, Group, Stack, Switch, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../components/Skeletons.tsx'
import { ReleaseAlert } from '../components/UpdateBanner.tsx'
import {
  staffInstanceAcknowledgeNoticeMutation,
  staffInstanceGetLicenseOptions,
  staffInstanceGetStateOptions,
  staffInstanceGetWriteOptionsOptions,
  staffInstanceSetTelemetryMutation,
} from '../generated/staff/@tanstack/react-query.gen.ts'
import { StaffInstanceTelemetryLock, StaffPermission } from '../generated/staff/types.gen.ts'
import type { StaffInstanceState } from '../generated/staff/types.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { ActivityDestinationCard } from './ActivityDestinationCard.tsx'
import { DefaultSendCapCard, NoDefaultSendCapAlert } from './DefaultSendCapCard.tsx'
import { EmailFiguresCard } from './EmailFiguresCard.tsx'
import { formatLongDate } from './format.ts'
import { InstanceAuditLogCard } from './InstanceAuditLogCard.tsx'
import { SignUpCard } from './SignUpCard.tsx'
import { TelemetryReportActions } from './TelemetryReportActions.tsx'
import { useStaffAccess } from './useStaffAccess.ts'

// The switch of the anonymous Telemetry report (ADR 0032). When the deployment decides (the saas
// Mode or SPHERICON_DO_NOT_TRACK), it is read-only and says why.
function TelemetrySection({ state, canWrite }: { state: StaffInstanceState; canWrite: boolean }) {
  const { t } = useTranslation()
  const { telemetry } = state
  const mutation = useResourceMutation({
    mutation: staffInstanceSetTelemetryMutation(),
    successMessage: t(($) => $.console.instance.telemetry.saved),
    errorTitle: t(($) => $.console.instance.telemetry.errorTitle),
  })

  return (
    <Card withBorder>
      <Stack gap="sm">
        <Title order={4}>{t(($) => $.console.instance.telemetry.title)}</Title>
        <Text c="dimmed" size="sm">
          {t(($) => $.console.instance.telemetry.description)}
        </Text>
        <TelemetryReportActions schemaUrl={state.telemetrySchemaUrl} />
        <Switch
          label={t(($) => $.console.instance.telemetry.switchLabel)}
          checked={telemetry.enabled}
          disabled={!canWrite || telemetry.locked || mutation.isPending}
          onChange={(event) => mutation.mutate({ body: { enabled: event.currentTarget.checked } })}
        />
        {telemetry.locked ? (
          <Text size="sm">
            {telemetry.lockedBy === StaffInstanceTelemetryLock.DO_NOT_TRACK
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
  const license = useSuspenseQuery(staffInstanceGetLicenseOptions()).data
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
      {state.latestRelease ? <ReleaseAlert version={state.latestRelease} /> : null}
      {state.defaultSendCap && (state.defaultSendCap.perDay ?? null) === null ? (
        <NoDefaultSendCapAlert />
      ) : null}
    </>
  )
}

// The sections that read the Instance state; the page's boundary shows the load and its failure.
function InstanceState() {
  const state = useSuspenseQuery(staffInstanceGetStateOptions()).data
  const canWrite = useStaffAccess()(StaffPermission.INSTANCE_SETTINGS_WRITE)

  return (
    <>
      <InstanceAlerts state={state} />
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
  const { t } = useTranslation()
  const options = useSuspenseQuery(staffInstanceGetWriteOptionsOptions()).data
  const telemetry = useResourceMutation({
    mutation: staffInstanceSetTelemetryMutation(),
    successMessage: t(($) => $.console.instance.telemetry.saved),
    errorTitle: t(($) => $.console.instance.telemetry.errorTitle),
  })
  const acknowledge = useResourceMutation({
    mutation: staffInstanceAcknowledgeNoticeMutation(),
    successMessage: t(($) => $.console.instance.notice.saved),
    errorTitle: t(($) => $.console.instance.notice.errorTitle),
  })

  return (
    <>
      {options.defaultSendCapAvailable && <DefaultSendCapCard readOnly={false} />}
      {(options.telemetryEditable || options.noticeAvailable) && (
        <Card withBorder>
          <Stack gap="sm">
            <Title order={4}>{t(($) => $.console.instance.telemetry.title)}</Title>
            <Text size="sm" c="dimmed">
              {t(($) => $.console.instance.telemetry.description)}
            </Text>
            <Group>
              {options.telemetryEditable && (
                <>
                  <Button
                    variant="default"
                    disabled={telemetry.isPending}
                    onClick={() => telemetry.mutate({ body: { enabled: true } })}
                  >
                    {t(($) => $.console.instance.telemetry.enable)}
                  </Button>
                  <Button
                    variant="default"
                    disabled={telemetry.isPending}
                    onClick={() => telemetry.mutate({ body: { enabled: false } })}
                  >
                    {t(($) => $.console.instance.telemetry.disable)}
                  </Button>
                </>
              )}
              {options.noticeAvailable && (
                <Button
                  variant="default"
                  loading={acknowledge.isPending}
                  onClick={() => acknowledge.mutate({})}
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

  return (
    <Stack maw={720}>
      <PageHeader title={t(($) => $.console.instance.title)} />
      {(can(StaffPermission.INSTANCE_SETTINGS_READ) ||
        can(StaffPermission.INSTANCE_SETTINGS_WRITE)) && (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.console.instance.loadError)}
        >
          {can(StaffPermission.INSTANCE_SETTINGS_READ) ? (
            <InstanceState />
          ) : (
            <InstanceWriteControls />
          )}
        </QueryBoundary>
      )}
      {can(StaffPermission.INSTANCE_SETTINGS_READ) && (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.console.instance.emailFigures.loadError)}
        >
          <EmailFiguresCard />
        </QueryBoundary>
      )}
      {can(StaffPermission.INSTANCE_ACTIVITY_DESTINATION_WRITE) && (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.console.instance.activity.loadDestinationError)}
        >
          <ActivityDestinationCard />
        </QueryBoundary>
      )}
      {can(StaffPermission.INSTANCE_AUDIT_LOG_READ) && <InstanceAuditLogCard />}
    </Stack>
  )
}
