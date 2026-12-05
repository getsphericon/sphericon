import { Button, Divider, Group, SegmentedControl, Stack } from '@mantine/core'
import { IconSend } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import type { QueryKey } from '@tanstack/react-query'
import { Navigate, useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../forms/showFieldErrors.ts'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteBroadcastsGetOptions,
  siteBroadcastsReviewOptions,
  siteBroadcastsScheduleMutation,
  siteBroadcastsSendMutation,
  siteBroadcastsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteBroadcastDetail } from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { workspaceOptions } from '../../utils/workspace.ts'
import { BroadcastForm } from './BroadcastForm.tsx'
import { useBroadcastKind } from './BroadcastKind.tsx'
import { BroadcastStatusBadge } from './BroadcastStatusBadge.tsx'
import { broadcastSchema, scheduleSchema } from './broadcastValues.ts'
import type { BroadcastValues, ScheduleValues, SendMode } from './broadcastValues.ts'
import type { ChecklistRow } from './Checklist.tsx'
import { DeliveryConfirmation } from './DeliveryConfirmation.tsx'
import { TestSendForm } from './TestSendForm.tsx'

// A Broadcast is created by a form of its own (CreateBroadcastModal) and edited here as `/site`
// reads it (ADR 0203, ADR 0205).
export function BroadcastEditPage() {
  const { t } = useTranslation()
  const { broadcastId } = broadcastsEditRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      {/* Another Broadcast's edit is a form of its own, not this one with other values. */}
      <BroadcastEdit key={broadcastId} />
    </QueryBoundary>
  )
}

// An archived Broadcast is read-only until it is unarchived (ADR 0100): its edit URL opens its
// report, which has no Edit, instead of a form whose Save would answer 409.
function BroadcastEdit() {
  const { workspaceId, broadcastId } = broadcastsEditRoute.useParams()
  const { data } = useSuspenseQuery(
    siteBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
  )
  if (data.archivedAt) {
    return <Navigate to={broadcastsReportRoute.to} params={{ workspaceId, broadcastId }} replace />
  }
  return <BroadcastEditForm broadcast={data} />
}

// No time picked yet: Schedule's form starts blank.
const NO_TIME: ScheduleValues = { scheduledAt: '' }

// A confirmation opens for the moment it goes out, and the review it shows is read just before it
// opens (the review mutation below), so it drops no earlier read of its own.
function readBefore(): QueryKey[] {
  return []
}

// What the review is read for: Send now (no time), or Schedule at a local date and time.
interface Delivery {
  at: string | null
}

// The edit of a read Broadcast (ADR 0205): its Save blocks the form and sends the form's values,
// and the Broadcast the server answered is the form's new start, so the form is clean once it is
// saved. A draft goes out by Send now or Schedule, as the checklist's Send row says: each delivers
// the saved content, so its button waits while the form holds an edit or a write is pending. Its
// review (ADR 0132) is read afresh first: a draft the server would not deliver (one with no
// audience, ADR 0202) is refused there, at its field, and nothing opens. The confirmation shows the
// review and the Recipients it would take now (ADR 0149), and delivers on the revision the review
// was read on (ADR 0119), once it is confirmed. A delivered Broadcast is followed on its report.
function BroadcastEditForm({ broadcast }: { broadcast: SiteBroadcastDetail }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { formatLocalDateTime } = useFormat()
  const { workspaceId, broadcastId } = broadcastsEditRoute.useParams()
  const path = { workspaceId, id: broadcastId }
  const kind = useBroadcastKind(broadcast.channel)
  const zone = useQuery(workspaceOptions(workspaceId)).data?.timezone

  // The read Broadcast is the form's values as it is; it is typed as the values its fields edit.
  const values: BroadcastValues = broadcast
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: broadcastSchema },
    onSubmit: ({ value }) => save(value),
  })
  const update = useResourceMutation({
    mutation: siteBroadcastsUpdateMutation(),
    successMessage: t(($) => $.notifications.broadcastUpdated),
    errorTitle: t(($) => $.alerts.broadcastSaveErrorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: (updated) => form.reset(updated),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: BroadcastValues) {
    update.mutate({ path, body: value })
  }

  // Which checklist row is open, and whether the draft goes out now or at a time.
  const [open, setOpen] = useState<string | null>(null)
  const [mode, setMode] = useState<SendMode>('now')
  const scheduleForm = useAppForm({
    defaultValues: NO_TIME,
    validators: { onChange: scheduleSchema },
    onSubmit: ({ value }) => deliver({ at: value.scheduledAt }),
  })
  const scheduledAt = useSelector(scheduleForm.store, (state) => state.values.scheduledAt)

  const toReport = async () =>
    navigate({ to: broadcastsReportRoute.to, params: { workspaceId, broadcastId } })
  const send = useResourceMutation({
    mutation: siteBroadcastsSendMutation(),
    successMessage: t(($) => $.notifications.broadcastSent),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: toReport,
  })
  const schedule = useResourceMutation({
    mutation: siteBroadcastsScheduleMutation(),
    successMessage: t(($) => $.notifications.broadcastScheduled),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(scheduleForm, error) },
    onDone: toReport,
  })

  const confirmSend = useReviewModal<{ revision: number }>(
    t(($) => $.broadcasts.sendConfirm.title),
    readBefore,
    ({ revision }, close) => (
      <DeliveryConfirmation
        broadcast={broadcast}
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
  )
  const confirmSchedule = useReviewModal<{ at: string; revision: number }>(
    t(($) => $.broadcasts.scheduleConfirm.title),
    readBefore,
    ({ at, revision }, close) => (
      <DeliveryConfirmation
        broadcast={broadcast}
        scheduledAt={at}
        confirmLabel={t(($) => $.broadcasts.scheduleConfirm.confirm)}
        onCancel={close}
        onConfirm={() => {
          close()
          schedule.mutate({ path, body: { scheduledAt: at, revision } })
        }}
      />
    ),
  )
  // A read, not a write: it stores nothing, and its refusal shows at the field it names.
  const review = useResourceMutation({
    mutation: {
      mutationFn: async (delivery: Delivery) => {
        const { revision } = await queryClient.query({
          ...siteBroadcastsReviewOptions({ path }),
          staleTime: 0,
        })
        return { ...delivery, revision }
      },
    },
    invalidate: false,
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: ({ at, revision }) => {
      if (at === null) {
        confirmSend.open({ revision })
        return
      }
      confirmSchedule.open({ at, revision })
    },
  })
  function deliver(delivery: Delivery) {
    review.mutate(delivery)
  }

  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const delivering = review.isPending || send.isPending || schedule.isPending
  const writing = update.isPending || delivering

  // When the draft goes out, as the Workspace's clock reads it (ADR 0206).
  const sendSummary = () => {
    if (mode === 'now') {
      return t(($) => $.broadcasts.checklist.sendNow)
    }
    return scheduledAt
      ? formatLocalDateTime(scheduledAt)
      : t(($) => $.broadcasts.checklist.sendAtNone)
  }

  // Only a draft goes out from here; a Broadcast past it is followed on its report. The time is
  // Schedule's own form, whose errors the row shows.
  const sendRow: ChecklistRow | null =
    broadcast.status === 'draft'
      ? {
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
                    <field.TextField
                      type="datetime-local"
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
      : null

  return (
    <Stack>
      {/* The header names the Broadcast and what it is (docs/standards/ui.md, "Page header"); its
          status is in the line under it, as on its report. */}
      <PageHeader title={broadcast.name} kind={kind} />
      <Group gap="lg">
        <BroadcastStatusBadge status={broadcast.status} />
      </Group>
      <SaveForm form={form} pending={writing}>
        <Stack>
          <BroadcastForm
            form={form}
            warnings={broadcast.warnings}
            open={open}
            onOpen={setOpen}
            sendRow={sendRow}
          />
          <Divider mt="md" />
          <Group justify="flex-end" gap="xs" wrap="nowrap">
            <Button type="submit" variant="default" loading={update.isPending}>
              {t(($) => $.actions.save)}
            </Button>
            {broadcast.status === 'draft' && (
              <Button
                leftSection={<IconSend size={14} aria-hidden />}
                loading={delivering}
                disabled={changed}
                onClick={() => {
                  if (mode === 'now') {
                    deliver({ at: null })
                    return
                  }
                  void submitForm(scheduleForm)
                }}
              >
                {mode === 'now'
                  ? t(($) => $.broadcasts.sendNowReview)
                  : t(($) => $.broadcasts.scheduleReview)}
              </Button>
            )}
          </Group>
        </Stack>
      </SaveForm>
      {/* A test goes to an address on email and to a phone number on SMS; Telegram has none. */}
      {broadcast.channel === 'telegram' ? null : (
        <TestSendForm path={path} field={broadcast.channel === 'sms' ? 'phone' : 'email'} />
      )}
      {confirmSend.modal}
      {confirmSchedule.modal}
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !update.isPending} message={t(($) => $.leave.message)} />
    </Stack>
  )
}
