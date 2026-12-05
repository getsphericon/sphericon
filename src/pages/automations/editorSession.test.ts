import { expect, test } from 'vitest'

import type { AutomationStep } from '../../generated/site/types.gen.ts'
import { EMPTY_CONDITION, stepId } from '../../test/payloads.ts'
import { flowOf } from './definition.ts'
import { automationSubmission } from './editorSession.ts'

const DRAFT = {
  number: 2,
  trigger: {
    kind: 'event' as const,
    action: 'email.clicked',
    entryPolicy: 'once' as const,
    cooldownHours: 1,
    enrollmentKey: '',
  },
  exitEvents: [],
  goalEvent: null,
  steps: { id: stepId(1), steps: [] },
}

// A version holding a Step of a kind newer than the editor is never saved, whoever asks: the
// changed notice's "Save mine over it" captures through the same adapter.
test('a flow holding a kept Step has no submission', () => {
  // A kind the contract may gain, read as the server would send it.
  const newer: AutomationStep = JSON.parse(
    JSON.stringify({ id: stepId(9), type: 'wait_for_reply' }),
  )
  const kept = flowOf({ ...DRAFT, steps: { id: stepId(1), steps: [newer] } })

  expect(automationSubmission('Kept', kept)).toBeNull()
})

// A date Trigger whose date is not chosen yet is never sent: the Save stops on it first.
test('a flow holding a date Trigger without its date has no submission', () => {
  const flow = flowOf(DRAFT)
  const undated = {
    ...flow,
    trigger: {
      ...flow.trigger,
      kind: 'date' as const,
      date: {
        field: null,
        recurrence: 'yearly' as const,
        days: 0,
        sign: 1 as const,
        localTime: '',
      },
    },
  }

  expect(automationSubmission('Undated', undated)).toBeNull()
})

// A Branch path whose Condition is still being typed is never sent: the Save stops on it first.
test('a flow holding a Branch path without a complete Condition has no submission', () => {
  const branching = flowOf({
    ...DRAFT,
    steps: {
      id: stepId(1),
      steps: [
        {
          id: stepId(9),
          type: 'branch',
          paths: [
            {
              id: stepId(10),
              condition: EMPTY_CONDITION,
              steps: [],
            },
          ],
          otherwise: { id: stepId(11), steps: [] },
        },
      ],
    },
  })

  expect(automationSubmission('Branching', branching)).toBeNull()
})
