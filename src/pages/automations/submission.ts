import type {
  SiteAutomationResource,
  SiteAutomationsUpdateData,
} from '../../generated/site/types.gen.ts'
import { definitionOf, flowOf, holdsKept, pathInputOf, triggerInputOf } from './definition.ts'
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

// Whether the canvas holds a change: a name other than the stored one, or a flow whose snapshot
// differs from the stored one's.
export function isUnsaved(
  now: { name: string; snapshot: string },
  stored: { name: string; snapshot: string },
): boolean {
  return !sameName(now.name, stored.name) || now.snapshot !== stored.snapshot
}

interface Submission {
  body: SiteAutomationsUpdateData['body'] & { name: string }
  // The Trigger's filter is still being typed: there is no filter to save yet.
  filterIncomplete: boolean
}

// What a Save sends: the name as typed (the server trims it, ADR 0206) and the flow's definition.
// A flow holding a Step the editor does not edit (a Step of a kind newer than the editor) is never
// saved: nothing may drop it. Nor is a flow with a part not set yet (a date, a Wait until's moment,
// a Branch path's Condition), which the editor's check stops on first.
export function automationSubmission(name: string, flow: Flow): Submission | null {
  const steps = pathInputOf(flow)
  const trigger = triggerInputOf(flow)
  if (steps === null || trigger === null || holdsKept(flow)) {
    return null
  }
  const { filterIncomplete, exitEvents, goalEvent } = definitionOf(flow)
  return { body: { name, trigger, exitEvents, goalEvent, steps }, filterIncomplete }
}

// The flow of the version the editor edits: the draft, else the live one (ADR 0065). A new
// Automation is created with a draft and Publish only moves it to live, so one is always there.
export function editedFlow(resource: SiteAutomationResource): Flow {
  const edited = resource.draft ?? resource.live
  if (!edited) {
    throw new Error('An Automation without a draft or a live version')
  }
  return flowOf(edited)
}
