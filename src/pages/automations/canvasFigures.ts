import type {
  AutomationChannelFigures,
  AutomationPathFigures,
  AutomationReport,
  AutomationStepFigures,
  PathComparison,
} from '../../generated/site-orval/models.ts'
import { effectSteps } from './effectFigures.ts'

// What a send Step's node shows: the messages it sent and skipped, over every version that had it.
type StepCounts = Pick<AutomationStepFigures, 'sent' | 'skipped'>
// What a Step that sends nothing shows: the Enrollments it did its work for and those it skipped.
interface EffectCounts {
  done: number
  skipped: number
}
// What a fork's path shows: the Enrollments that took it and those among them that reached the
// goal, over every version that had it.
type PathCounts = Pick<AutomationPathFigures, 'enrollments' | 'goalReached'> & {
  // The path against the first of its Split on the goal rate, in the version the report read (the
  // live one on the canvas); null for the control, for a path of a fork that is no Split and while
  // there is no goal. Drawn by PathComparisonMark, never read here.
  comparison: PathComparison | null
}

// The report's figures as the canvas reads them: a send Step's by its id and Channel, a path's by its fork's id
// and its own. The report lists only what something went through, so what it leaves out is zero.
export interface CanvasFigures {
  step: (stepId: string, channel: AutomationChannelFigures['channel']) => StepCounts
  path: (stepId: string, pathId: string) => PathCounts
  effect: (stepId: string) => EffectCounts
}

const NO_MESSAGES: StepCounts = { sent: 0, skipped: 0 }
const NO_EFFECT: EffectCounts = { done: 0, skipped: 0 }

// A path's key: the report orders its paths by version, never by the canvas, so a path is found
// by its fork and its own id, never by its place.
function pathKey(stepId: string, pathId: string): string {
  return `${stepId}/${pathId}`
}

// canvasFigures reads the Automation's report for the canvas.
export function canvasFigures(report: AutomationReport): CanvasFigures {
  const steps = new Map(report.steps.map((row) => [`${row.stepId}/${row.figures.channel}`, row]))
  const paths = new Map(
    report.paths.map((figures) => [pathKey(figures.stepId, figures.pathId), figures]),
  )
  const comparisons = new Map(
    report.splits.flatMap((split) =>
      split.comparisons
        .filter((comparison) => comparison.figure === 'goal_rate')
        .map((comparison) => [pathKey(split.stepId, comparison.path.pathId), comparison] as const),
    ),
  )
  const effects = new Map(
    effectSteps(report).map((step) => [
      step.stepId,
      { done: step.done, skipped: step.skippedTotal },
    ]),
  )
  return {
    effect: (stepId) => effects.get(stepId) ?? NO_EFFECT,
    step: (stepId, channel) => steps.get(`${stepId}/${channel}`) ?? NO_MESSAGES,
    path: (stepId, pathId) => {
      const key = pathKey(stepId, pathId)
      const taken = paths.get(key)
      return {
        enrollments: taken?.enrollments ?? 0,
        goalReached: taken?.goalReached ?? 0,
        comparison: comparisons.get(key) ?? null,
      }
    },
  }
}
