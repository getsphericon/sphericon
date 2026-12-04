import type * as z from 'zod'

import { zSiteCreateContactInput, zSiteUpdateContactInput } from '../../generated/site/zod.gen.ts'

// The Contact the form edits is the /site Contact as it is (ADR 0203, ADR 0206): an edit starts
// from the read Contact and a create from the create model's defaults, and Save sends the values as
// they are. The update's schema checks them: it takes the read's members the form does not edit
// (the id, the subject id, the custom fields, the revision, the timestamps) and the server ignores
// them, the revision aside, which it compares.
export const contactUpdate = zSiteUpdateContactInput
export type ContactValues = z.input<typeof contactUpdate>

// A new Contact starts from the create model's defaults, as the contract declares them.
export const blankContact: ContactValues = zSiteCreateContactInput.parse({})
