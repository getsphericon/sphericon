import { pick } from 'es-toolkit'
import type * as z from 'zod'

import type { SiteContactResource } from '../../generated/site/types.gen.ts'
import { zSiteCreateContactInput, zSiteUpdateContactInput } from '../../generated/site/zod.gen.ts'

// The Contact the form edits is the /site Contact as it is (ADR 0203): the update's fields, which
// a create takes too, checked by the update's schema. The console names no revision (ADR 0205).
export const contactUpdate = zSiteUpdateContactInput.omit({ revision: true })
export type ContactValues = z.input<typeof contactUpdate>

// The form's values of a read Contact: the fields the update takes. The read carries more (its id,
// subject id, custom fields, revision and timestamps), and the update's schema is strict: the
// client refuses a body with any of them.
export function contactValues(contact: SiteContactResource): ContactValues {
  return pick(contact, contactUpdate.keyof().options)
}

// A new Contact starts from the create model's defaults. The generator drops the `null` default of
// a nullable scalar reference (the time zone and the country), so the two are given here; every
// other default is the contract's.
export const blankContact: ContactValues = zSiteCreateContactInput
  .required({ timeZone: true, country: true })
  .parse({ timeZone: null, country: null })
