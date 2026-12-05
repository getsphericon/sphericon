import { Button, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { SaveForm } from '../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../forms/showFieldErrors.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteBroadcastsTestSendMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zTestSendBroadcastInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

type TestSendValues = z.input<typeof zTestSendBroadcastInput>

// The test send's own small form (ADR 0203): where the preview goes, an address on email and a
// phone number on SMS, validated by its schema and refused by the server at its field. Telegram has
// none (ADR 0080).
export function TestSendForm({
  path,
  field,
}: {
  path: { workspaceId: string; id: string }
  field: 'email' | 'phone'
}) {
  const { t } = useTranslation()
  const blank: TestSendValues = { [field]: '' }
  const form = useAppForm({
    defaultValues: blank,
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
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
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
