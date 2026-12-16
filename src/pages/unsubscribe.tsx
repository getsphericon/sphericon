import { Alert, Button, Card, Stack, Text } from '@mantine/core'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { CenteredLayout } from '../components/CenteredLayout.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { sitePublicUnsubscribesPerformMutation } from '../generated/site/@tanstack/react-query.gen.ts'
import type { IntegrationChannel } from '../generated/site/types.gen.ts'
import { useUnsubscribeCopy } from '../hooks/useUnsubscribeCopy.ts'
import { Route as unsubscribeRoute } from '../routes/unsubscribe.tsx'
import { Route as doneRoute } from '../routes/unsubscribed.tsx'

// Public unsubscribe confirmation page (ADR 0012 / RFC 8058). The GET
// /e/u/{token} endpoint redirects here and records nothing — the opt-out happens
// only when the user presses Confirm, which performs it through the site API. This
// keeps GET safe so email link scanners can't unsubscribe anyone. The mailbox
// provider's one-click POST keeps using POST /e/u/{token}.
export function UnsubscribePage() {
  const { token, all, channel, topic, test } = unsubscribeRoute.useSearch()
  return <Unsubscribe token={token} all={all} channel={channel} topic={topic} test={test} />
}

export function Unsubscribe({
  token,
  all,
  channel,
  topic,
  test,
}: {
  token: string
  all?: string | undefined
  channel?: IntegrationChannel | undefined
  // The name of the Topic the link leaves (ADR 0276): the page says it, and its button leaves it.
  topic?: string | undefined
  // The link is a Test send's or a Preview's (ADR 0256): nothing is changed, so there is nothing to confirm.
  test?: boolean | undefined
}) {
  const { t } = useTranslation()
  const copy = useUnsubscribeCopy(channel)
  const navigate = useNavigate()
  const mutation = useMutation({
    ...sitePublicUnsubscribesPerformMutation(),
    onSuccess: async () =>
      navigate({ to: doneRoute.to, search: { all, channel, topic }, replace: true }),
  })

  let asking = topic ? t(($) => $.unsubscribe.bodyTopic, { topic }) : copy.ask
  if (test) {
    asking = t(($) => $.unsubscribe.testLink)
  }

  const confirm = () => mutation.mutate({ path: { token } })

  return (
    <CenteredLayout maw={460} align="center">
      <Card withBorder w="100%" padding="xl">
        <Stack align="center" gap="md">
          <PageHeader title={t(($) => $.unsubscribe.title)} />
          <Text c="dimmed" ta="center">
            {asking}
          </Text>
          {mutation.isError ? (
            <Alert color="red" title={t(($) => $.unsubscribe.errorTitle)} w="100%">
              {t(($) => $.unsubscribe.errorBody)}
            </Alert>
          ) : null}
          {test ? null : (
            <Button onClick={confirm} loading={mutation.isPending}>
              {t(($) => $.unsubscribe.confirm)}
            </Button>
          )}
        </Stack>
      </Card>
    </CenteredLayout>
  )
}
