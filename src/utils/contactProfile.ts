import { linkOptions } from '@tanstack/react-router'

import { Route as contactRoute } from '../routes/workspaces/$workspaceId/contacts_/$contactId/index.tsx'

// contactProfile is the target of a row about a Contact: its profile, null when the row has no
// Contact (a Suppression or a transactional email to an address no Contact holds).
export function contactProfile(workspaceId: string, contactId: string | null) {
  return contactId === null
    ? null
    : linkOptions({ to: contactRoute.to, params: { workspaceId, contactId } })
}
