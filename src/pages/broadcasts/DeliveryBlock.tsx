import { Button, Divider, Group, Text, TextInput } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { siteBroadcastsTestSendMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteBroadcastResource,
  ScheduleBroadcastInput,
} from '../../generated/site/types.gen.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import type { ResourceEditor } from '../../resources/defineResource.tsx'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { DeliveryConfirmation } from './DeliveryConfirmation.tsx'

// The operations of a Broadcast's editor session that deliver it.
export type BroadcastDelivery = 'SEND' | 'SCHEDULE'

// Send now, schedule and test send for a loaded Broadcast. Sending and scheduling run through the
// editor's session: they deliver the saved content, so they wait for a pending Save and for the
// form's unsaved edits to be saved, and are only possible for drafts. Test send works for any
// status of an email Broadcast, to an address, and of an SMS one, to a phone number: Telegram has
// none, so its action is not offered (ADR 0080). Schedule and Send now each first show the
// Recipients it would take now (ADR 0149), on SMS with the share the Sending window would hold at
// the moment it goes out (ADR 0134), and its review (ADR 0132), and deliver once that is confirmed.
export function DeliveryBlock({
  broadcast,
  editor,
}: {
  broadcast: SiteBroadcastResource
  editor: ResourceEditor<BroadcastDelivery>
}) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { workspaceId } = workspaceRoute.useParams()
  const [scheduledAt, setScheduledAt] = useState('')
  // The moment Send now's confirmation opened: the Sending window is read at it.
  const [sendingAt, setSendingAt] = useState('')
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

  const confirmSend = useActionModal(
    t(($) => $.broadcasts.sendConfirm.title),
    (close) => (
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

  const confirmSchedule = useActionModal(
    t(($) => $.broadcasts.scheduleConfirm.title),
    (close) => (
      <DeliveryConfirmation
        broadcast={broadcast}
        scheduledAt={new Date(scheduledAt).toISOString()}
        confirmLabel={t(($) => $.broadcasts.scheduleConfirm.confirm)}
        onCancel={close}
        onConfirm={() => {
          close()
          void deliver('SCHEDULE', { scheduledAt: new Date(scheduledAt).toISOString() })
        }}
      />
    ),
  )

  const testSendMutation = useResourceMutation({
    mutation: siteBroadcastsTestSendMutation(),
    successMessage:
      broadcast.channel === 'sms'
        ? t(($) => $.notifications.testTextSent)
        : t(($) => $.notifications.testSent),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
  })

  return (
    <>
      <Divider label={t(($) => $.broadcasts.deliveryLabel)} />
      <Text size="sm" c="dimmed">
        {t(($) => $.broadcasts.deliveryHint)}
      </Text>
      {editor.dirty && broadcast.status === 'draft' && (
        <Text size="sm" c="dimmed">
          {t(($) => $.broadcasts.deliveryUnsaved)}
        </Text>
      )}
      <Group align="flex-end">
        <Button
          color="teal"
          disabled={!editor.can('SEND')}
          loading={editor.operation === 'SEND'}
          onClick={() => {
            setSendingAt(new Date().toISOString())
            confirmSend.open()
          }}
        >
          {t(($) => $.broadcasts.sendNow)}
        </Button>
        <TextInput
          type="datetime-local"
          label={t(($) => $.broadcasts.scheduleLabel)}
          value={scheduledAt}
          onChange={(e) => setScheduledAt(e.currentTarget.value)}
        />
        <Button
          variant="light"
          disabled={!editor.can('SCHEDULE') || scheduledAt === ''}
          loading={editor.operation === 'SCHEDULE'}
          onClick={confirmSchedule.open}
        >
          {t(($) => $.broadcasts.schedule)}
        </Button>
      </Group>
      {confirmSend.modal}
      {confirmSchedule.modal}

      {broadcast.channel === 'email' && (
        <>
          <Group align="flex-end">
            <TextInput
              type="email"
              label={t(($) => $.broadcasts.testSendEmailLabel)}
              value={testTo}
              onChange={(e) => setTestTo(e.currentTarget.value)}
            />
            <Button
              variant="default"
              disabled={testTo === ''}
              loading={testSendMutation.isPending}
              onClick={() => testSendMutation.mutate({ path, body: { email: testTo } })}
            >
              {t(($) => $.broadcasts.testSendButton)}
            </Button>
          </Group>
          {testSendMutation.data && (
            <Text size="sm" c="dimmed">
              {testSendMutation.data.captured
                ? t(($) => $.broadcasts.testSendCaptured)
                : t(($) => $.broadcasts.testSendFrom, { from: testSendMutation.data.from ?? '' })}
            </Text>
          )}
        </>
      )}
      {broadcast.channel === 'sms' && (
        <Group align="flex-end">
          <TextInput
            type="tel"
            label={t(($) => $.broadcasts.testSendPhoneLabel)}
            description={t(($) => $.broadcasts.testSendPhoneHint)}
            value={testTo}
            onChange={(e) => setTestTo(e.currentTarget.value)}
          />
          <Button
            variant="default"
            disabled={testTo === ''}
            loading={testSendMutation.isPending}
            onClick={() => testSendMutation.mutate({ path, body: { phone: testTo } })}
          >
            {t(($) => $.broadcasts.testSendButton)}
          </Button>
        </Group>
      )}
    </>
  )
}
