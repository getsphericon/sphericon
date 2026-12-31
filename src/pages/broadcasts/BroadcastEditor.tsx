import { Button, Divider, Group, Modal, Radio, SegmentedControl, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import type { AnyFormApi } from '@tanstack/react-form'
import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useId, useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { BroadcastStatus } from '../../components/BroadcastStatus.tsx'
import { InlineHint } from '../../components/InlineHint.tsx'
import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { ReportLink } from '../../components/ResourceLinks.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { useSubmitActions } from '../../forms/useSubmitActions.ts'
import type {
  BroadcastChannel,
  SiteBroadcastFields,
  SiteBroadcastReview,
  SiteBroadcastScheduleInput,
  SiteBroadcastState,
  SiteScheduleBroadcastInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteBroadcastsReviewQueryOptions,
  useSiteBroadcastsSend,
  useSiteBroadcastsSchedule,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useScheduleText } from '../../hooks/useScheduleText.ts'
import { useStillHere } from '../../hooks/useStillHere.ts'
import { useUploadRunning } from '../../hooks/useUploadRunning.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import {
  getProblemMessage,
  isLocalTimePassedError,
  refusedAtFields,
} from '../../utils/apiErrors.ts'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import type { ChecklistProps } from './BroadcastForm.tsx'
import { plannedStartOf, scheduleOf, scheduleSchema } from './broadcastValues.ts'
import type { ScheduleValues, SendMode } from './broadcastValues.ts'
import type { ChecklistRow } from './Checklist.tsx'
import type { ChecklistRowId } from './checklistRows.ts'
import { DeliveryConfirmation } from './DeliveryConfirmation.tsx'
import { TestSend } from './TestSendForm.tsx'

const BROADCAST_FORM_ID = 'broadcast-form'

// The submits of a Broadcast's form besides its Save: the review of a delivery (what it is scheduled
// by, null for now), then the Send once the review is confirmed, on the revision it was read on.
export type BroadcastAction =
  | { action: 'review'; schedule: SiteBroadcastScheduleInput | null }
  | { action: 'send'; revision: number }
export type BroadcastSubmits = ReturnType<typeof useSubmitActions<BroadcastAction>>
type ScheduleAction = SiteScheduleBroadcastInput & { action: 'schedule' }
// What the review read (the Recipients it counted, every refusal it lists, ADR 0272, and what it
// warns of) and the schedule the delivery is by, null for now.
type Confirming = Pick<
  SiteBroadcastReview,
  | 'revision'
  | 'segmentId'
  | 'recipients'
  | 'testRecipients'
  | 'leftOutUnverified'
  | 'sampleSize'
  | 'refusals'
  | 'warnings'
> & {
  schedule: SiteBroadcastScheduleInput | null
}

// No time picked yet: Schedule's form starts blank.
const NO_TIME: ScheduleValues = { kind: 'moment', at: '', date: null, time: '' }

// The confirmation of a delivery: what the review found and who would receive it, for Send now or
// for Schedule at the time chosen.
function DeliveryModal({
  confirming,
  broadcast,
  channel,
  pending,
  refusal,
  onClose,
  onConfirm,
}: {
  confirming: Confirming | null
  broadcast: SiteBroadcastState & SiteBroadcastFields
  channel: BroadcastChannel
  pending: boolean
  refusal: string | null
  onClose: () => void
  onConfirm: (delivery: Confirming) => void
}) {
  const { t } = useTranslation()
  const now = confirming?.schedule === null
  return (
    <Modal
      opened={confirming !== null}
      onClose={onClose}
      title={
        now
          ? t(($) => $.broadcasts.sendConfirm.title)
          : t(($) => $.broadcasts.scheduleConfirm.title)
      }
    >
      {confirming !== null && (
        <DeliveryConfirmation
          broadcast={broadcast}
          channel={channel}
          segmentId={confirming.segmentId}
          recipients={confirming.recipients}
          testRecipients={confirming.testRecipients}
          leftOutUnverified={confirming.leftOutUnverified}
          sampleSize={confirming.sampleSize}
          refusals={confirming.refusals}
          warnings={confirming.warnings}
          schedule={confirming.schedule}
          {...(now && { consequence: t(($) => $.broadcasts.sendConfirm.consequence) })}
          confirmLabel={
            now
              ? t(($) => $.broadcasts.sendConfirm.confirm)
              : t(($) => $.broadcasts.scheduleConfirm.confirm)
          }
          pending={pending}
          refusal={refusal}
          onCancel={onClose}
          onConfirm={() => onConfirm(confirming)}
        />
      )}
    </Modal>
  )
}

// The edit page of a read draft, whatever its Channel (ADR 0205, ADR 0210). The Channel's page owns
// its form, whose Save blocks it and sends its values, and hands it here with whether the Save is
// pending; its checklist (`children`, handed the open row and the Send row) and its Test send's
// form (none on a Channel without one) are its own. A draft goes out by Send now or Schedule, as the
// checklist's Send row says: each delivers the saved content, so its button waits while the form
// holds an edit or a write is pending. Its review (ADR 0132) is read afresh first: a draft the
// server would not deliver (one with no audience, ADR 0149) is refused there, at its field, and
// nothing opens. The confirmation shows the review and the Recipients it would take now (ADR 0149),
// and delivers on the revision the review was read on (ADR 0119), once it is confirmed. A delivered
// Broadcast is followed on its report, its Channel's (broadcastRoutes).
export function BroadcastEditor({
  broadcast,
  channel,
  form,
  submits,
  saving,
  testSend,
  splitTest,
  children,
}: {
  broadcast: SiteBroadcastState & SiteBroadcastFields
  channel: BroadcastChannel
  form: AnyFormApi
  // The form's submits: the page's form runs their writes (`useSubmitActions`).
  submits: BroadcastSubmits
  saving: boolean
  testSend: ReactNode
  // The saved draft has a Split test (ADR 0152), which takes no local-time schedule.
  splitTest: boolean
  children: (checklist: ChecklistProps) => ReactNode
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const stillHere = useStillHere()
  const { formatLocalDateTime } = useFormat()
  const { localTimeText } = useScheduleText()
  const { workspaceId } = workspaceRoute.useParams()
  const broadcastId = broadcast.id

  const queryClient = useQueryClient()
  const { report } = broadcastRoutes[channel]
  const zone = useQuery(workspaceOptions(workspaceId)).data?.timezone

  // Which checklist row is open, and whether the draft goes out now or at a time.
  const [open, setOpen] = useState<ChecklistRowId | null>(null)
  const [mode, setMode] = useState<SendMode>('now')
  // The delivery waiting to be confirmed, with the revision its review was read on.
  const [confirming, setConfirming] = useState<Confirming | null>(null)
  // The schedule's own submits (its time, then its write once confirmed) name their action alike.
  const scheduleSubmits = useSubmitActions<ScheduleAction>()
  const scheduleForm = useAppForm({
    defaultValues: NO_TIME,
    validators: {
      onDynamic: scheduleSchema,
      onSubmitAsync: async ({ formApi }): Promise<Refused> =>
        refusedBy(
          formApi,
          scheduleSubmits.run(() => undefined),
        ),
    },
    // Its time passed: the review of the delivery at that time is the Broadcast form's submit. The
    // submit of the confirmed schedule names its action, and has nothing more to do.
    onSubmit: ({ value, meta }) => {
      if (meta === undefined) {
        void submits.submit(form, { action: 'review', schedule: scheduleOf(value) })
      }
    },
  })
  const picked = useSelector(scheduleForm.store, (state) => state.values)

  const toReport = async () => {
    if (stillHere()) {
      await navigate({ to: report, params: { workspaceId, broadcastId } })
    }
  }
  // The Broadcast's Send and the review of each delivery are writes of its form, the form's submits
  // (ADR 0205): a refusal of either shows at the field it names, as a refused Save does.
  const review = useMutation({
    // A read made afresh: a read stays fresh for a while (src/queryClient.ts), and someone may
    // have written since. It stores nothing.
    mutationFn: async (planned: SiteBroadcastScheduleInput | null) => {
      const reviewed = await queryClient.query({
        ...getSiteBroadcastsReviewQueryOptions(workspaceId, broadcastId, plannedStartOf(planned)),
        staleTime: 0,
      })
      return reviewed
    },
    meta: { invalidates: false },
    onError: (error) =>
      actionFeedback.error(
        error,
        t(($) => $.alerts.broadcastSendErrorTitle),
        form,
      ),
  })
  const send = useSiteBroadcastsSend({
    mutation: {
      onSuccess: async () => {
        actionFeedback.success(t(($) => $.notifications.broadcastSent))
        return toReport()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastSendErrorTitle),
          form,
        ),
    },
  })
  // The confirmation stays open while Schedule is written: a local time that has passed is refused
  // with a detail, shown in it, where the person can read it and change the time (ADR 0157). Any
  // other refusal closes it, for it shows at a field of the form or as a toast.
  const [passed, setPassed] = useState<string | null>(null)
  const schedule = useSiteBroadcastsSchedule({
    mutation: {
      onSuccess: async () => {
        actionFeedback.success(t(($) => $.notifications.broadcastScheduled))
        return toReport()
      },
      onError: (error) => {
        if (isLocalTimePassedError(error)) {
          setPassed(getProblemMessage(error) ?? null)
          return
        }
        setConfirming(null)
        return actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastSendErrorTitle),
          scheduleForm,
        )
      },
    },
  })
  // What each action of the Broadcast's submit does, besides its Save (the page's).
  submits.handle(async (meta) => {
    if (meta.action === 'review') {
      const reviewed = await review.mutateAsync(meta.schedule)
      setConfirming({ ...reviewed, schedule: meta.schedule })
      // The dialog lists every refusal; each about a field is placed on it too, as a refused Save's is.
      const refusedFields = reviewed.refusals.filter((r) => r.field !== undefined)
      if (refusedFields.length > 0) {
        throw Object.assign(new Error('Broadcast review refused'), refusedAtFields(refusedFields))
      }
      return
    }
    await send.mutateAsync({
      workspaceId,
      broadcastId,
      data: { revision: meta.revision },
    })
  })
  scheduleSubmits.handle(async (meta) => {
    await schedule.mutateAsync({
      workspaceId,
      broadcastId,
      data: { schedule: meta.schedule, revision: meta.revision },
    })
  })
  const confirmation = (
    <DeliveryModal
      confirming={confirming}
      broadcast={broadcast}
      channel={channel}
      pending={schedule.isPending}
      refusal={passed}
      onClose={() => {
        setConfirming(null)
        setPassed(null)
      }}
      onConfirm={(delivery) => {
        setPassed(null)
        if (delivery.schedule === null) {
          setConfirming(null)
          void submits.submit(form, { action: 'send', revision: delivery.revision })
        } else {
          void scheduleSubmits.submit(scheduleForm, {
            action: 'schedule',
            schedule: delivery.schedule,
            revision: delivery.revision,
          })
        }
      }}
    />
  )

  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const delivering = review.isPending || send.isPending || schedule.isPending
  const writing = saving || delivering
  // The message holds no address for a picture until its upload answers: Save and Send wait.
  const uploading = useUploadRunning()

  // When the draft goes out, as the Workspace's clock reads it (ADR 0206).
  const sendSummary = () => {
    if (mode === 'now') {
      return t(($) => $.broadcasts.checklist.sendNow)
    }
    if (picked.kind === 'localTime') {
      return picked.date && picked.time
        ? localTimeText(picked.date, picked.time)
        : t(($) => $.broadcasts.checklist.sendAtNone)
    }
    return picked.at ? formatLocalDateTime(picked.at) : t(($) => $.broadcasts.checklist.sendAtNone)
  }
  const sendFields = picked.kind === 'localTime' ? ['date', 'time'] : ['at']
  const sendPicked =
    picked.kind === 'localTime' ? picked.date !== null && picked.time !== '' : picked.at !== ''

  const noLocalTimeId = useId()
  // The time is Schedule's own form, whose errors the row shows.
  const sendRow: ChecklistRow = {
    value: 'send',
    label: t(($) => $.broadcasts.checklist.send),
    summary: sendSummary(),
    done: mode === 'now' || sendPicked,
    form: scheduleForm,
    fields: mode === 'at' ? sendFields : [],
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
          <>
            <scheduleForm.AppField name="kind">
              {(field) => (
                <field.RadioGroupField label={t(($) => $.broadcasts.scheduleFormLabel)}>
                  <Stack gap="xs" mt="xs">
                    <Radio value="moment" label={t(($) => $.broadcasts.scheduleFormMoment)} />
                    <Radio
                      value="localTime"
                      disabled={splitTest}
                      label={t(($) => $.broadcasts.scheduleFormLocalTime)}
                      description={t(($) => $.broadcasts.scheduleFormLocalTimeHint)}
                      aria-describedby={splitTest ? noLocalTimeId : undefined}
                    />
                    {splitTest ? (
                      <InlineHint id={noLocalTimeId}>
                        {t(($) => $.broadcasts.splitTest.noLocalTime)}
                      </InlineHint>
                    ) : null}
                  </Stack>
                </field.RadioGroupField>
              )}
            </scheduleForm.AppField>
            {picked.kind === 'moment' ? (
              <scheduleForm.AppField name="at">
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
            ) : (
              <Group align="flex-start" grow>
                <scheduleForm.AppField name="date">
                  {(field) => (
                    <field.DateField
                      valueFormat="L"
                      clearable
                      clearButtonProps={{ 'aria-label': t(($) => $.actions.clear) }}
                      label={t(($) => $.broadcasts.scheduleDateLabel)}
                    />
                  )}
                </scheduleForm.AppField>
                <scheduleForm.AppField name="time">
                  {(field) => <field.TimeField label={t(($) => $.broadcasts.scheduleTimeLabel)} />}
                </scheduleForm.AppField>
              </Group>
            )}
          </>
        ) : null}
      </Stack>
    ),
  }

  return (
    <Stack>
      {/* Only a draft is edited, and what it will be (audience, sender, schedule) is the checklist
          right below. */}
      <PageHeader
        title={t(($) => $.actions.editNamed, { name: broadcast.name })}
        rightSection={<BroadcastStatus sendState={broadcast.sendState} />}
        description="broadcasts"
        trail={
          <AnchorLink to={broadcastsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.broadcasts)}
          </AnchorLink>
        }
      >
        <ReportLink target={{ to: report, params: { workspaceId, broadcastId } }} />
      </PageHeader>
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
            loading={delivering}
            disabled={changed || saving || uploading}
            onClick={() => {
              if (mode === 'now') {
                void submits.submit(form, { action: 'review', schedule: null })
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
      {confirmation}
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !saving} message={t(($) => $.leave.message)} />
    </Stack>
  )
}
