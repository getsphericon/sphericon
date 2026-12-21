import { expect, test } from 'vitest'

import type {
  AutomationStep,
  AutomationStepWarnings,
  LintFinding,
} from '../../generated/site-orval/models.ts'
import { stepId, DEFAULT_STYLE } from '../../test/payloads.ts'
import { allSteps, flowOf } from './definition.ts'
import { namedStepWarnings } from './stepWarnings.ts'

// The Steps of a version, as the editor opens them, in the order of the canvas.
function stepsOf(steps: AutomationStep[]) {
  const flow = flowOf({
    number: 1,
    trigger: {
      kind: 'event',
      selection: { kind: 'customer', action: 'signed_up' },
      entryPolicy: 'once',
      cooldownHours: 1,
      enrollmentKey: '',
    },
    exitEvents: [],
    goalEvent: null,
    steps: { id: stepId(1), steps },
  })
  return allSteps(flow.path)
}

const FINDING: LintFinding = { code: 'missing_alt', message: 'Image has no alt text' }

function warned(id: number): AutomationStepWarnings {
  return { stepId: stepId(id), warnings: [FINDING] }
}

const NAMES = { kind: () => 'Send email', fallback: 'Email' }

const STEPS = stepsOf([
  {
    id: stepId(11),
    type: 'email',
    subject: 'Hi',
    previewText: '',
    style: DEFAULT_STYLE,
    body: '<p>Hi</p>',
    integrationId: null,
    doc: null,
  },
  { id: stepId(12), type: 'apply_tag', tag: 'vip' },
  {
    id: stepId(13),
    type: 'email',
    subject: '',
    previewText: '',
    style: DEFAULT_STYLE,
    body: '<p>Again</p>',
    integrationId: null,
    doc: null,
  },
])

test("names each email step's warnings by its kind and subject, in the order of the canvas", () => {
  const named = namedStepWarnings(STEPS, [warned(13), warned(11)], NAMES)

  expect(named.map((entry) => entry.label)).toEqual(['Send email: Hi', 'Email'])
  expect(named.map((entry) => entry.stepId)).toEqual([stepId(11), stepId(13)])
})

test('puts the warnings of a step the flow no longer holds last, under the fallback name', () => {
  const named = namedStepWarnings(STEPS, [warned(99), warned(11)], NAMES)

  expect(named.map((entry) => entry.label)).toEqual(['Send email: Hi', 'Email'])
  expect(named.map((entry) => entry.stepId)).toEqual([stepId(11), stepId(99)])
})
