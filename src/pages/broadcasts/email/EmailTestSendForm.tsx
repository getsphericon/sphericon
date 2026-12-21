import { Box, Button, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteTestSendEmailBroadcastInput as zSiteTestSendEmailBroadcastInput } from '../../../generated/site-orval/forms.ts'
import type { TestSendSender } from '../../../generated/site-orval/models.ts'
import { useSiteEmailBroadcastsTestSend } from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteUserGetMeSuspenseQueryOptions } from '../../../generated/site-orval/site-user/site-user.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

type EmailTestSendValues = z.input<typeof zSiteTestSendEmailBroadcastInput>

// An email Broadcast's test send form (ADR 0203, ADR 0210): the address the preview goes to,
// validated by its schema and refused by the server at its field. A test usually goes to its
// author, so the address starts as the signed-in User's. The send answers the address it went out
// from, or that a Test inbox captured it; the System sender's hint shows only when the System
// sender made the send (ADR 0256).
export function EmailTestSendForm({
  path,
}: {
  path: { workspaceId: string; broadcastId: string }
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const me = useSuspenseQuery(getSiteUserGetMeSuspenseQueryOptions()).data
  const start: EmailTestSendValues = { email: me.email }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: zSiteTestSendEmailBroadcastInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value)),
    },
  })
  const mutation = useSiteEmailBroadcastsTestSend({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.testSent)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastSendErrorTitle),
          form,
        ),
    },
  })
  async function send(value: EmailTestSendValues) {
    await mutation.mutateAsync({
      workspaceId: path.workspaceId,
      broadcastId: path.broadcastId,
      data: value,
    })
  }
  const sentFrom: Record<TestSendSender, (from: string) => string> = {
    system: (from) => t(($) => $.broadcasts.testSendFromSystem, { from }),
    integration: (from) => t(($) => $.broadcasts.testSendFrom, { from }),
  }
  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack gap={4}>
        <form.AppField name="email">
          {(f) => (
            <f.TextField
              type="email"
              label={t(($) => $.broadcasts.testSendEmailLabel)}
              inputContainer={(input) => (
                <Group gap="xs" wrap="nowrap">
                  <Box flex={1}>{input}</Box>
                  <Button type="submit" variant="default" loading={mutation.isPending}>
                    {t(($) => $.broadcasts.testSendButton)}
                  </Button>
                </Group>
              )}
            />
          )}
        </form.AppField>
        {mutation.data && (
          <Text size="sm" c="dimmed">
            {mutation.data.captured
              ? t(($) => $.broadcasts.testSendCaptured)
              : sentFrom[mutation.data.sender](mutation.data.from)}
          </Text>
        )}
      </Stack>
    </SaveForm>
  )
}
