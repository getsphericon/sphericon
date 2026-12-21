import { compact } from 'es-toolkit'

import type { ContactImportKey, SiteContactResource } from '../generated/site-orval/models.ts'
import { formatPhone } from './phone.ts'

type Named = Pick<SiteContactResource, 'firstName' | 'lastName'>
// The alias keys of a Contact, by the contract's names (an import fills the same ones).
type Identified = Pick<SiteContactResource, ContactImportKey>

// A Contact's first and last name, or '' when it has neither.
export function contactFullName(contact: Named): string {
  return compact([contact.firstName, contact.lastName]).join(' ')
}

// The first identifier a Contact has (email, subject id, phone), the phone in its readable
// international format; undefined when it has none. An address or a phone it has none of is ''.
export function contactIdentifier(contact: Identified): string | undefined {
  return (
    contact.email || contact.subjectId || (contact.phone ? formatPhone(contact.phone) : undefined)
  )
}

// What a Contact's avatar is named after: the full name, else the first identifier it has.
export function contactName(contact: Named & Identified): string {
  return contactFullName(contact) || (contactIdentifier(contact) ?? '')
}
