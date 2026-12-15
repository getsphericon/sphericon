import { automationTags } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import { httpBefore } from './awaitedNames.ts'
import type { FlowPath } from './definition.ts'

// What a Set field's source picker and a Notify's merge-tag picker offer beyond the Contact's own
// fields, for the Step of the id: the Event the Enrollment began with (`event`) and the names of the
// Steps that can come before the Step and whose result the contract of both Steps admits (ADR
// 0125): the HTTP steps' responses (ADR 0161). The Wait for event Steps' Events (ADR 0136) are
// admitted once their contract is: a source kind is added here, by returning its names
// (awaitedBefore, awaitedNames.ts), and both pickers offer it.
function effectSources(root: FlowPath, id: string): { awaited: string[]; http: string[] } {
  return { awaited: [], http: httpBefore(root, id) }
}

// What a Notify's text and a Set field's source bind beyond the Contact's fields: the merge tags, and the sources whose properties are read by name.
export function effectBound(root: FlowPath, id: string): BoundTags {
  const { awaited, http } = effectSources(root, id)
  return automationTags(awaited, http)
}
