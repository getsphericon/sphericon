import { useTranslation } from 'react-i18next'

import type { AutomationChannelFigures, AutomationStep } from '../../generated/site-orval/models.ts'
import { useStepKindLabel } from './stepKinds.ts'

// useStepLabel names a step by its kind, with the subject of an email or the Tag of a tag step.
export function useStepLabel(): (step: AutomationStep) => string {
  const kindLabel = useStepKindLabel()
  return (step) => {
    const detail = stepDetail(step)
    const kind = kindLabel(step.type)
    return detail ? `${kind}: ${detail}` : kind
  }
}

// What a step says beside its kind: an email's subject, a tag step's Tag, a Wait for event's name.
function stepDetail(step: AutomationStep): string {
  switch (step.type) {
    case 'email':
      return step.subject
    case 'wait_for_event':
      return step.name
    case 'apply_tag':
    case 'remove_tag':
      return step.tag
    case 'enroll':
    case 'set_field':
    case 'notify':
    case 'record_opt_out':
    case 'end':
    case 'branch':
    case 'split':
    case 'http':
    case 'sms':
    case 'whatsapp':
    case 'telegram':
    case 'wait':
    case 'wait_until':
      break
  }
  return ''
}

// useReportedStepLabel names a Step of the report by its id (ADR 0122): its place and label in the live
// version, or that the live version no longer holds it.
export function useReportedStepLabel(
  liveSteps: AutomationStep[],
): (stepId: string, channel?: AutomationChannelFigures['channel']) => string {
  const { t } = useTranslation()
  const stepLabel = useStepLabel()
  return (stepId, channel) => {
    const place = liveSteps.findIndex(
      (step) => step.id === stepId && (channel === undefined || step.type === channel),
    )
    const step = liveSteps[place]
    return step === undefined
      ? t(($) => $.automations.stepFigures.notLive)
      : `${place + 1}. ${stepLabel(step)}`
  }
}
