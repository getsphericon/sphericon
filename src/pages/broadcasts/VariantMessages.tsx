import { Stack, Title } from '@mantine/core'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { variantLetter } from '../../utils/broadcastVariant.ts'

// What a Broadcast sends, past its draft: its one message, or each Variant's under its letter
// (ADR 0152).
export function VariantMessages<V extends { id: string }>({
  variants,
  render,
}: {
  variants: readonly V[]
  render: (variant: V) => ReactNode
}) {
  const { t } = useTranslation()
  return variants.map((variant, index) => (
    <Stack key={variant.id} gap="xs">
      {variants.length > 1 && (
        <Title order={3}>
          {t(($) => $.broadcasts.splitTest.variant, { letter: variantLetter(index) })}
        </Title>
      )}
      {render(variant)}
    </Stack>
  ))
}
