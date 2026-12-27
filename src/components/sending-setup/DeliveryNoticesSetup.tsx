import { Alert, Button, Stack } from '@mantine/core'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { SiteIntegrationResource } from '../../generated/site-orval/models.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { DeliveryNoticeStatus, InboundForm, SmsCallbackDetails } from './InboundForm.tsx'
import {
  accountCallbackOf,
  callbackSetupOf,
  deliveryNoticesSet,
  isConnectedSms,
} from './senderSetup.ts'
import { SetupSection } from './SetupSection.tsx'
import { useProviderName } from './useProviderName.ts'

// The delivery notifications of one sender: where its Provider reports bounces and complaints. They
// can be set up or left, and a sender that leaves them still sends, with the warning.
export function DeliveryNoticesSetup({
  workspaceId,
  sender,
  canManage,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  canManage: boolean
}) {
  const { t } = useTranslation()
  const [left, setLeft] = useState(false)
  const done = deliveryNoticesSet(sender)
  const provider = useProviderName(workspaceId, sender.provider)
  let doneText: string = t(($) => $.settings.sendingProviders.setup.noticesDone)
  if (isConnectedSms(sender)) {
    doneText =
      callbackSetupOf(sender) === 'none'
        ? t(($) => $.settings.integrations.smsCallbacks.none, { provider })
        : t(($) => $.settings.integrations.smsCallbacks.registered, { provider })
  }
  const title = t(($) => $.settings.sendingProviders.setup.noticesTitle, { name: sender.name })
  const section = (body: ReactNode) => (
    <SetupSection
      title={title}
      done={done}
      doneText={doneText}
      doneDetails={
        // A sender whose Provider has two addresses shows each one's setup, done or not.
        accountCallbackOf(sender) ? (
          <SmsCallbackDetails workspaceId={workspaceId} sender={sender} />
        ) : (
          <DeliveryNoticeStatus lastReceivedAt={sender.lastDeliveryNoticeAt} />
        )
      }
    >
      {body}
    </SetupSection>
  )
  if (done) {
    return section(null)
  }
  if (!canManage) {
    return section(<Alert>{t(($) => $.settings.sendingProviders.setup.noticesPermission)}</Alert>)
  }
  if (isConnectedSms(sender)) {
    return section(<SmsCallbackDetails workspaceId={workspaceId} sender={sender} />)
  }
  if (left) {
    return section(
      <Stack align="start" gap="xs">
        <Alert color="yellow">{t(($) => $.settings.integrations.feedback.missing)}</Alert>
        <Button variant="default" onClick={() => setLeft(false)}>
          {t(($) => $.settings.integrations.feedback.repair)}
        </Button>
      </Stack>,
    )
  }
  // The form's actions (Skip, Rotate URL) are the section's, in its header.
  return (
    <QueryBoundary
      fallback={section(<BlockSkeleton />)}
      errorTitle={t(($) => $.settings.integrations.loadError)}
    >
      <InboundForm
        workspaceId={workspaceId}
        id={sender.id}
        onClose={() => setLeft(true)}
        onSkip={() => setLeft(true)}
        frame={({ actions, body }) => (
          <SetupSection title={title} done={done} doneText={doneText} actions={actions}>
            {body}
          </SetupSection>
        )}
      />
    </QueryBoundary>
  )
}
