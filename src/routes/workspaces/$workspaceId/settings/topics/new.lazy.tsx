import { createLazyFileRoute } from '@tanstack/react-router'

import { NewTopicModal } from '../../../../../pages/topics/TopicModal.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/settings/topics/new')({
  component: NewTopicModal,
})
