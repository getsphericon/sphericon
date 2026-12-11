import { Select, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { blurOf, shownError } from '../../../forms/fieldState.ts'
import { withForm } from '../../../forms/useAppForm.ts'
import {
  sitePostalAddressFormatsGetOptions,
  sitePostalAddressFormatsListCountriesOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SitePostalAddress,
  SiteWorkspaceUpdateResult,
} from '../../../generated/site/types.gen.ts'
import { zSiteUpdateWorkspaceInput } from '../../../generated/site/zod.gen.ts'
import { PostalFormatPrefetch } from './PostalFormatPrefetch.tsx'

// The Workspace's name and postal address as the General section edits them: its update's input,
// which the read Workspace is (ADR 0206).
export type GeneralValues = z.input<typeof zSiteUpdateWorkspaceInput>

// The values the parts below are typed by (withForm): the page's form holds the Workspace as read.
const noWorkspace: GeneralValues = { name: '', postalAddress: null }

// The advice of an update's answer on the postal code it saved (a code off its country's usual
// format), for an address that still holds that code in that country.
export function postalCodeAdvice(
  saved: SiteWorkspaceUpdateResult | undefined,
  address: Pick<SitePostalAddress, 'country' | 'postalCode'> | null,
) {
  const advised = saved?.workspace.postalAddress
  return advised &&
    address &&
    advised.country === address.country &&
    advised.postalCode === address.postalCode
    ? saved.warnings['postalAddress.postalCode']
    : undefined
}

// An address in a country just chosen: every field of the layout blank, as a read gives one.
function blankAddress(country: string): SitePostalAddress {
  return {
    country,
    line1: '',
    line2: '',
    line3: '',
    sublocality: '',
    locality: '',
    region: '',
    postalCode: '',
  }
}

// The fields of the address's country, in the order of its layout: a region from its list where it
// lists them, the rest typed.
const CountryFields = withForm({
  defaultValues: noWorkspace,
  props: { country: '', saved: undefined as SiteWorkspaceUpdateResult | undefined },
  render: function Render({ form, country, saved }) {
    const attempts = useSelector(form.store, (state) => state.submissionAttempts)
    const { t } = useTranslation()
    const { data } = useSuspenseQuery({
      ...sitePostalAddressFormatsGetOptions({ path: { country } }),
      staleTime: 'static',
    })

    return data.fields.map((name) => {
      const label = t(($) => $.settings.postalAddressFields[name])
      // Required by the layout: the server refuses the address without it (marked, not checked
      // here, so a rename keeps an address a newer layout asks more of).
      const required = data.required.includes(name)
      if (name === 'region' && data.regions.length > 0) {
        return (
          <form.Field key={name} name="postalAddress.region">
            {(field) => (
              <Select
                name={field.name}
                label={label}
                withAsterisk={required}
                aria-required={required}
                data={data.regions.map(({ code, name: region }) => ({
                  value: code,
                  label: region,
                }))}
                searchable
                allowDeselect={!required}
                value={field.state.value || null}
                // The address holds a region not chosen as '', as a read gives it.
                onChange={(region) => field.handleChange(region ?? '')}
                onBlur={blurOf(field)}
                error={shownError(field.state.meta, attempts)}
              />
            )}
          </form.Field>
        )
      }
      return (
        <form.AppField key={name} name={`postalAddress.${name}`}>
          {(field) => {
            const warning =
              name === 'postalCode'
                ? postalCodeAdvice(saved, { country, postalCode: field.state.value ?? '' })
                : undefined
            return (
              <field.TextField
                label={label}
                withAsterisk={required}
                aria-required={required}
                description={warning}
              />
            )
          }}
        </form.AppField>
      )
    })
  },
})

// The country select, from the country list.
const CountrySelect = withForm({
  defaultValues: noWorkspace,
  render: function Render({ form }) {
    const attempts = useSelector(form.store, (state) => state.submissionAttempts)
    const { t } = useTranslation()
    const { data } = useSuspenseQuery({
      ...sitePostalAddressFormatsListCountriesOptions(),
      // Reference data of the server's build, not of the Workspace: no write refetches it.
      staleTime: 'static',
    })

    return (
      <form.Field name="postalAddress.country">
        {(field) => (
          <Select
            name={field.name}
            label={t(($) => $.settings.postalAddressCountry)}
            description={t(($) => $.settings.postalAddressDescription)}
            data={data.items.map(({ code, name }) => ({ value: code, label: name }))}
            searchable
            clearable
            clearButtonProps={{
              'aria-label': t(($) => $.settings.postalAddressClear),
              'aria-hidden': false,
              tabIndex: 0,
            }}
            // No address has no country: the field reads none.
            value={field.state.value || null}
            onChange={(value) => {
              form.setFieldValue('postalAddress', value ? blankAddress(value) : null)
            }}
            onBlur={blurOf(field)}
            error={shownError(field.state.meta, attempts)}
          />
        )}
      </form.Field>
    )
  },
})

// The postal address of the Workspace's form: the country, then the fields its layout uses, in its
// order. Choosing another country starts a blank address in it; clearing it clears the
// address. `saved` is the last Save's answer, whose advice on the postal code it saved shows under
// the postal code while the form holds that code. The country list and the format of the
// address's country do not depend on each other: the format's read starts before the list's is
// waited for.
export const PostalAddressFields = withForm({
  defaultValues: noWorkspace,
  props: { saved: undefined as SiteWorkspaceUpdateResult | undefined },
  render: function Render({ form, saved }) {
    const country = useSelector(form.store, (state) => state.values.postalAddress?.country)

    return (
      <Stack>
        {country && <PostalFormatPrefetch country={country} />}
        <CountrySelect form={form} />
        {country && <CountryFields form={form} country={country} saved={saved} />}
      </Stack>
    )
  },
})
