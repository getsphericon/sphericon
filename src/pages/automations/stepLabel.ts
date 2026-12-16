import type { TFunction } from 'i18next'

import type { AutomationChannelFigures, AutomationStep } from '../../generated/site/types.gen.ts'

// A step by its kind, with the subject of an email or the Tag of a tag step.
export function stepLabel(t: TFunction, step: AutomationStep): string {
  const detail = stepDetail(step)
  const kind = stepKindLabel(t, step.type)
  return detail ? `${kind}: ${detail}` : kind
}

export function stepKindLabel(t: TFunction, type: string): string {
  const kind: Record<AutomationStep['type'], string> = {
    email: t(($) => $.automations.stepEmail),
    telegram: t(($) => $.automations.stepTelegram),
    sms: t(($) => $.automations.stepSms),
    wait: t(($) => $.automations.stepWait),
    wait_until: t(($) => $.automations.stepWaitUntil),
    apply_tag: t(($) => $.automations.stepApplyTag),
    remove_tag: t(($) => $.automations.stepRemoveTag),
    http: t(($) => $.automations.stepHttp),
    end: t(($) => $.automations.stepEnd),
    branch: t(($) => $.automations.stepBranch),
    split: t(($) => $.automations.stepSplit),
    wait_for_event: t(($) => $.automations.stepWaitForEvent),
    enroll: t(($) => $.automations.stepEnroll),
    set_field: t(($) => $.automations.stepSetField),
    notify: t(($) => $.automations.stepNotify),
    record_opt_out: t(($) => $.automations.stepRecordOptOut),
  }
  return Object.entries(kind).find(([key]) => key === type)?.[1] ?? type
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
    case 'telegram':
    case 'wait':
    case 'wait_until':
      break
  }
  return ''
}

// A Step of the report named by its id (ADR 0122): its place and label in the live version, or that
// the live version no longer holds it.
export function reportedStepLabel(
  t: TFunction,
  liveSteps: AutomationStep[],
  { stepId, channel }: { stepId: string; channel?: AutomationChannelFigures['channel'] },
): string {
  const place = liveSteps.findIndex(
    (step) => step.id === stepId && (channel === undefined || step.type === channel),
  )
  const step = liveSteps[place]
  return step === undefined
    ? t(($) => $.automations.stepFigures.notLive)
    : `${place + 1}. ${stepLabel(t, step)}`
}
