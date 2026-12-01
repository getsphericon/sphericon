import { Stack, Title } from '@mantine/core'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'

// A section of the security page that loads on its own: its title over a skeleton while it loads,
// and its failure with a retry. The loaded section draws its title itself, since an Instance that
// offers nothing of it shows no section at all.
export function SecuritySection({ title, children }: { title: string; children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={
        <Stack>
          <Title order={4}>{title}</Title>
          <BlockSkeleton />
        </Stack>
      }
      errorTitle={t(($) => $.security.loadErrorTitle)}
    >
      {children}
    </QueryBoundary>
  )
}
