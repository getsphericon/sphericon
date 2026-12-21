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

// skippedReasons words every reason of the Step's closed list, at zero too. The `satisfies` makes
// a reason the contract adds a compile error here until it has its words.
export function skippedReasons(t: TFunction, step: EffectStep): SkippedReason[] {
  switch (step.kind) {
    case 'set_field': {
      const { skipped } = step
      return Object.values({
        noProperty: {
          label: t(($) => $.automations.effectFigures.reasons.noProperty),
          count: skipped.noProperty,
        },
        typeMismatch: {
          label: t(($) => $.automations.effectFigures.reasons.typeMismatch),
          count: skipped.typeMismatch,
        },
        noField: {
          label: t(($) => $.automations.effectFigures.reasons.noField),
          count: skipped.noField,
        },
      } satisfies Record<keyof typeof skipped, SkippedReason>)
    }
    case 'notify': {
      const { skipped } = step
      return Object.values({
        noMembers: {
          label: t(($) => $.automations.effectFigures.reasons.noMembers),
          count: skipped.noMembers,
        },
        notifyCap: {
          label: t(($) => $.automations.effectFigures.reasons.notifyCap),
          count: skipped.notifyCap,
        },
        noSystemSender: {
          label: t(($) => $.automations.effectFigures.reasons.noSystemSender),
          count: skipped.noSystemSender,
        },
        renderFailed: {
          label: t(($) => $.automations.effectFigures.reasons.renderFailed),
          count: skipped.renderFailed,
        },
      } satisfies Record<keyof typeof skipped, SkippedReason>)
    }
    case 'enroll': {
      const { skipped } = step
      return Object.values({
        noEnrollmentKey: {
          label: t(($) => $.automations.skippedReason.no_enrollment_key),
          count: skipped.noEnrollmentKey,
        },
        cycle: { label: t(($) => $.automations.skippedReason.cycle), count: skipped.cycle },
        activeEnrollment: {
          label: t(($) => $.automations.skippedReason.active_enrollment),
          count: skipped.activeEnrollment,
        },
        once: { label: t(($) => $.automations.skippedReason.once), count: skipped.once },
        cooldown: {
          label: t(($) => $.automations.skippedReason.cooldown),
          count: skipped.cooldown,
        },
        enrollmentCeiling: {
          label: t(($) => $.automations.skippedReason.enrollment_ceiling),
          count: skipped.enrollmentCeiling,
        },
        inactiveTarget: {
          label: t(($) => $.automations.effectFigures.reasons.inactiveTarget),
          count: skipped.inactiveTarget,
        },
        dateTrigger: {
          label: t(($) => $.automations.effectFigures.reasons.dateTrigger),
          count: skipped.dateTrigger,
        },
      } satisfies Record<keyof typeof skipped, SkippedReason>)
    }
    case 'record_opt_out': {
      const { skipped } = step
      return Object.values({
        noDestination: {
          label: t(($) => $.outcomes.skippedReason.no_destination),
          count: skipped.noDestination,
        },
      } satisfies Record<keyof typeof skipped, SkippedReason>)
    }
  }
  throw new Error('Unexpected Step', { cause: step satisfies never })
}
