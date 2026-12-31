import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../components/PageHeader.tsx'

// The Staff console's home, on every Instance. The sections live in the navbar.
export function ConsoleHomePage() {
  const { t } = useTranslation()
  return (
    <Stack>
      <PageHeader title={t(($) => $.console.home.title)} />
    </Stack>
  )
}
