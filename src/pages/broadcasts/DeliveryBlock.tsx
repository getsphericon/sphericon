import { Button, Divider, Group, Stack, Text, TextInput } from '@mantine/core'
import { IconSend } from '@tabler/icons-react'
import { useQueryClient } from '@tanstack/react-query'
import type { QueryKey } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import {
  siteBroadcastsReviewOptions,
  siteBroadcastsTestSendMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ScheduleBroadcastInput,
  SiteBroadcastResource,
} from '../../generated/site/types.gen.ts'
import { zTestSendBroadcastInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import type { ResourceEditor } from '../../resources/defineResource.tsx'
import { useSchemaForm } from '../../resources/schemaForm.ts'
import { Route as broadcastsReportRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/report.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { BROADCAST_FORM_ID, useBroadcastChecklist } from './broadcastChecklist.ts'
import type { BroadcastValues } from './broadcastEditor.ts'
import { DeliveryConfirmation } from './DeliveryConfirmation.tsx'

// A confirmation opens for the moment it goes out: the one chosen for Schedule, the one it opened at
// for Send now, which the Sending window is read at. The review it shows is read just before it
// opens, so it drops no earlier read of its own.
function readBefore(): QueryKey[] {
  return []
}

// The operations of a Broadcast's editor session that deliver it.
export type BroadcastDelivery = 'SEND' | 'SCHEDULE'

// The row of actions at the end of a Broadcast's edit page (docs/standards/ui.md, "Page header"):
// the test send at the left, Save and the one way a draft goes out at the right, Send now or
// Schedule as the checklist's Send row says. That button is never disabled (docs/standards/ui.md,
// "Disabled actions"): it delivers the saved content, so an edit is saved first, and a form that
// does not save, or a Schedule whose time form does not validate, shows why in the checklist
// instead. Its review (ADR 0132) is then read afresh, before its confirmation opens: a draft the
// server would not deliver (one with no audience, ADR 0202) is refused there, at its field, and the
// confirmation does not open (ADR 0203). The confirmation shows the review and the Recipients it
// would take now (ADR 0149), on SMS with the share the Sending window would hold at the moment it
// goes out (ADR 0134), and delivers once that is confirmed. A test goes to an address on email and
// to a phone number on SMS; Telegram has none (ADR 0080).
export function DeliveryBlock({
  broadcast,
  editor,
}: {
  broadcast: SiteBroadcastResource
  editor: ResourceEditor<BroadcastDelivery, BroadcastValues>
}) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { workspaceId } = workspaceRoute.useParams()
  const { mode, schedule, refuse } = useBroadcastChecklist()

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

  const confirmSend = useReviewModal<string>(
    t(($) => $.broadcasts.sendConfirm.title),
    readBefore,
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
    readBefore,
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

  // The review is read afresh before its confirmation opens; a refusal shows at its field.
  const confirm = async (
    operation: BroadcastDelivery,
    at: string,
    modal: { open: (at: string) => void },
  ) => {
    try {
      await queryClient.query({ ...siteBroadcastsReviewOptions({ path }), staleTime: 0 })
    } catch (error) {
      editor.refuse(operation, error)
      refuse()
      return
    }
    modal.open(at)
  }

  const review = async () => {
    if (editor.dirty && (await editor.save()) !== 'success') {
      refuse()
      return
    }
    if (mode === 'now') {
      await confirm('SEND', new Date().toISOString(), confirmSend)
      return
    }
    schedule.onSubmit(({ scheduledAt }) => {
      void confirm('SCHEDULE', scheduledAt, confirmSchedule)
    }, refuse)()
  }

  const testSend =
    broadcast.channel === 'telegram' ? null : (
      <TestSendForm path={path} field={broadcast.channel === 'sms' ? 'phone' : 'email'} />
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
              {mode === 'now'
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

// The test send's own small form (ADR 0203): where the preview goes, an address on email and a
// phone number on SMS, validated by its schema and refused by the server at its field.
function TestSendForm({
  path,
  field,
}: {
  path: { workspaceId: string; id: string }
  field: 'email' | 'phone'
}) {
  const { t } = useTranslation()
  const form = useSchemaForm(zTestSendBroadcastInput, { [field]: '' })
  const mutation = useResourceMutation({
    mutation: siteBroadcastsTestSendMutation(),
    successMessage:
      field === 'phone'
        ? t(($) => $.notifications.testTextSent)
        : t(($) => $.notifications.testSent),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    handleError: (error) => form.showFieldErrors(error) === undefined,
  })
  return (
    <form noValidate onSubmit={form.onSubmit((body) => mutation.mutate({ path, body }))}>
      <Stack gap={4}>
        <Group gap="xs" align="flex-end" wrap="nowrap">
          {field === 'email' ? (
            <TextInput
              type="email"
              label={t(($) => $.broadcasts.testSendEmailLabel)}
              {...form.getInputProps('email')}
            />
          ) : (
            <TextInput
              type="tel"
              label={t(($) => $.broadcasts.testSendPhoneLabel)}
              description={t(($) => $.broadcasts.testSendPhoneHint)}
              {...form.getInputProps('phone')}
            />
          )}
          <Button type="submit" variant="default" loading={mutation.isPending}>
            {t(($) => $.broadcasts.testSendButton)}
          </Button>
        </Group>
        {mutation.data && field === 'email' && (
          <Text size="sm" c="dimmed">
            {mutation.data.captured
              ? t(($) => $.broadcasts.testSendCaptured)
              : t(($) => $.broadcasts.testSendFrom, { from: mutation.data.from ?? '' })}
          </Text>
        )}
      </Stack>
    </form>
  )
}
