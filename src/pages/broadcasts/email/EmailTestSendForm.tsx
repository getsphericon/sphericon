import { Box, Button, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  siteEmailBroadcastsTestSendMutation,
  siteUserGetMeOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { TestSendSender } from '../../../generated/site/types.gen.ts'
import { zSiteTestSendEmailBroadcastInput } from '../../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'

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
  const { t } = useTranslation()
  const me = useSuspenseQuery(siteUserGetMeOptions()).data
  const start: EmailTestSendValues = { email: me.email }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: zSiteTestSendEmailBroadcastInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, send(value)),
    },
  })
  const mutation = useResourceMutation({
    mutation: siteEmailBroadcastsTestSendMutation(),
    successMessage: t(($) => $.notifications.testSent),
    errorTitle: t(($) => $.alerts.broadcastSendErrorTitle),
    form,
  })
  async function send(value: EmailTestSendValues) {
    await mutation.mutateAsync({ path, body: value })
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
