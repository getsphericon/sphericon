import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { SendCapCard } from '#core/console/SendCapCard.tsx'

import type { StaffSendCap } from './generated/staffee-orval/models.ts'
import {
  getStaffWorkspacesClearSendCapMutationOptions,
  getStaffWorkspacesSetSendCapMutationOptions,
} from './generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'

// A Workspace's Send cap (ADR 0067): the most messages it may send per rolling 24 hours across
// all its Integrations, with its sends of the last 24 hours. A Staff member sets, changes or
// removes it; the Workspace only reads it. The page shows this card only on an Instance that has
// Send caps.
export function WorkspaceSendCapCard({
  workspaceId,
  sendCap,
  readOnly,
}: {
  workspaceId: string
  sendCap: StaffSendCap
  readOnly: boolean
}) {
  const { t } = useTranslation('edition')
  const perDay = sendCap.perDay ?? null
  const sent = sendCap.sentLast24h

  return (
    <SendCapCard
      perDay={perDay}
      readOnly={readOnly}
      copy={{
        title: t(($) => $.workspace.sendCap.title),
        summary:
          perDay === null
            ? t(($) => $.workspace.sendCap.none)
            : t(($) => $.workspace.sendCap.value, { perDay }),
        description: t(($) => $.workspace.sendCap.description),
        set: t(($) => $.workspace.sendCap.set),
        change: t(($) => $.workspace.sendCap.change),
        remove: t(($) => $.workspace.sendCap.remove),
        removeTitle: t(($) => $.workspace.sendCap.removeTitle),
        removeDescription: t(($) => $.workspace.sendCap.removeDescription),
        formTitle: t(($) => $.workspace.sendCap.formTitle),
        formDescription: t(($) => $.workspace.sendCap.formDescription),
        saved: t(($) => $.workspace.sendCap.saved),
        removed: t(($) => $.workspace.sendCap.removed),
        unchanged: t(($) => $.workspace.sendCap.unchanged),
        error: t(($) => $.workspace.sendCap.error),
      }}
      save={getStaffWorkspacesSetSendCapMutationOptions()}
      saveVariables={(data) => ({ workspaceId, data })}
      clear={getStaffWorkspacesClearSendCapMutationOptions()}
      clearVariables={{ workspaceId }}
    >
      <Text size="sm">
        {perDay === null
          ? t(($) => $.workspace.sendCap.sent, { sent })
          : t(($) => $.workspace.sendCap.sentOf, { sent, perDay })}
      </Text>
    </SendCapCard>
  )
}
