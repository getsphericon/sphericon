import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { getSiteMembershipsListQueryOptions } from '../generated/site-orval/site-memberships/site-memberships.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'

// The options of a Notify's Members picker (a Rule's Action and an Automation's Step): the
// Workspace's Members, and each one the Notify still names who is no longer in the list, shown as a
// Member who left until the Notify is saved without them. A departed Member is told only once the
// list is read: until then every Member would read as departed.
export function useNotifyMembers(chosen: readonly string[] | undefined) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const members = useQuery(getSiteMembershipsListQueryOptions(workspaceId))
  const current = (members.data ?? []).map((member) => ({
    value: member.id,
    label: `${member.name} (${member.email})`,
  }))
  const departed = members.isSuccess
    ? (chosen ?? [])
        .filter((id) => !current.some((option) => option.value === id))
        .map((id) => ({ value: id, label: t(($) => $.rules.notify.departed) }))
    : []
  return [...current, ...departed]
}
