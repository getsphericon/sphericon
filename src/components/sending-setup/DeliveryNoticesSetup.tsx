import { Alert, Button, Stack } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { InboundForm, TwilioFeedbackDetails } from './InboundModal.tsx'
import { deliveryNoticesSet } from './senderSetup.ts'
import { SetupSection } from './SetupSection.tsx'

// The delivery notifications of one sender: where its Provider reports bounces and complaints. They
// can be set up or left, and a sender that leaves them still sends, with the warning.
export function DeliveryNoticesSetup({
  workspaceId,
  sender,
  canManage,
  headingOrder,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  canManage: boolean
  headingOrder: 2 | 3
}) {
  const { t } = useTranslation()
  const [left, setLeft] = useState(false)
  const done = deliveryNoticesSet(sender)
  const twilio = sender.config.kind === 'connectedSms'
  let body
  if (!canManage) {
    body = <Alert>{t(($) => $.settings.sendingProviders.setup.noticesPermission)}</Alert>
  } else if (twilio) {
    body = <TwilioFeedbackDetails sender={sender} />
  } else if (left) {
    body = (
      <Stack align="start" gap="xs">
        <Alert color="yellow">{t(($) => $.settings.integrations.feedback.missing)}</Alert>
        <Button variant="default" onClick={() => setLeft(false)}>
          {t(($) => $.settings.integrations.feedback.repair)}
        </Button>
      </Stack>
    )
  } else {
    body = (
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.integrations.loadError)}
      >
        <InboundForm
          workspaceId={workspaceId}
          id={sender.id}
          onClose={() => setLeft(true)}
          onSaved={() => undefined}
          onSkip={() => setLeft(true)}
        />
      </QueryBoundary>
    )
  }
  return (
    <SetupSection
      title={t(($) => $.settings.sendingProviders.setup.noticesTitle, { name: sender.name })}
      headingOrder={headingOrder}
      done={done}
      doneText={
        twilio
          ? t(($) => $.settings.integrations.feedback.registered)
          : t(($) => $.settings.sendingProviders.setup.noticesDone)
      }
    >
      {body}
    </SetupSection>
  )
}
