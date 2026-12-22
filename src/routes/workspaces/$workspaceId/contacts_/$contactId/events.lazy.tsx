import { createLazyFileRoute } from '@tanstack/react-router'

import { ContactEventsPage } from '../../../../../pages/contacts/detail.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/contacts_/$contactId/events')({
  component: ContactEventsPage,
})
