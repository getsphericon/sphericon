import { useContext } from 'react'

import { draftErrors, testsNothing } from '../../components/conditions/condition.ts'
import { NO_REFUSALS } from '../../forms/refusals.ts'
import type { Refusal } from '../../forms/refusals.ts'
import type { EndingDraft } from './definition.ts'
import { PanelNode } from './stepValidator.ts'

// useFilterErrors is what the filter of one of the Trigger node's Event matchers lacks: the
// Trigger's, an exit's or the goal's. These are in no form (TriggerPanel.tsx writes each into the
// flow as it changes), so they follow the node: nothing until it shows its error, as a form is quiet
// until its submit.
export function useFilterErrors(): (matcher: EndingDraft) => readonly Refusal[] {
  const { shown } = useContext(PanelNode)
  return ({ filter }) =>
    shown && !testsNothing(filter) ? draftErrors(filter, 'eventFilter') : NO_REFUSALS
}
