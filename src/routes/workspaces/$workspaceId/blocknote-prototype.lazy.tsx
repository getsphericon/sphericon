// PROTOTYPE, throwaway: binds the BlockNote editor prototype page.
import { createLazyFileRoute } from '@tanstack/react-router'

import { BlockNotePrototypePage } from '../../../pages/blocknote-prototype/BlockNotePrototypePage.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/blocknote-prototype')({
  component: BlockNotePrototypePage,
})
