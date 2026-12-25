import { createLazyFileRoute } from '@tanstack/react-router'

import { SegmentDuplicatePage } from '../../../../../pages/segments/resource.tsx'

export const Route = createLazyFileRoute('/workspaces/$workspaceId/segments/$segmentId/duplicate')({
  component: SegmentDuplicatePage,
})
