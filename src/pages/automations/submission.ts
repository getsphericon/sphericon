import type {
  SiteAutomationResource,
  SiteAutomationsUpdateData,
} from '../../generated/site/types.gen.ts'
import { definitionOf, flowOf } from './definition.ts'
import type { Flow } from './definition.ts'

// What Save would send of the flow, as text: the canvas holds unsaved changes while this differs from
// the stored Automation's. The name is compared apart (see sameName), so a keystroke in it
// serializes nothing.
export function flowSnapshot(flow: Flow): string {
  return JSON.stringify(definitionOf(flow))
}

// Whether a name typed is the stored one: the server trims it, so a name typed with spaces around
// is no change.
export function sameName(typed: string, stored: string): boolean {
  return typed.trim() === stored.trim()
}

// Whether the canvas holds a change: a name or a Topic other than the stored one, or a flow whose snapshot
// differs from the stored one's.
export function isUnsaved(
  now: { name: string; topicId: string | null; snapshot: string },
  stored: { name: string; topicId: string | null; snapshot: string },
): boolean {
  return (
    !sameName(now.name, stored.name) ||
    now.topicId !== stored.topicId ||
    now.snapshot !== stored.snapshot
  )
}

// What a Save sends: the name as typed (the server trims it, ADR 0206), the Topic the Automation
// belongs to (null for none, ADR 0276) and the flow's definition.
// A flow holding a Step the editor does not edit (a Step of a kind newer than the editor) is never
// saved: nothing may drop it. Nor is a flow with a part not set yet (a date, a Wait until's moment,
// a Branch path's Condition, a filter of the Trigger), which the editor's check stops on first.
export function automationSubmission(
  name: string,
  flow: Flow,
  topicId?: string | null,
): (SiteAutomationsUpdateData['body'] & { name: string }) | null {
  const { trigger, filterIncomplete, exitEvents, goalEvent, steps } = definitionOf(flow)
  if ('holds' in trigger || 'holds' in steps || filterIncomplete) {
    return null
  }
  // An absent Topic leaves it as stored; null removes it.
  return {
    name,
    ...(topicId !== undefined && { topicId }),
    trigger: trigger.sends,
    exitEvents,
    goalEvent,
    steps: steps.sends,
  }
}

// The flow of the version the editor edits: the draft, else the live one (ADR 0065). A new
// Automation is created with a draft and Publish only moves it to live, so one is always there.
export function editedFlow(resource: SiteAutomationResource): Flow {
  const edited = resource.draft ?? resource.live
  if (!edited) {
    throw new Error('An Automation without a draft or a live version')
  }
  const flow = flowOf(edited)
  const live = resource.live?.trigger
  if (resource.draft && live?.kind === 'segment') {
    flow.trigger.liveSegment = live
  }
  return flow
}

// The Automation as stored: the one a Save answered, or the one read, whichever is newer.
export function storedOf(
  saved: SiteAutomationResource,
  read: SiteAutomationResource,
): SiteAutomationResource {
  return saved.revision >= read.revision ? saved : read
}
