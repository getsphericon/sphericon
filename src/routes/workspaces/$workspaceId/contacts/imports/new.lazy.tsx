import { createLazyFileRoute } from '@tanstack/react-router'

import { NewContactImportModal } from '../../../../../pages/contacts/importUpload.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/contacts/imports/new')({
  component: NewContactImportModal,
})
