import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ButtonLink } from '../components/RouterLink.tsx'
import { StaffPermission } from '../generated/staff-orval/models.ts'
import {
  getStaffInstanceGetStateQueryOptions,
  useStaffInstanceAcknowledgeNotice,
} from '../generated/staff-orval/staffmember-instance/staffmember-instance.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { Route as consoleInstanceRoute } from '../routes/console/_authed/instance.tsx'
import { TelemetryReportActions } from './TelemetryReportActions.tsx'
import { useStaffAccess } from './useStaffAccess.ts'

// InstanceNotice tells the Staff member, once, that the Instance sends an anonymous Telemetry
// report (ADR 0032) and lets them decide; the first report waits for the acknowledgement. It shows
// on every page of the Staff console until acknowledged, and not at all while the environment keeps the
// report off (the saas Mode, SPHERICON_DO_NOT_TRACK): nothing is sent, so there is nothing to tell.
export function InstanceNotice() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const can = useStaffAccess()
  const state = useQuery({
    ...getStaffInstanceGetStateQueryOptions(),
    enabled: can(StaffPermission.instance_settingsread),
    retry: false,
  })
  const acknowledge = useStaffInstanceAcknowledgeNotice({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.instance.notice.errorTitle),
        ),
    },
  })
  const data = state.data

  if (!can(StaffPermission.instance_settingsread) || !data || data.noticeAcknowledged) {
    return null
  }
  if (data.telemetry.locked && !data.telemetry.enabled) {
    return null
  }
  return (
    <Alert color="blue" title={t(($) => $.console.instance.notice.title)} mb="md">
      <Group justify="space-between" align="flex-end">
        <Stack gap="xs">
          <Text size="sm" maw={720}>
            {data.telemetry.locked
              ? t(($) => $.console.instance.notice.descriptionLocked)
              : t(($) => $.console.instance.notice.description)}
          </Text>
          <TelemetryReportActions schemaUrl={data.telemetrySchemaUrl} />
        </Stack>
        <Group gap="xs">
          <ButtonLink to={consoleInstanceRoute.to} variant="default">
            {t(($) => $.console.instance.notice.settings)}
          </ButtonLink>
          {can(StaffPermission.instance_settingswrite) && (
            <Button loading={acknowledge.isPending} onClick={() => acknowledge.mutate()}>
              {t(($) => $.console.instance.notice.acknowledge)}
            </Button>
          )}
        </Group>
      </Group>
    </Alert>
  )
}
