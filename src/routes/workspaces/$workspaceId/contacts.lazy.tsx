import { createLazyFileRoute } from '@tanstack/react-router'

import { PrototypeContactsList } from '../../../pages/contacts/prototype-list/index.tsx'

// PROTOTYPE: the real page is pages/contacts/list.tsx.
export const Route = createLazyFileRoute('/workspaces/$workspaceId/contacts')({
  component: PrototypeContactsList,
})
