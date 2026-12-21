import type { AutomationStepWarnings } from '../../generated/site-orval/models.ts'
import type { FlowStep } from './definition.ts'
import { messageSubject } from './messageSteps.ts'

// A step's lint warnings under the name the Publish review shows them by.
export type NamedStepWarnings = AutomationStepWarnings & { label: string }

// namedStepWarnings orders the warnings of the email steps Publish arms as the canvas orders the
// steps (steps, from allSteps), a step the flow no longer holds last, and names each: an email step
// with a subject by its kind's label (names.kind) and its subject, any other by names.fallback.
export function namedStepWarnings(
  steps: FlowStep[],
  warnings: AutomationStepWarnings[],
  names: { kind: (step: FlowStep) => string; fallback: string },
): NamedStepWarnings[] {
  return warnings
    .map((entry) => {
      const step = steps.find((candidate) => candidate.id === entry.stepId)
      const subject = step === undefined ? '' : messageSubject(step)
      const label =
        step !== undefined && subject !== '' ? `${names.kind(step)}: ${subject}` : names.fallback
      const place = step === undefined ? steps.length : steps.indexOf(step)
      return { entry: { ...entry, label }, place }
    })
    .toSorted((a, b) => a.place - b.place)
    .map(({ entry }) => entry)
}
