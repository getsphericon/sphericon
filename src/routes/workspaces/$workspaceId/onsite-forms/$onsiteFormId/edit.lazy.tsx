import { createLazyFileRoute } from '@tanstack/react-router'

import { OnsiteFormEditorPage } from '../../../../../pages/onsiteForms/editor.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/onsite-forms/$onsiteFormId/edit',
)({
  component: OnsiteFormEditorPage,
})
