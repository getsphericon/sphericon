import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { EnrollmentProgressState } from '../generated/site-orval/models.ts'
import { StatusIndicator } from './StatusIndicator.tsx'
import type { StatusType } from './StatusIndicator.tsx'

const TYPES: Record<EnrollmentProgressState, StatusType> = {
  active: 'inProgress',
  completed: 'success',
  goal_reached: 'success',
  exited: 'stopped',
  failed: 'error',
}

// Where an Enrollment is on its way through the Automation; `details` say why it ended and when.
export function EnrollmentStatus({
  progressState,
  details,
}: {
  progressState: EnrollmentProgressState
  details?: readonly ReactNode[]
}) {
  const { t } = useTranslation()
  return (
    <StatusIndicator type={TYPES[progressState]} {...(details && { details })}>
      {t(($) => $.automations.enrollmentStatus[progressState])}
    </StatusIndicator>
  )
}
