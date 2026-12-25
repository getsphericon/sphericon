// PROTOTYPE, never merged. The Workspace's real Contacts, with the invented Channels added.
import { useQuery } from '@tanstack/react-query'

import { getSiteContactsListQueryOptions } from '../../../generated/site-orval/site-contacts/site-contacts.ts'
import { Route as contactsRoute } from '../../../routes/workspaces/$workspaceId/contacts.tsx'
import { withStates } from './data.ts'
import type { ProtoContact } from './data.ts'

export function useProtoContacts(): ProtoContact[] {
  const { workspaceId } = contactsRoute.useParams()
  const { data } = useQuery(
    getSiteContactsListQueryOptions(workspaceId, { page: 1, pageSize: 100 }),
  )
  return (data?.items ?? []).map((contact) => withStates(contact))
}
