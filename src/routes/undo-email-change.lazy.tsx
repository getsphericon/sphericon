import { createLazyFileRoute } from '@tanstack/react-router'

import { UndoEmailChangePage } from '../pages/auth/undo-email-change.tsx'

export const Route = createLazyFileRoute('/undo-email-change')({
  component: UndoEmailChangePage,
})
