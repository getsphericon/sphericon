import { createLazyFileRoute } from '@tanstack/react-router'

import { ContactEventsPage } from '../../../../../pages/contacts/detail.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/contacts/$contactId/events')({
  component: ContactEventsPage,
})
