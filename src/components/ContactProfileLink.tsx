import type { MouseEvent } from 'react'

import { Route as contactRoute } from '../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { AnchorLink } from './RouterLink.tsx'

export function ContactProfileLink({
  workspaceId,
  contactId,
  children,
}: {
  workspaceId: string
  contactId: string | null
  children: string
}) {
  if (!contactId) {
    return children
  }
  return (
    <AnchorLink
      inherit
      c="inherit"
      fw={500}
      underline="never"
      to={contactRoute.to}
      params={{ workspaceId, contactId }}
      onClick={(event: MouseEvent) => event.stopPropagation()}
    >
      {children}
    </AnchorLink>
  )
}
