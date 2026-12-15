import { SimpleGrid, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useId } from 'react'
import { useTranslation } from 'react-i18next'

import { StatCard } from '../components/StatCard.tsx'
import { staffInstanceGetEmailFiguresOptions } from '../generated/staff/@tanstack/react-query.gen.ts'

// The email messages of the last 30 days, exact and read-only: those a provider accepted and those
// that ended Unconfirmed, each a figure of its own. The Telemetry report sends no Unconfirmed
// count (ADR 0032), so this is the only place it shows.
export function EmailFiguresCard() {
  const { t } = useTranslation()
  const figures = useSuspenseQuery(staffInstanceGetEmailFiguresOptions()).data
  const titleId = useId()

  return (
    <Stack component="section" gap="sm" aria-labelledby={titleId}>
      <Title order={4} id={titleId}>
        {t(($) => $.console.instance.emailFigures.title)}
      </Title>
      <SimpleGrid cols={2}>
        <StatCard
          label={t(($) => $.console.instance.emailFigures.accepted)}
          value={figures.accepted}
        />
        <StatCard
          label={t(($) => $.console.instance.emailFigures.unconfirmed)}
          value={figures.unconfirmed}
        />
      </SimpleGrid>
      <Text c="dimmed" size="sm">
        {t(($) => $.console.instance.emailFigures.note)}
      </Text>
    </Stack>
  )
}
