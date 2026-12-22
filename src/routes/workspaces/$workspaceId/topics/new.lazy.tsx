import { createLazyFileRoute } from '@tanstack/react-router'

import { NewTopicModal } from '../../../../pages/topics/TopicModal.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/topics/new')({
  component: NewTopicModal,
})
