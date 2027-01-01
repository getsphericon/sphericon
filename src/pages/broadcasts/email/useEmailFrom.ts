import { isBuiltIn } from '../../../components/sending-setup/senderSetup.ts'
import { formatMailbox } from '../../../utils/emailAddress.ts'
import { useBroadcastSender } from '../useBroadcastSender.ts'
import { useEmailSendingDomains } from './useEmailSendingDomains.ts'

// The From an email goes out with, of a Broadcast or of a series' issues: the Integration, the name and
// address written over its own, and whether their domain is verified. `summary`, `done` and `warn` are
// the From row's.
export function useEmailFrom({
  workspaceId,
  integrationId,
  fromName,
  fromEmail,
}: {
  workspaceId: string
  integrationId: string | null
  fromName: string
  fromEmail: string
}) {
  const sender = useBroadcastSender('email', integrationId)
  const config = sender.selected?.config
  // The Test inbox takes any From and delivers nothing outside sphericon (ADR 0233).
  const throughInbox = sender.selected !== undefined && isBuiltIn(sender.selected)
  const senderFrom = config?.kind === 'generic' ? config : undefined
  const effectiveEmail = fromEmail || (senderFrom?.address ?? '')
  const effectiveName = fromName || (senderFrom?.values.fromName ?? '')
  const verification = useEmailSendingDomains(
    workspaceId,
    effectiveEmail,
    sender.resolved && !throughInbox,
  )
  const override = fromEmail !== '' || fromName !== ''
  return {
    sender,
    verification,
    summary:
      override && effectiveEmail && !sender.warn
        ? `${formatMailbox(effectiveName, effectiveEmail)} · ${sender.summary}`
        : sender.summary,
    done: sender.done,
    warn: sender.warn || verification.unverified || verification.noDomain,
  }
}
