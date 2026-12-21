import { sumBy } from 'es-toolkit'
import * as z from 'zod'

import { refuseDraft } from '../../components/conditions/condition.ts'
import {
  branchStepInputPathsMax,
  branchStepInputPathsMin,
  splitPathInputWeightMin,
  splitStepInputConversionWindowDaysMax,
  splitStepInputConversionWindowDaysMin,
  splitStepInputPathsMax,
  splitStepInputPathsMin,
} from '../../generated/site-orval/forms.ts'
import { branchConditionOf } from './definition.ts'
import type { ConditionPanelDraft, ListedFork, SplitPathDraft } from './definition.ts'

// What the server asks of a fork (ADR 0124), checked in the editor before a Save sends it: the
// contract's bounds on a fork's paths and a Split path's weight, a Condition that tests something
// on each Branch path, and a Split's weights summing to 100, which is the server's rule alone.

const SPLIT_WHOLE = 100

// The range of a Split's Conversion window in days, as the contract bounds it (ADR 0192).
export const CONVERSION_WINDOW = {
  min: splitStepInputConversionWindowDaysMin,
  max: splitStepInputConversionWindowDaysMax,
}
const windowSchema = z.int().min(CONVERSION_WINDOW.min).max(CONVERSION_WINDOW.max)

// How many paths a fork lists, as the contract bounds them: a Branch's `otherwise` and unknown path
// aside.
const listedPaths = {
  branch: {
    min: branchStepInputPathsMin,
    max: branchStepInputPathsMax,
  },
  split: {
    min: splitStepInputPathsMin,
    max: splitStepInputPathsMax,
  },
}

// The rules each fork's panel checks on its paths, as they change and on Save (docs/standards/ui.md).
// A Condition that tests nothing reads as a missing value, as the zod error map says, and one still
// being typed is refused at what it lacks.
export const forkSchemas = {
  branch: z.object({
    paths: z.array(
      z.object({
        id: z.string(),
        condition: z.custom<ConditionPanelDraft>().superRefine((draft, context) => {
          // What a Condition still being typed lacks is refused at its leaf. One that tests nothing
          // is missing: the error map words it.
          const refused = refuseDraft(context, draft, { place: 'branch' })
          if (!refused && branchConditionOf(draft) === undefined) {
            context.addIssue({ code: 'custom', input: '' })
          }
        }),
      }),
    ),
  }),
  split: z.object({
    conversionWindowDays: z.union([z.null(), z.number()]).pipe(windowSchema),
    paths: z.array(
      z.object({
        id: z.string(),
        weight: z.union([z.null(), z.number()]).pipe(z.int().min(splitPathInputWeightMin)),
      }),
    ),
  }),
}

// The sum of a Split's weights, a blank one counting nothing.
export function weightSum(paths: SplitPathDraft[]): number {
  return sumBy(paths, (path) => path.weight ?? 0)
}

// What is wrong with a fork, the first thing found: a path forkSchemas refuses (a Branch path
// without a complete Condition, a Split path without a whole weight of at least 1), by its place, 0
// first, a Split's Conversion window outside the contract's range, or weights that do not sum to 100.
export type ForkError =
  | { kind: 'condition'; index: number }
  | { kind: 'weight'; index: number }
  | { kind: 'window' }
  | { kind: 'sum'; sum: number }

export function forkError(step: ListedFork): ForkError | null {
  const parsed =
    step.kind === 'branch' ? forkSchemas.branch.safeParse(step) : forkSchemas.split.safeParse(step)
  const [issue] = parsed.error?.issues ?? []
  if (issue !== undefined) {
    if (issue.path[0] === 'conversionWindowDays') {
      return { kind: 'window' }
    }
    // Every other rule of forkSchemas is on a path: the issue's path is `paths.<index>.<field>`.
    const index = Number(issue.path[1])
    return step.kind === 'branch' ? { kind: 'condition', index } : { kind: 'weight', index }
  }
  if (step.kind === 'branch') {
    return null
  }
  const sum = weightSum(step.paths)
  return sum === SPLIT_WHOLE ? null : { kind: 'sum', sum }
}

// Whether a path can be added to the fork: it lists fewer than the contract allows.
export function canAddPath(step: ListedFork): boolean {
  return step.paths.length < listedPaths[step.kind].max
}

// Whether a path can be removed from the fork: it lists more than the contract asks for.
export function canRemovePath(step: ListedFork): boolean {
  return step.paths.length > listedPaths[step.kind].min
}
