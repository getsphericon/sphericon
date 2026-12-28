import { Button, Group, Stack, Text, VisuallyHidden } from '@mantine/core'
import { IconExternalLink } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { useSiteOrganizationsCreateAccountLinkToken } from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as organizationRoute } from '../../routes/organizations/$organizationId/route.tsx'

// The Account link (ADR 0411): the server mints a short-lived token and names the external page; the
// app only opens it.
export function OrganizationBillingPage() {
  const { t } = useTranslation()
  const { organizationId } = organizationRoute.useParams()
  const actionFeedback = useMutationFeedback()
  const accountLink = useSiteOrganizationsCreateAccountLinkToken({
    mutation: {
      meta: { invalidates: false },
      onSuccess: ({ url, token }) => {
        const target = new URL(url)
        target.searchParams.set('token', token)
        window.open(target.toString(), '_blank', 'noopener')
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.billingErrorTitle),
        ),
    },
  })

  return (
    <Stack>
      <PageHeader title={t(($) => $.organization.billing)} />
      <Text>{t(($) => $.organization.billingIntro)}</Text>
      <Group>
        <Button
          rightSection={<Icon icon={IconExternalLink} />}
          loading={accountLink.isPending}
          onClick={() => accountLink.mutate({ organizationId })}
        >
          {t(($) => $.organization.billingOpen)}
          <VisuallyHidden> {t(($) => $.accessibility.opensInNewTab)}</VisuallyHidden>
        </Button>
      </Group>
    </Stack>
  )
}
