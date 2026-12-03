import { Button, Divider, Group, Stack, Text, TextInput } from '@mantine/core'
import { IconSend } from '@tabler/icons-react'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import {
  siteBroadcastsReviewQueryKey,
  siteBroadcastsTestSendMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteBroadcastResource,
  ScheduleBroadcastInput,
} from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import type { ResourceEditor } from '../../resources/defineResource.tsx'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { BROADCAST_FORM_ID, useBroadcastChecklist } from './broadcastChecklist.ts'
import type { BroadcastValues } from './BroadcastForm.tsx'
import { DeliveryConfirmation } from './DeliveryConfirmation.tsx'

// The operations of a Broadcast's editor session that deliver it.
export type BroadcastDelivery = 'SEND' | 'SCHEDULE'

// The row of actions at the end of a Broadcast's edit page (docs/standards/ui.md, "Page header"):
// the test send at the left, Save and the one way a draft goes out at the right, Send now or
// Schedule as the checklist's Send row says. That button is never disabled (docs/standards/ui.md,
// "Disabled actions"): it delivers the saved content, so an edit is saved first, and a form that
// does not save, or a Schedule with no time, shows why in the checklist instead. Each then shows
// the Recipients it would take now (ADR 0149), on SMS with the share the Sending window would hold
// at the moment it goes out (ADR 0134), and its review (ADR 0132), read afresh each time, and
// delivers once that is confirmed. A test goes to an address on email and to a phone number on
// SMS; Telegram has none (ADR 0080).
export function DeliveryBlock({
  broadcast,
  editor,
}: {
  broadcast: SiteBroadcastResource
  editor: ResourceEditor<BroadcastDelivery, BroadcastValues>
}) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { workspaceId } = workspaceRoute.useParams()
  const { time, setTimeMissing, setAudienceMissing, refuse } = useBroadcastChecklist()
  // Where the Test send goes: an address on email, a phone number on SMS.
  const [testTo, setTestTo] = useState('')

  const path = { workspaceId, id: broadcast.id }
  // A delivered Broadcast is followed on its report. The session adds the revision it shows.
  const deliver = async (
    operation: BroadcastDelivery,
    input?: Omit<ScheduleBroadcastInput, 'revision'>,
  ) => {
    if ((await editor.run(operation, input)) === 'success') {
      await navigate({
        to: broadcastsReportRoute.to,
        params: { workspaceId, broadcastId: broadcast.id },
      })
    }
  }

  // Each confirmation reads the review afresh. It opens for the moment it goes out: the one chosen
  // for Schedule, the one it opened at for Send now, which the Sending window is read at.
  const reviewRead = () => [siteBroadcastsReviewQueryKey({ path })]

  const confirmSend = useReviewModal<string>(
    t(($) => $.broadcasts.sendConfirm.title),
    reviewRead,
    (sendingAt, close) => (
      <DeliveryConfirmation
        broadcast={broadcast}
        scheduledAt={sendingAt}
        consequence={t(($) => $.broadcasts.sendConfirm.consequence)}
        confirmLabel={t(($) => $.broadcasts.sendConfirm.confirm)}
        onCancel={close}
        onConfirm={() => {
          close()
          void deliver('SEND')
        }}
      />
    ),
  )

  const confirmSchedule = useReviewModal<string>(
    t(($) => $.broadcasts.scheduleConfirm.title),
    reviewRead,
    (at, close) => (
      <DeliveryConfirmation
        broadcast={broadcast}
        scheduledAt={at}
        confirmLabel={t(($) => $.broadcasts.scheduleConfirm.confirm)}
        onCancel={close}
        onConfirm={() => {
          close()
          void deliver('SCHEDULE', { scheduledAt: at })
        }}
      />
    ),
  )

  // A draft with no audience chosen (ADR 0202) or Schedule with no time goes no further: the row
  // of the first one opens with its error.
  const review = async () => {
    const audienceMissing = editor.values.segmentId === ''
    const timeMissing = time.mode === 'at' && time.at === ''
    if (audienceMissing || timeMissing) {
      setAudienceMissing(audienceMissing)
      setTimeMissing(timeMissing)
      refuse()
      return
    }
    if (editor.dirty && (await editor.save()) !== 'success') {
      refuse()
      return
    }
    if (time.mode === 'now') {
      confirmSend.open(new Date().toISOString())
    } else {
      confirmSchedule.open(new Date(time.at).toISOString())
    }
  }

  const testSendMutation = useResourceMutation({
    mutation: siteBroadcastsTestSendMutation(),
    successMessage:
      broadcast.channel === 'sms'
        ? t(($) => $.notifications.testTextSent)
        : t(($) => $.notifications.testSent),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
  })

  const testSend =
    broadcast.channel === 'telegram' ? null : (
      <Stack gap={4}>
        <Group gap="xs" align="flex-end" wrap="nowrap">
          {broadcast.channel === 'email' ? (
            <TextInput
              type="email"
              label={t(($) => $.broadcasts.testSendEmailLabel)}
              value={testTo}
              onChange={(e) => setTestTo(e.currentTarget.value)}
            />
          ) : (
            <TextInput
              type="tel"
              label={t(($) => $.broadcasts.testSendPhoneLabel)}
              description={t(($) => $.broadcasts.testSendPhoneHint)}
              value={testTo}
              onChange={(e) => setTestTo(e.currentTarget.value)}
            />
          )}
          <Button
            variant="default"
            disabled={testTo === ''}
            loading={testSendMutation.isPending}
            onClick={() =>
              testSendMutation.mutate({
                path,
                body: broadcast.channel === 'email' ? { email: testTo } : { phone: testTo },
              })
            }
          >
            {t(($) => $.broadcasts.testSendButton)}
          </Button>
        </Group>
        {testSendMutation.data && broadcast.channel === 'email' && (
          <Text size="sm" c="dimmed">
            {testSendMutation.data.captured
              ? t(($) => $.broadcasts.testSendCaptured)
              : t(($) => $.broadcasts.testSendFrom, { from: testSendMutation.data.from ?? '' })}
          </Text>
        )}
      </Stack>
    )

  return (
    <>
      <Divider mt="md" />
      <Group justify={testSend ? 'space-between' : 'flex-end'} align="flex-end">
        {testSend}
        <Group gap="xs" wrap="nowrap">
          <Button
            type="submit"
            form={BROADCAST_FORM_ID}
            variant="default"
            loading={editor.busy && editor.operation === null}
          >
            {t(($) => $.actions.save)}
          </Button>
          {broadcast.status === 'draft' && (
            <Button
              leftSection={<IconSend size={14} aria-hidden />}
              loading={editor.operation !== null}
              onClick={() => {
                void review()
              }}
            >
              {time.mode === 'now'
                ? t(($) => $.broadcasts.sendNowReview)
                : t(($) => $.broadcasts.scheduleReview)}
            </Button>
          )}
        </Group>
      </Group>
      {confirmSend.modal}
      {confirmSchedule.modal}
    </>
  )
}
