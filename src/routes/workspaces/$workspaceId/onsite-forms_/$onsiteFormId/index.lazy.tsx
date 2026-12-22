import { createLazyFileRoute } from '@tanstack/react-router'

import { OnsiteFormDetailPage } from '../../../../../pages/onsiteForms/detail.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/')({
  component: OnsiteFormDetailPage,
})
