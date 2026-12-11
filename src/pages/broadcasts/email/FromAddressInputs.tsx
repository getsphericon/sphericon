import { Select, TextInput } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { useBoundField } from '../../../forms/useBoundField.ts'
import { joinEmail, splitEmail } from '../../../utils/emailAddress.ts'

// The local part and the domain, bound to the From field through useBoundField.
export function FromAddressInputs({ verifiedDomains }: { verifiedDomains: string[] }) {
  const { t } = useTranslation()
  const { field, error } = useBoundField<string>()
  // The domain picked while no local part is typed, which the address cannot hold yet.
  const [chosenDomain, setChosenDomain] = useState('')
  const { local, domain: savedDomain } = splitEmail(field.state.value)
  const domain = savedDomain || chosenDomain || (verifiedDomains[0] ?? '')
  const unverified = savedDomain !== '' && !verifiedDomains.includes(savedDomain)
  const options = [
    ...verifiedDomains.map((d) => ({ value: d, label: d })),
    ...(unverified
      ? [
          {
            value: savedDomain,
            label: t(($) => $.broadcasts.fromNotVerified, { domain: savedDomain }),
          },
        ]
      : []),
  ]
  // An empty local part is an empty From: the Integration's default.
  const setFrom = (nextLocal: string, nextDomain: string) => {
    setChosenDomain(nextDomain)
    field.handleChange(joinEmail(nextLocal, nextDomain))
  }
  return (
    <>
      <TextInput
        label={t(($) => $.broadcasts.fromEmailLabel)}
        name={field.name}
        disabled={options.length === 0}
        value={local}
        onChange={(event) => setFrom(event.currentTarget.value, domain)}
        onBlur={field.handleBlur}
        error={error}
      />
      <Select
        label={t(($) => $.broadcasts.fromDomainLabel)}
        data={options}
        value={domain}
        disabled={options.length === 0}
        allowDeselect={false}
        onChange={(next) => setFrom(local, next ?? '')}
      />
    </>
  )
}
