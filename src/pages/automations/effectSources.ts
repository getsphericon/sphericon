import { automationTags } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import type { FlowPath } from './definition.ts'

// What a Set field's source picker and a Notify's merge-tag picker offer beyond the Contact's own
// fields, for the Step of the id: the Event the Enrollment began with (`event`) and, as the contract
// of those Steps admits them, the names of the Wait for event Steps and HTTP steps that can come
// before the Step (ADR 0125, ADR 0136, ADR 0161). Today the contract of both Steps binds `event`
// alone, so no name is offered: a source kind is added here, by returning its names (awaitedBefore
// and httpBefore, awaitedNames.ts), and both pickers offer it.
export function effectSources(_root: FlowPath, _id: string): { awaited: string[]; http: string[] } {
  return { awaited: [], http: [] }
}

// What a Notify's text and a Set field's source bind beyond the Contact's fields: the merge tags, and the sources whose properties are read by name.
export function effectBound(root: FlowPath, id: string): BoundTags {
  const { awaited, http } = effectSources(root, id)
  return automationTags(awaited, http)
}
