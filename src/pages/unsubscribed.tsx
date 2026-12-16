import { Anchor, Card, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { CenteredLayout } from '../components/CenteredLayout.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { useUnsubscribeCopy } from '../hooks/useUnsubscribeCopy.ts'
import { Route as unsubscribedRoute } from '../routes/unsubscribed.tsx'

// Public confirmation page the unsubscribe endpoint (/e/u/{token}) redirects to
// after recording the opt-out. The backend passes the deliberate "unsubscribe
// from everything" escalation as the `all` search param (a full URL it built), so
// nothing here constructs a tracking path.
export function UnsubscribedPage() {
  const { t } = useTranslation()
  const { all, channel, topic } = unsubscribedRoute.useSearch()
  const copy = useUnsubscribeCopy(channel)

  return (
    <CenteredLayout maw={460} align="center">
      <Card withBorder w="100%" padding="xl">
        <Stack align="center" gap="sm">
          <PageHeader title={t(($) => $.unsubscribed.title)} />
          <Text c="dimmed" ta="center">
            {topic ? t(($) => $.unsubscribed.bodyTopic, { topic }) : copy.done}
          </Text>
          {all ? (
            <Anchor href={all} size="sm" mt="md">
              {copy.all}
            </Anchor>
          ) : null}
        </Stack>
      </Card>
    </CenteredLayout>
  )
}
