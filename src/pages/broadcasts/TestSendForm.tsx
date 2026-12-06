import { Button, Group, Popover, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteBroadcastsTestSendMutation,
  siteUserGetMeOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { zTestSendBroadcastInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

type TestSendValues = z.input<typeof zTestSendBroadcastInput>

// The test send opens from the editor's action row as a button, so the row holds buttons only and
// reads the same on email and SMS; its form is in the dropdown. A test sends the saved Broadcast,
// so the button waits while the editor holds changes, as Send now does. The dropdown stays mounted
// while closed (`keepMounted`), so a typed address and the last result are there when it reopens.
export function TestSend({
  path,
  field,
  disabled,
}: {
  path: { workspaceId: string; id: string }
  field: 'email' | 'phone'
  disabled: boolean
}) {
  const { t } = useTranslation()
  return (
    <Popover position="top-start" width={360} withArrow shadow="md" trapFocus keepMounted>
      <Popover.Target>
        <Button variant="default" disabled={disabled}>
          {t(($) => $.broadcasts.testSendOpen)}
        </Button>
      </Popover.Target>
      <Popover.Dropdown>
        <TestSendForm path={path} field={field} />
      </Popover.Dropdown>
    </Popover>
  )
}

// The test send's own small form (ADR 0203): where the preview goes, an address on email and a
// phone number on SMS, validated by its schema and refused by the server at its field. Telegram has
// none (ADR 0080). A test usually goes to its author, so the address starts as the signed-in
// User's; a User has no phone, so the number starts empty.
function TestSendForm({
  path,
  field,
}: {
  path: { workspaceId: string; id: string }
  field: 'email' | 'phone'
}) {
  const { t } = useTranslation()
  const me = useSuspenseQuery(siteUserGetMeOptions()).data
  const start: TestSendValues = field === 'email' ? { email: me.email } : { phone: '' }
  const form = useAppForm({
    defaultValues: start,
    validators: { onChange: zTestSendBroadcastInput },
    onSubmit: ({ value }) => send(value),
  })
  const mutation = useResourceMutation({
    mutation: siteBroadcastsTestSendMutation(),
    successMessage:
      field === 'phone'
        ? t(($) => $.notifications.testTextSent)
        : t(($) => $.notifications.testSent),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    form,
  })
  function send(value: TestSendValues) {
    mutation.mutate({ path, body: value })
  }
  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack gap={4}>
        <Group gap="xs" align="flex-end" wrap="nowrap">
          {field === 'email' ? (
            <form.AppField name="email">
              {(f) => (
                <f.TextField type="email" label={t(($) => $.broadcasts.testSendEmailLabel)} />
              )}
            </form.AppField>
          ) : (
            <form.AppField name="phone">
              {(f) => (
                <f.TextField
                  type="tel"
                  label={t(($) => $.broadcasts.testSendPhoneLabel)}
                  description={t(($) => $.broadcasts.testSendPhoneHint)}
                />
              )}
            </form.AppField>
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
    </SaveForm>
  )
}
