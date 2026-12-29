import type * as z from 'zod'

import type { SiteUpdateContactInput as zSiteUpdateContactInput } from '../../generated/site-orval/forms.ts'
import { SiteCreateContactInput as zSiteCreateContactInput } from '../../generated/site-orval/forms.ts'
import type { SiteContactResource } from '../../generated/site-orval/models.ts'

// The Contact the form edits is the /ui Contact as it is (ADR 0203, ADR 0206): an edit starts
// from the read Contact and a create from the create model's defaults, and Save sends the values as
// they are. The update's schema checks them: it takes the read's members the form does not edit
// (the id, the subject id, the revision, the timestamps) and the server ignores them: the last write
// wins (ADR 0205). Of the custom fields the values are the changed ones alone (ADR 0415).
export type ContactValues = z.input<typeof zSiteUpdateContactInput>

// A new Contact starts from the create model's defaults, as the contract declares them.
export const blankContact: ContactValues = zSiteCreateContactInput.parse({})

// The read Contact as an update of it starts: as it is, with no custom field changed.
export const contactValues = (contact: SiteContactResource): ContactValues => ({
  ...contact,
  customFields: {},
})
