import { Divider, Stack, Switch, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { SignupLine } from '../../components/SignupLine.tsx'
import { SiteOptionalConsentDecision } from '../../generated/site-orval/models.ts'
import {
  getSiteOptionalConsentsListQueryOptions,
  useSiteOptionalConsentsAccept,
  useSiteOptionalConsentsWithdraw,
} from '../../generated/site-orval/site-user/site-user.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

// OptionalConsentsSection lets the User give or withdraw each optional consent in effect (ADR
// 0062), as easily as they agreed at sign-up. A switch is on only while the consent is given; a
// User who never answered (they signed up before the item existed) sees it off and is asked
// nothing. The words by a switch are the ones the User agreed to while the consent stands, which the
// server chooses (ADR 0407). With no optional consent in effect the section is not shown.
export function OptionalConsentsSection() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const consentsQuery = useQuery(getSiteOptionalConsentsListQueryOptions())

  const feedback = {
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.profile.consentsSaved)),
      onError: (error: Parameters<typeof actionFeedback.error>[0]) =>
        actionFeedback.error(
          error,
          t(($) => $.profile.consentsErrorTitle),
        ),
    },
  }
  const accept = useSiteOptionalConsentsAccept(feedback)
  const withdraw = useSiteOptionalConsentsWithdraw(feedback)

  const consents = consentsQuery.data?.items ?? []
  if (consents.length === 0) {
    return null
  }

  return (
    <Stack>
      <Divider label={t(($) => $.profile.consentsSectionTitle)} />
      <Text size="sm" c="dimmed">
        {t(($) => $.profile.consentsDescription)}
      </Text>
      {consents.map((consent) => (
        <Switch
          key={consent.key}
          label={<SignupLine line={consent.line} />}
          checked={consent.decision === SiteOptionalConsentDecision.accepted}
          disabled={accept.isPending || withdraw.isPending}
          onChange={(event) => {
            const change = { key: consent.key, data: { version: consent.version } }
            if (event.currentTarget.checked) {
              accept.mutate(change)
            } else {
              withdraw.mutate(change)
            }
          }}
        />
      ))}
    </Stack>
  )
}
