import { Fieldset, Select, Stack, TextInput } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import {
  sitePostalAddressFormatsGetOptions,
  sitePostalAddressFormatsListCountriesOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../../generated/site/types.gen.ts'
import type { ResourceFormProps } from '../../../resources/defineResource.tsx'
import type { GeneralPayload, GeneralValues } from './workspaceSettingsForm.ts'

type AddressFormProps = Pick<
  ResourceFormProps<GeneralPayload, GeneralValues, SiteWorkspaceResource>,
  'form' | 'saveWarnings' | 'clearWarnings'
>

export function PostalAddressFields({ form, ...advice }: AddressFormProps) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(sitePostalAddressFormatsListCountriesOptions())
  const country = form.values.postalAddress?.country

  return (
    <Fieldset legend={t(($) => $.settings.postalAddressLabel)}>
      <Stack>
        <Select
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
          {...form.getInputProps('postalAddress.country')}
          value={country ?? null}
          onChange={(value) => {
            advice.clearWarnings?.()
            form.setFieldValue('postalAddress', value ? { country: value, line1: '' } : null)
          }}
        />
        {country && <CountryFields country={country} form={form} {...advice} />}
      </Stack>
    </Fieldset>
  )
}

function CountryFields({
  country,
  form,
  saveWarnings,
  clearWarnings,
}: AddressFormProps & { country: string }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(sitePostalAddressFormatsGetOptions({ path: { country } }))

  return data.fields.map((field) => {
    const path = `postalAddress.${field}`
    const props = {
      ...form.getInputProps(path),
      label: t(($) => $.settings.postalAddressFields[field]),
      required: data.required.includes(field),
    }
    const value = form.values.postalAddress?.[field]

    if (field === 'region' && data.regions.length > 0) {
      return (
        <Select
          key={field}
          {...props}
          value={value ?? null}
          data={data.regions.map(({ code, name }) => ({ value: code, label: name }))}
          searchable
          allowDeselect={!props.required}
          onChange={(region) => form.setFieldValue(path, region ?? '')}
        />
      )
    }
    if (field === 'postalCode') {
      const saved = saveWarnings?.data.postalAddress
      const warning =
        saved?.country === country && saved.postalCode === value
          ? saveWarnings?.warnings[path]
          : undefined
      return (
        <TextInput
          key={field}
          {...props}
          value={value ?? ''}
          description={warning}
          inputWrapperOrder={['label', 'input', 'description', 'error']}
          onChange={(event) => {
            clearWarnings?.()
            form.setFieldValue(path, event.currentTarget.value)
          }}
        />
      )
    }
    return <TextInput key={field} {...props} value={value ?? ''} />
  })
}
