import type * as z from 'zod'

import { zSiteCreateContactInput, zSiteUpdateContactInput } from '../../generated/site/zod.gen.ts'
import { resourceAsItIs } from '../../resources/resourceFormSchema.ts'

// The Contact the form edits is the /site Contact as it is (ADR 0203): its update takes the fields
// the console edits, and a new one starts from the create model's defaults.
const contactUpdate = zSiteUpdateContactInput.omit({ revision: true })
export type ContactValues = z.input<typeof contactUpdate>
export type ContactBody = z.output<typeof contactUpdate>

export const contactSchema = {
  ...resourceAsItIs(contactUpdate),
  create: zSiteCreateContactInput.required(),
  // The generator drops the `null` default of a nullable scalar reference (the time zone and the
  // country), so the two are given here; every other default is the contract's.
  blank: zSiteCreateContactInput
    .required({ timeZone: true, country: true })
    .parse({ timeZone: null, country: null }),
}
