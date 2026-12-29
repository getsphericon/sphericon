import { createLazyFileRoute } from '@tanstack/react-router'

import { ContactMessagesPage } from '../../../../../pages/contacts/detail.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/contacts_/$contactId/messages')({
  component: ContactMessagesPage,
})
