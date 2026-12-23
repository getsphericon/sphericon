import { Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Route as indexRoute } from '../routes/index.tsx'
import { PageHeader } from './PageHeader.tsx'
import { ButtonLink } from './RouterLink.tsx'

// NotFoundPage is what the router renders for an address no route matches.
export function NotFoundPage() {
  const { t } = useTranslation()

  return (
    <Stack align="center" maw={420} mx="auto" mt={120} gap="xs" ta="center">
      <Text c="dimmed" fw="bold" fz={64} lh={1}>
        {'404'}
      </Text>
      <PageHeader title={t(($) => $.notFound.title)} />
      <Text c="dimmed">{t(($) => $.notFound.description)}</Text>
      <ButtonLink to={indexRoute.to} mt="md">
        {t(($) => $.notFound.home)}
      </ButtonLink>
    </Stack>
  )
}
