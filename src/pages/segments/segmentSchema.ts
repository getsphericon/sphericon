import type * as z from 'zod'

import { emptyGroup } from '../../components/conditions/condition.ts'
import { SiteUpdateSegmentInput as zSiteUpdateSegmentInput } from '../../generated/site-orval/forms.ts'

// The Segment the form edits is the /site Segment as it is (ADR 0203, ADR 0206): an edit starts
// from the read Segment and a create from a blank one, and Save sends the values as they are. The
// update's schema checks them: it takes the read's members the form does not edit (the id, the
// authors, the revision, the timestamps) and the server ignores them. A Segment always has a name
// and a Condition, which the update may leave out: the form always holds both, so they are
// required here, which also makes the values a create's body (ADR 0206: a create takes what an
// update takes).
export const segmentSchema = zSiteUpdateSegmentInput.required({ name: true, condition: true })
export type SegmentValues = z.input<typeof segmentSchema>

// A new Segment: no name yet, and the empty Condition, which matches every contact (the contract
// has no null Condition).
export const blankSegment: SegmentValues = { name: '', condition: emptyGroup }
