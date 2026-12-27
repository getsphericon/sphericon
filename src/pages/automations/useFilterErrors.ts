import { useContext } from 'react'

import { draftErrors, testsNothing } from '../../components/conditions/condition.ts'
import type { MatcherDraft } from '../../components/matcher/matcherDraft.ts'
import { NO_REFUSALS, refusalsUnder } from '../../forms/refusals.ts'
import type { Refusal } from '../../forms/refusals.ts'
import { PanelNode } from './stepValidator.ts'

// The messages the last refused Save gave about the Trigger node's controls, which are in no form
// (TriggerPanel.tsx writes each into the flow as it changes): by the body's names, the Trigger's
// own (`action`, `filter`, `cooldownHours`) and the exit and goal events', which it holds beside
// the Trigger (`exitEvents[1].action`, `goalEvent.filter`).
function useControlRefusals(): (name: string) => readonly Refusal[] {
  const { refusals } = useContext(PanelNode)
  const all = Object.entries(refusals).flatMap(([path, messages]) =>
    messages.map((message) => ({ path, message })),
  )
  return (name) => refusalsUnder(all, name)
}

// useControlError is the message of a control about the part of the body named: what is refused at
// it as a whole.
export function useControlError(): (name: string) => string | undefined {
  const refusalsOf = useControlRefusals()
  return (name) => refusalsOf(name).find(({ path }) => path === '')?.message
}

// useFilterErrors is what the filter of one of the Trigger node's Event matchers lacks, and what
// the server refused of it, `name` being where the body holds the filter (`filter`,
// `exitEvents[0].filter`, `goalEvent.filter`): the Trigger's, an exit's or the goal's. What it
// lacks follows the node: nothing until it shows its error, as a form is quiet until its submit.
export function useFilterErrors(): (matcher: MatcherDraft, name: string) => readonly Refusal[] {
  const { shown } = useContext(PanelNode)
  const refusalsOf = useControlRefusals()
  return ({ filter }, name) => {
    const lacking =
      shown && !testsNothing(filter) ? draftErrors(filter, 'eventFilter') : NO_REFUSALS
    const refused = refusalsOf(name)
    return refused.length === 0 ? lacking : [...lacking, ...refused]
  }
}
