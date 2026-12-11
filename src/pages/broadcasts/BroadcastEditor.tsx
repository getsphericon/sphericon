import { Button, Divider, Group, SegmentedControl, Stack } from '@mantine/core'
import { IconSend } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import type { AnyFormApi } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { BroadcastStatusBadge } from '../../components/BroadcastStatusBadge.tsx'
import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { ReportLink } from '../../components/ResourceLinks.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteBroadcastsReviewOptions,
  siteBroadcastsScheduleMutation,
  siteBroadcastsSendMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  BroadcastChannel,
  SiteBroadcastFields,
  SiteBroadcastState,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import { useUploadRunning } from '../../hooks/useUploadRunning.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import type { ChecklistProps } from './BroadcastForm.tsx'
import { useBroadcastKind } from './BroadcastKind.tsx'
import { scheduleSchema } from './broadcastValues.ts'
import type { ScheduleValues, SendMode } from './broadcastValues.ts'
import type { ChecklistRow } from './Checklist.tsx'
import { DeliveryConfirmation } from './DeliveryConfirmation.tsx'
import { TestSend } from './TestSendForm.tsx'

const BROADCAST_FORM_ID = 'broadcast-form'

// No time picked yet: Schedule's form starts blank.
const NO_TIME: ScheduleValues = { scheduledAt: '' }

// The edit page of a read draft, whatever its Channel (ADR 0205, ADR 0210). The Channel's page owns
// its form, whose Save blocks it and sends its values, and hands it here with whether the Save is
// pending; its checklist (`children`, handed the open row and the Send row) and its Test send's
// form (none on a Channel without one) are its own. A draft goes out by Send now or Schedule, as the
// checklist's Send row says: each delivers the saved content, so its button waits while the form
// holds an edit or a write is pending. Its review (ADR 0132) is read afresh first: a draft the
// server would not deliver (one with no audience, ADR 0202) is refused there, at its field, and
// nothing opens. The confirmation shows the review and the Recipients it would take now (ADR 0149),
// and delivers on the revision the review was read on (ADR 0119), once it is confirmed. A delivered
// Broadcast is followed on its report, its Channel's (broadcastRoutes).
export function BroadcastEditor({
  broadcast,
  channel,
  form,
  saving,
  testSend,
  confirmationNotes,
  children,
}: {
  broadcast: SiteBroadcastState & SiteBroadcastFields
  channel: BroadcastChannel
  form: AnyFormApi
  saving: boolean
  testSend: ReactNode
  // What the Channel's page shows under the review in the confirmation (email's lint warnings of
  // the saved message); null on a Channel with nothing to add.
  confirmationNotes: ReactNode
  children: (checklist: ChecklistProps) => ReactNode
}) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { formatLocalDateTime } = useFormat()
  const { workspaceId } = workspaceRoute.useParams()
  const broadcastId = broadcast.id
  const path = { workspaceId, id: broadcastId }
  const kind = useBroadcastKind(channel)
  const { report } = broadcastRoutes[channel]
  const zone = useQuery(workspaceOptions(workspaceId)).data?.timezone

  // Which checklist row is open, and whether the draft goes out now or at a time.
  const [open, setOpen] = useState<string | null>(null)
  const [mode, setMode] = useState<SendMode>('now')
  const scheduleForm = useAppForm({
    defaultValues: NO_TIME,
    validators: { onDynamic: scheduleSchema },
    onSubmit: ({ value }) => scheduleAt(value.scheduledAt),
  })
  const scheduledAt = useSelector(scheduleForm.store, (state) => state.values.scheduledAt)

  const toReport = async () => navigate({ to: report, params: { workspaceId, broadcastId } })
  const send = useResourceMutation({
    mutation: siteBroadcastsSendMutation(),
    successMessage: t(($) => $.notifications.broadcastSent),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    form,
    onDone: toReport,
  })
  const schedule = useResourceMutation({
    mutation: siteBroadcastsScheduleMutation(),
    successMessage: t(($) => $.notifications.broadcastScheduled),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    form: scheduleForm,
    onDone: toReport,
  })

  // Each delivery's review is read afresh first, and its refusal shows at the field it names.
  const confirmSend = useReviewModal({
    title: t(($) => $.broadcasts.sendConfirm.title),
    review: () => siteBroadcastsReviewOptions({ path }),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    form,
    render: (_request, revision, close) => (
      <DeliveryConfirmation
        broadcast={broadcast}
        channel={channel}
        notes={confirmationNotes}
        scheduledAt={null}
        consequence={t(($) => $.broadcasts.sendConfirm.consequence)}
        confirmLabel={t(($) => $.broadcasts.sendConfirm.confirm)}
        onCancel={close}
        onConfirm={() => {
          close()
          send.mutate({ path, body: { revision } })
        }}
      />
    ),
  })
  const confirmSchedule = useReviewModal({
    title: t(($) => $.broadcasts.scheduleConfirm.title),
    review: (_at: string) => siteBroadcastsReviewOptions({ path }),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    form,
    render: (at, revision, close) => (
      <DeliveryConfirmation
        broadcast={broadcast}
        channel={channel}
        notes={confirmationNotes}
        scheduledAt={at}
        confirmLabel={t(($) => $.broadcasts.scheduleConfirm.confirm)}
        onCancel={close}
        onConfirm={() => {
          close()
          schedule.mutate({ path, body: { scheduledAt: at, revision } })
        }}
      />
    ),
  })

  // Schedule's form and its confirmation each name the other: a function declaration is hoisted.
  function scheduleAt(at: string) {
    confirmSchedule.open(at)
  }

  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const delivering =
    confirmSend.reading || confirmSchedule.reading || send.isPending || schedule.isPending
  const writing = saving || delivering
  // The message holds no address for a picture until its upload answers: Save and Send wait.
  const uploading = useUploadRunning()

  // When the draft goes out, as the Workspace's clock reads it (ADR 0206).
  const sendSummary = () => {
    if (mode === 'now') {
      return t(($) => $.broadcasts.checklist.sendNow)
    }
    return scheduledAt
      ? formatLocalDateTime(scheduledAt)
      : t(($) => $.broadcasts.checklist.sendAtNone)
  }

  // The time is Schedule's own form, whose errors the row shows.
  const sendRow: ChecklistRow = {
    value: 'send',
    label: t(($) => $.broadcasts.checklist.send),
    summary: sendSummary(),
    done: mode === 'now' || scheduledAt !== '',
    form: scheduleForm,
    fields: mode === 'at' ? ['scheduledAt'] : [],
    panel: (
      <Stack gap="xs">
        <SegmentedControl
          value={mode}
          onChange={(next) => setMode(next === 'at' ? 'at' : 'now')}
          data={[
            { value: 'now', label: t(($) => $.broadcasts.checklist.modeNow) },
            { value: 'at', label: t(($) => $.broadcasts.checklist.modeAt) },
          ]}
        />
        {mode === 'at' ? (
          <scheduleForm.AppField name="scheduledAt">
            {(field) => (
              <field.DateTimeField
                valueFormat="L LT"
                clearable
                clearButtonProps={{ 'aria-label': t(($) => $.actions.clear) }}
                timePickerProps={{
                  'aria-label': t(($) => $.activity.time),
                  hoursInputLabel: t(($) => $.broadcasts.scheduleHours),
                  minutesInputLabel: t(($) => $.broadcasts.scheduleMinutes),
                }}
                label={t(($) => $.broadcasts.scheduleLabel)}
                {...(zone !== undefined && {
                  description: t(($) => $.broadcasts.scheduleZone, { zone }),
                })}
              />
            )}
          </scheduleForm.AppField>
        ) : null}
      </Stack>
    ),
  }

  return (
    <Stack>
      {/* The header names the Broadcast and what it is (docs/standards/ui.md, "Page header"); its
          status is in the line under it, as on its report. */}
      <PageHeader title={broadcast.name} kind={kind}>
        <ReportLink target={{ to: report, params: { workspaceId, broadcastId } }} />
      </PageHeader>
      <Group gap="lg">
        <BroadcastStatusBadge status={broadcast.status} />
      </Group>
      <SaveForm id={BROADCAST_FORM_ID} form={form} pending={writing}>
        {children({ open, onOpen: setOpen, sendRow })}
      </SaveForm>
      <Divider mt="md" />
      {/* Every action of the editor is in this one row (docs/standards/ui.md, "An edit page"): the
          test send at the left, Save and the delivery at the right. The test send holds a form of
          its own, which the Broadcast's cannot nest (Mantine renders a dropdown in place under
          test), so the row is outside it: Save names the form by id, and each button waits for a
          pending write itself, as the form's fieldset would. A Channel with no Test send (Telegram)
          has Save and the delivery alone. */}
      <Group justify={testSend === null ? 'flex-end' : 'space-between'}>
        {testSend === null ? null : <TestSend disabled={changed || writing}>{testSend}</TestSend>}
        <Group gap="xs" wrap="nowrap">
          <Button
            type="submit"
            form={BROADCAST_FORM_ID}
            variant="default"
            loading={saving}
            disabled={delivering || uploading}
          >
            {t(($) => $.actions.save)}
          </Button>
          <Button
            leftSection={<IconSend size={14} aria-hidden />}
            loading={delivering}
            disabled={changed || saving || uploading}
            onClick={() => {
              if (mode === 'now') {
                confirmSend.open()
                return
              }
              void submitForm(scheduleForm)
            }}
          >
            {mode === 'now'
              ? t(($) => $.broadcasts.sendNowReview)
              : t(($) => $.broadcasts.scheduleReview)}
          </Button>
        </Group>
      </Group>
      {confirmSend.modal}
      {confirmSchedule.modal}
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !saving} message={t(($) => $.leave.message)} />
    </Stack>
  )
}
