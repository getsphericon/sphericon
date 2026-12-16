import { createLazyFileRoute } from '@tanstack/react-router'

import { EnrollmentPage } from '../../../../../../pages/automations/Enrollment.tsx'

export const Route = createLazyFileRoute(
  '/workspaces/$workspaceId/automations/$automationId/enrollments/$enrollmentId',
)({ component: EnrollmentPage })
