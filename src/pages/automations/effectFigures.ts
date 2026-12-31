import { mapValues } from 'es-toolkit'
import type { TFunction } from 'i18next'

import type { AutomationReport, StepSkipReason } from '../../generated/site-orval/models.ts'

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

// stepSkipReason words why an Enrollment skipped a Step: a send's reasons and the other kinds' in the
// one closed list of the timeline, in the words the report gives them.
export function stepSkipReason(t: TFunction, reason: StepSkipReason): string {
  const words: Record<StepSkipReason, string> = {
    suppressed: t(($) => $.outcomes.skippedReason.suppressed),
    unsubscribed_everything: t(($) => $.outcomes.skippedReason.unsubscribed_everything),
    unsubscribed_source: t(($) => $.outcomes.skippedReason.unsubscribed_source),
    control_group: t(($) => $.outcomes.skippedReason.control_group),
    no_confirmation: t(($) => $.outcomes.skippedReason.no_confirmation),
    address_not_verified: t(($) => $.outcomes.skippedReason.address_not_verified),
    no_destination: t(($) => $.outcomes.skippedReason.no_destination),
    contact_erased: t(($) => $.outcomes.skippedReason.contact_erased),
    no_local_time: t(($) => $.outcomes.skippedReason.no_local_time),
    frequency_cap: t(($) => $.outcomes.skippedReason.frequency_cap),
    no_enrollment_key: t(($) => $.automations.skippedReason.no_enrollment_key),
    cycle: t(($) => $.automations.skippedReason.cycle),
    active_enrollment: t(($) => $.automations.skippedReason.active_enrollment),
    once: t(($) => $.automations.skippedReason.once),
    cooldown: t(($) => $.automations.skippedReason.cooldown),
    enrollment_ceiling: t(($) => $.automations.skippedReason.enrollment_ceiling),
    inactive_target: t(($) => $.automations.effectFigures.reasons.inactiveTarget),
    date_trigger: t(($) => $.automations.effectFigures.reasons.dateTrigger),
    no_property: t(($) => $.automations.effectFigures.reasons.noProperty),
    type_mismatch: t(($) => $.automations.effectFigures.reasons.typeMismatch),
    no_field: t(($) => $.automations.effectFigures.reasons.noField),
    no_members: t(($) => $.automations.effectFigures.reasons.noMembers),
    no_system_sender: t(($) => $.automations.effectFigures.reasons.noSystemSender),
    notify_cap: t(($) => $.automations.effectFigures.reasons.notifyCap),
    render_failed: t(($) => $.automations.effectFigures.reasons.renderFailed),
  }
  return words[reason]
}
