import { Alert, Button, Stack } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { headerControl } from '../headerControl.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { InboundForm, RegenerateHookUrlButton, SmsCallbackDetails } from './InboundForm.tsx'
import { deliveryNoticesSet, isConnectedSms } from './senderSetup.ts'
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
  if (sender.config.kind === 'connectedSms') {
    doneText =
      sender.config.callbackSetup === 'none'
        ? t(($) => $.settings.integrations.smsCallbacks.none, { provider })
        : t(($) => $.settings.integrations.smsCallbacks.registered, { provider })
  }
  let body
  let actions
  if (!canManage) {
    body = <Alert>{t(($) => $.settings.sendingProviders.setup.noticesPermission)}</Alert>
  } else if (isConnectedSms(sender)) {
    body = <SmsCallbackDetails workspaceId={workspaceId} sender={sender} />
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
    actions = (
      <Button.Group>
        <RegenerateHookUrlButton workspaceId={workspaceId} id={sender.id} telegram={false} />
        {!done && (
          <Button {...headerControl} onClick={() => setLeft(true)}>
            {t(($) => $.settings.integrations.feedback.skip)}
          </Button>
        )}
      </Button.Group>
    )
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
          mode="setting"
        />
      </QueryBoundary>
    )
  }
  return (
    <SetupSection
      title={t(($) => $.settings.sendingProviders.setup.noticesTitle, { name: sender.name })}
      done={done}
      doneText={doneText}
      actions={actions}
    >
      {body}
    </SetupSection>
  )
}
