import { Button, Select, Text, TextInput } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { InlineHint } from '../../../components/InlineHint.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { useBoundField } from '../../../forms/useBoundField.ts'
import { Route as domainsRoute } from '../../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { joinEmail, splitEmail } from '../../../utils/emailAddress.ts'
import type { useEmailSendingDomains } from './useEmailSendingDomains.ts'

// The local part and the domain, bound to the From field through useBoundField.
export function FromAddressInputs({
  verifiedDomains,
  unverified,
}: {
  verifiedDomains: string[]
  unverified: boolean
}) {
  const { t } = useTranslation()
  const { field, error } = useBoundField<string>()
  // The domain picked while no local part is typed, which the address cannot hold yet.
  const [chosenDomain, setChosenDomain] = useState('')
  const { local, domain: savedDomain } = splitEmail(field.state.value)
  const domain = savedDomain || chosenDomain || (verifiedDomains[0] ?? '')
  const options = verifiedDomains
    .filter((candidate) => candidate.toLowerCase() !== domain.toLowerCase())
    .map((candidate) => ({ value: candidate, label: candidate }))
  if (domain) {
    options.unshift({
      value: domain,
      label:
        savedDomain && unverified
          ? t(($) => $.broadcasts.fromNotVerified, { domain: savedDomain })
          : domain,
    })
  }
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

export function FromDomainHints({
  workspaceId,
  verification,
}: {
  workspaceId: string
  verification: ReturnType<typeof useEmailSendingDomains>
}) {
  const { t } = useTranslation()
  const { noDomain, unverified, effectiveDomain, checking, failed } = verification
  return (
    <>
      {noDomain || unverified ? (
        <InlineHint>
          {noDomain
            ? t(($) => $.broadcasts.fromNoDomain)
            : t(($) => $.broadcasts.fromDomainUnverified, { domain: effectiveDomain })}{' '}
          <AnchorLink to={domainsRoute.to} params={{ workspaceId }}>
            {t(($) => $.broadcasts.fromNoDomainLink)}
          </AnchorLink>
        </InlineHint>
      ) : null}
      {checking && (
        <Text component="output" size="sm">
          {t(($) => $.broadcasts.fromDomainChecking, { domain: effectiveDomain })}
        </Text>
      )}
      {failed && (
        <InlineHint>
          {t(($) => $.broadcasts.fromDomainCheckFailed, { domain: effectiveDomain })}
        </InlineHint>
      )}
    </>
  )
}

export function DomainChoicePaging({
  domains,
}: {
  domains: ReturnType<typeof useEmailSendingDomains>['domains']
}) {
  const { t } = useTranslation()
  return (
    <>
      {domains.isPending && (
        <Text component="output" size="sm">
          {t(($) => $.broadcasts.fromDomainsLoading)}
        </Text>
      )}
      {domains.isError && <InlineHint>{t(($) => $.broadcasts.fromDomainsFailed)}</InlineHint>}
      {(domains.hasNextPage || domains.isError) && (
        <Button
          variant="default"
          size="compact-sm"
          loading={domains.isFetching}
          onClick={() =>
            void (domains.isError && !domains.isFetchNextPageError
              ? domains.refetch()
              : domains.fetchNextPage())
          }
        >
          {domains.isError ? t(($) => $.actions.retry) : t(($) => $.broadcasts.fromDomainsMore)}
        </Button>
      )}
    </>
  )
}
