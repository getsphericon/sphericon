import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { AuditCredential } from '../generated/site-orval/models.ts'
import type { AuditCredential as StaffAuditCredential } from '../generated/staffee-orval/models.ts'

// CredentialNote names what an Audit entry's actor acted with when it was not their own session
// (ADR 0132): an Agent connection by its client's self-declared name and host (or that it declared none),
// a Personal token by its name. The Workspace's API token is the actor itself and needs no note. The
// workspace's Audit log and the Staff console's show it alike.
export function CredentialNote({
  credential,
}: {
  credential: AuditCredential | StaffAuditCredential
}) {
  const { t } = useTranslation()
  let note: string | null = null
  switch (credential.kind) {
    case 'session':
    case 'api_token':
      break
    case 'personal_token':
      note = t(($) => $.settings.auditLog.viaPersonalToken, { name: credential.tokenName ?? '' })
      break
    case 'agent_connection':
      note = credential.clientHost
        ? t(($) => $.settings.auditLog.viaAgentConnection, {
            client: credential.clientName ?? '',
            host: credential.clientHost,
          })
        : t(($) => $.settings.auditLog.viaAgentConnectionNoHost, {
            client: credential.clientName ?? '',
          })
      break
  }
  return note ? (
    <Text size="xs" c="dimmed">
      {note}
    </Text>
  ) : null
}
