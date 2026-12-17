import { Alert, Button, Group, Stack, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { InboundForm, TwilioFeedbackDetails } from './InboundModal.tsx'

export function SenderFeedbackStep({
  workspaceId,
  sender,
  onDone,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  onDone: (sender: SiteIntegrationResource) => void
}) {
  const { t } = useTranslation()
  const { config } = sender
  const twilio = config.kind === 'connectedSms' && sender.provider === 'twilio'
  const manualEmail =
    sender.channel === 'email' && sender.provider !== 'inbox' && sender.inbound === null
  const finish = () => onDone(sender)
  if (manualEmail) {
    return (
      <Stack>
        <Title order={3}>{t(($) => $.settings.integrations.feedback.title)}</Title>
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.integrations.loadError)}
        >
          <InboundForm
            workspaceId={workspaceId}
            id={sender.id}
            onClose={finish}
            onSaved={onDone}
            onSkip={onDone}
          />
        </QueryBoundary>
      </Stack>
    )
  }
  return (
    <Stack>
      {twilio &&
        (config.callbacksSet ? (
          <Alert color="green">{t(($) => $.settings.integrations.feedback.registered)}</Alert>
        ) : (
          <TwilioFeedbackDetails sender={sender} />
        ))}
      <Group justify="flex-end">
        <Button onClick={finish}>{t(($) => $.settings.integrations.feedback.continue)}</Button>
      </Group>
    </Stack>
  )
}
