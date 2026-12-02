import { Stack, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

// The console's home, on every Instance. The sections live in the navbar.
export function ConsoleHomePage() {
  const { t } = useTranslation()
  return (
    <Stack>
      <Title order={1}>{t(($) => $.console.home.title)}</Title>
    </Stack>
  )
}
