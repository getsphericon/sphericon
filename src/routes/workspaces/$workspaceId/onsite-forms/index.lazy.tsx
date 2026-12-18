import { createLazyFileRoute } from '@tanstack/react-router'

import { OnsiteFormsListPage } from '../../../../pages/onsiteForms/list.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/onsite-forms/')({
  component: OnsiteFormsListPage,
})
