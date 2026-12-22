import { createLazyFileRoute } from '@tanstack/react-router'

import { ContactChannelsPage } from '../../../../../pages/contacts/detail.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/contacts_/$contactId/channels')({
  component: ContactChannelsPage,
})
