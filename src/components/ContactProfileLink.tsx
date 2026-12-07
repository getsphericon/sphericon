import { contactProfile } from '../utils/contactProfile.ts'
import { RowLink } from './RowLink.tsx'

// ContactProfileLink is a row's name as the link to its Contact's profile (RowLink).
export function ContactProfileLink({
  workspaceId,
  contactId,
  children,
}: {
  workspaceId: string
  contactId: string | null
  children: string
}) {
  return <RowLink link={contactProfile(workspaceId, contactId)}>{children}</RowLink>
}
