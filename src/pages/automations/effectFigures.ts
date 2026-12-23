import { mapValues } from 'es-toolkit'
import type { TFunction } from 'i18next'

import type { AutomationReport } from '../../generated/site-orval/models.ts'

// The four kinds of Step that send nothing and that the report counts: what each did, and what it
// skipped by reason.
export type EffectStep = {
  stepId: string
  done: number
  skippedTotal: number
} & (
  | { kind: 'set_field'; skipped: AutomationReport['setFieldSteps'][number]['skipped'] }
  | { kind: 'notify'; skipped: AutomationReport['notifySteps'][number]['skipped'] }
  | { kind: 'enroll'; skipped: AutomationReport['enrollSteps'][number]['skipped'] }
  | { kind: 'record_opt_out'; skipped: AutomationReport['optOutSteps'][number]['skipped'] }
)

// effectSteps lists the report's four lists as one, in the order of the kinds.
export function effectSteps(report: AutomationReport): EffectStep[] {
  return [
    ...report.setFieldSteps.map((s) => ({ ...s, kind: 'set_field' as const })),
    ...report.notifySteps.map((s) => ({ ...s, kind: 'notify' as const })),
    ...report.enrollSteps.map((s) => ({ ...s, kind: 'enroll' as const })),
    ...report.optOutSteps.map((s) => ({ ...s, kind: 'record_opt_out' as const })),
  ]
}

export interface SkippedReason {
  label: string
  count: number
}

// reasons pairs each reason's words with its count, in the order the words are listed in.
function reasons<Reason extends string>(
  skipped: Record<Reason, number>,
  labels: Record<NoInfer<Reason>, string>,
): SkippedReason[] {
  return Object.values(
    mapValues(labels, (label, reason): SkippedReason => ({ label, count: skipped[reason] })),
  )
}

// skippedReasons words every reason of the Step's closed list, at zero too. The labels' type makes
// a reason the contract adds a compile error here until it has its words.
export function skippedReasons(t: TFunction, step: EffectStep): SkippedReason[] {
  switch (step.kind) {
    case 'set_field': {
      const { skipped } = step
      return reasons(skipped, {
        noProperty: t(($) => $.automations.effectFigures.reasons.noProperty),
        typeMismatch: t(($) => $.automations.effectFigures.reasons.typeMismatch),
        noField: t(($) => $.automations.effectFigures.reasons.noField),
      })
    }
    case 'notify': {
      const { skipped } = step
      return reasons(skipped, {
        noMembers: t(($) => $.automations.effectFigures.reasons.noMembers),
        notifyCap: t(($) => $.automations.effectFigures.reasons.notifyCap),
        noSystemSender: t(($) => $.automations.effectFigures.reasons.noSystemSender),
        renderFailed: t(($) => $.automations.effectFigures.reasons.renderFailed),
      })
    }
    case 'enroll': {
      const { skipped } = step
      return reasons(skipped, {
        noEnrollmentKey: t(($) => $.automations.skippedReason.no_enrollment_key),
        cycle: t(($) => $.automations.skippedReason.cycle),
        activeEnrollment: t(($) => $.automations.skippedReason.active_enrollment),
        once: t(($) => $.automations.skippedReason.once),
        cooldown: t(($) => $.automations.skippedReason.cooldown),
        enrollmentCeiling: t(($) => $.automations.skippedReason.enrollment_ceiling),
        inactiveTarget: t(($) => $.automations.effectFigures.reasons.inactiveTarget),
        dateTrigger: t(($) => $.automations.effectFigures.reasons.dateTrigger),
      })
    }
    case 'record_opt_out': {
      const { skipped } = step
      return reasons(skipped, {
        noDestination: t(($) => $.outcomes.skippedReason.no_destination),
      })
    }
  }
  throw new Error('Unexpected Step', { cause: step satisfies never })
}
