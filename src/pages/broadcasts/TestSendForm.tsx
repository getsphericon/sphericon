import { Button, Group, Popover, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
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

// The test send opens from the editor's action row as a button, so the row holds buttons only and
// reads the same on every Channel that has one; the Channel's own form (where the preview goes) is
// in the dropdown. A test sends the saved Broadcast, so the button waits while the editor holds
// changes, as Send now does. The dropdown stays mounted while closed (`keepMounted`), so a typed
// address and the last result are there when it reopens.
export function TestSend({ disabled, children }: { disabled: boolean; children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <Popover position="top-start" width={360} withArrow shadow="md" trapFocus keepMounted>
      <Popover.Target>
        <Button variant="default" disabled={disabled}>
          {t(($) => $.broadcasts.testSendOpen)}
        </Button>
      </Popover.Target>
      <Popover.Dropdown>{children}</Popover.Dropdown>
    </Popover>
  )
}

type EmailTestSendValues = z.input<typeof zTestSendBroadcastInput>

// An email Broadcast's test send form (ADR 0203): the address the preview goes to, validated by its
// schema and refused by the server at its field. A test usually goes to its author, so the address
// starts as the signed-in User's.
export function EmailTestSendForm({ path }: { path: { workspaceId: string; id: string } }) {
  const { t } = useTranslation()
  const me = useSuspenseQuery(siteUserGetMeOptions()).data
  const start: EmailTestSendValues = { email: me.email }
  const form = useAppForm({
    defaultValues: start,
    validators: { onChange: zTestSendBroadcastInput },
    onSubmit: ({ value }) => send(value),
  })
  const mutation = useResourceMutation({
    mutation: siteBroadcastsTestSendMutation(),
    successMessage: t(($) => $.notifications.testSent),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    form,
  })
  function send(value: EmailTestSendValues) {
    mutation.mutate({ path, body: value })
  }
  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack gap={4}>
        <Group gap="xs" align="flex-end" wrap="nowrap">
          <form.AppField name="email">
            {(f) => <f.TextField type="email" label={t(($) => $.broadcasts.testSendEmailLabel)} />}
          </form.AppField>
          <Button type="submit" variant="default" loading={mutation.isPending}>
            {t(($) => $.broadcasts.testSendButton)}
          </Button>
        </Group>
        {mutation.data && (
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
