import { EventFilterInput as zEventFilterInput } from '../../generated/site-orval/forms.ts'
import type {
  AutomationExitMatcher,
  AutomationExitMatcherInput,
  ChannelStateChannel,
  EventFilter,
  EventMatcher,
  EventMatcherInput,
  ResultMatcher,
  WaitEventMatcher,
} from '../../generated/site-orval/models.ts'
import { emptyGroup, testsNothing } from '../conditions/condition.ts'
import type { ConditionDraft } from '../conditions/condition.ts'
import { matcherEventSelection } from './eventSelection.ts'

// A filter as the panel holds it, from a stored matcher or edited in the builder.
export type EventFilterDraft = EventFilter | ConditionDraft

// An Event matcher as a form holds it (ADR 0133): an exit or goal event of the Trigger node, one a
// Wait for event awaits, or a Result's. Its action, and its filter as the builder leaves it.
export type MatcherDraft = Pick<AutomationExitMatcherInput, 'coversAutomationEmail'> & {
  action: string
  channels?: ChannelStateChannel[] | undefined
  filter: EventFilterDraft
}

// matcherDraft is the draft of a stored Event matcher.
export function matcherDraft(
  matcher: EventMatcher | AutomationExitMatcher | WaitEventMatcher | ResultMatcher,
): MatcherDraft {
  return {
    action: matcher.selection.action,
    ...(matcher.selection.kind === 'system' &&
      matcher.selection.channels && { channels: matcher.selection.channels }),
    filter: matcher.filter ?? emptyGroup,
    ...('coversAutomationEmail' in matcher &&
      matcher.coversAutomationEmail && { coversAutomationEmail: true }),
  }
}

// matcherOf reads an Event matcher off its action, as typed (the server trims it), and its filter:
// none for a group that tests nothing, and the filter when it is complete. incomplete says the
// filter is still being typed (a blank key or number), which is no filter to save.
export function matcherOf(
  action: string,
  filter: EventFilterDraft,
): { matcher: { action: string; filter?: EventMatcherInput['filter'] }; incomplete: boolean } {
  const matcher = { action }
  if (testsNothing(filter)) {
    return { matcher, incomplete: false }
  }
  const parsed = zEventFilterInput.safeParse(filter)
  if (!parsed.success) {
    return { matcher, incomplete: true }
  }
  return { matcher: { ...matcher, filter: parsed.data }, incomplete: false }
}

// matcherRead is a matcher read off its draft (matcherOf): none for no draft or a blank
// action.
export function matcherRead<U extends 'exit' | 'goal' | 'wait' | 'result'>(
  draft: MatcherDraft | null,
  use: U,
) {
  if (draft === null || draft.action.trim() === '') {
    return []
  }
  const { matcher, incomplete } = matcherOf(draft.action, draft.filter)
  const selection = matcherEventSelection(use, matcher.action, draft.channels)
  return [
    {
      matcher: {
        selection,
        ...(matcher.filter !== undefined && { filter: matcher.filter }),
        ...(draft.coversAutomationEmail && { coversAutomationEmail: true }),
      },
      incomplete,
    },
  ]
}

// NO_MATCHER is a matcher not chosen yet.
export const NO_MATCHER: MatcherDraft = { action: '', filter: emptyGroup }
