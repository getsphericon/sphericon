import type { QueryClient } from '@tanstack/react-query'
import { isEqual } from 'es-toolkit'
import { createContext } from 'react'
import * as z from 'zod'

import { sitePostalAddressFormatsGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../../generated/site/types.gen.ts'
import {
  zRetentionDays,
  zSiteSetLinkIdentityInput,
  zSiteUpdateConfirmationEmailInput,
  zSiteUpdateRevenueSettingsInput,
  zSiteUpdateWorkspaceInput,
  zSiteWorkspaceTimezoneInput,
} from '../../../generated/site/zod.gen.ts'
import { resourceFormSchema } from '../../../resources/resourceFormSchema.ts'
import type { ResourceFormSchema } from '../../../resources/resourceFormSchema.ts'

// Whether the person may change the settings section the form is in; its Save is offered only then.
export const CanEdit = createContext(false)

// What each settings form holds and sends. The revision is the editor session's to add
// (withRevision, ADR 0119), so the forms leave it out.
export interface GeneralValues {
  name: string
  postalAddress: NonNullable<GeneralPayload['postalAddress']> | null
}

export interface TimezoneValues {
  timezone: string
}

export interface RevenueValues {
  reportingCurrency: string | null
  attributionWindowDays: number
}

// The confirmation email (ADR 0013): a blank name, subject or intro goes out as its default.
export interface ConfirmationEmailValues {
  fromEmail: string
  fromName: string
  subject: string
  intro: string
}

// Link identity tokens (ADR 0160): the switch and the hostnames of the Workspace's own sites.
export interface LinkIdentityValues {
  linkIdentityEnabled: boolean
  linkIdentityHosts: string[]
}

// A blank input holds '': no window, the log is kept forever.
export interface RetentionValues {
  retentionDays: number | ''
}

export interface RetentionPayload {
  retentionDays: number | null
}

const generalBody = zSiteUpdateWorkspaceInput.omit({ revision: true })
const timezoneBody = zSiteWorkspaceTimezoneInput.omit({ revision: true })
const revenueBody = zSiteUpdateRevenueSettingsInput.omit({ revision: true })
const confirmationEmailBody = zSiteUpdateConfirmationEmailInput.omit({ revision: true })
export const linkIdentityBody = zSiteSetLinkIdentityInput.omit({ revision: true })

export type GeneralPayload = z.output<typeof generalBody>
export type TimezonePayload = z.output<typeof timezoneBody>
export type RevenuePayload = z.output<typeof revenueBody>
export type ConfirmationEmailPayload = z.output<typeof confirmationEmailBody>
export type LinkIdentityPayload = z.output<typeof linkIdentityBody>

const generalBlank: GeneralValues = { name: '', postalAddress: null }
const timezoneBlank: TimezoneValues = { timezone: '' }
// A Reporting currency not chosen yet (null) is left out of the save; the window always goes.
const revenueBlank: RevenueValues = { reportingCurrency: null, attributionWindowDays: 5 }

export const generalSchema = resourceFormSchema(generalBody, generalBlank)

// Validate only a replacement. A rename keeps even an address a newer country format would refuse.
export function generalUpdateSchema(stored: SiteWorkspaceResource, client: QueryClient) {
  return generalSchema.update
    .transform(({ name, postalAddress }) =>
      postalAddress === undefined || isEqual(postalAddress, stored.postalAddress)
        ? { name }
        : { name, postalAddress },
    )
    .superRefine(({ postalAddress }, ctx) => {
      if (!postalAddress?.country) {
        return
      }
      const format = client.getQueryData(
        sitePostalAddressFormatsGetOptions({ path: { country: postalAddress.country } }).queryKey,
      )
      for (const field of format?.required ?? []) {
        if (!postalAddress[field]?.trim()) {
          ctx.addIssue({
            code: 'custom',
            path: ['postalAddress', field],
            input: '',
          })
        }
      }
    })
}

export const timezoneSchema = resourceFormSchema(timezoneBody, timezoneBlank)
export const revenueSchema = resourceFormSchema(revenueBody, revenueBlank)
export const confirmationEmailSchema = resourceFormSchema(confirmationEmailBody, {
  fromEmail: '',
  fromName: '',
  subject: '',
  intro: '',
} satisfies ConfirmationEmailValues)

export const linkIdentitySchema = resourceFormSchema(linkIdentityBody, {
  linkIdentityEnabled: false,
  linkIdentityHosts: [],
} satisfies LinkIdentityValues)

const retention = z
  .custom<RetentionValues>((value) => typeof value === 'object' && value !== null)
  .transform(({ retentionDays }) => ({
    retentionDays: retentionDays === '' ? null : retentionDays,
  }))
  .pipe(z.object({ retentionDays: zRetentionDays.nullable() }))

export const retentionSchema: ResourceFormSchema<RetentionPayload, RetentionValues> = {
  blank: { retentionDays: '' },
  create: retention,
  update: retention,
  toValues: ({ retentionDays }) => ({ retentionDays: retentionDays ?? '' }),
}
