import { Box, Divider, Group, Paper, Stack, Text } from '@mantine/core'
import { compact } from 'es-toolkit'
import type { ReactNode } from 'react'
import { Fragment, isValidElement } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'

// A section of the security page that loads on its own: its header over a skeleton while it loads,
// and its failure with a retry. The loaded section draws its header itself (SecurityBlock), since
// an Instance that offers nothing of it shows no section at all.
export function SecuritySection({ title, children }: { title: string; children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={
        <SecurityBlock title={title}>
          <BlockSkeleton />
        </SecurityBlock>
      }
      errorTitle={t(($) => $.security.loadErrorTitle)}
    >
      {children}
    </QueryBoundary>
  )
}

// SecurityBlock is one section of the security page: its `order={4}` header, with the section's
// Add at its right when it has one, over its content (docs/standards/ui.md, "Page header"). The
// header carries its own gap, so the block is a Box rather than a Stack that would add another.
export function SecurityBlock({
  title,
  action,
  children,
}: {
  title: string
  action?: ReactNode
  children: ReactNode
}) {
  return (
    <Box component="section">
      <PageHeader order={2} title={title}>
        {action}
      </PageHeader>
      <Stack gap="sm">{children}</Stack>
    </Box>
  )
}

// SecurityRows draws the items of a section (a Passkey, a provider, the authenticator app) as the
// rows of one bordered box, a line between each two. A row left out (`null`) draws nothing.
export function SecurityRows({ rows }: { rows: ReactNode[] }) {
  return (
    <Paper withBorder>
      {compact(rows).map((row, index) => (
        <Fragment key={isValidElement(row) && row.key !== null ? row.key : index}>
          {index > 0 ? <Divider /> : null}
          <Box px="md" py="sm">
            {row}
          </Box>
        </Fragment>
      ))}
    </Paper>
  )
}

// SecurityRow is one row of SecurityRows: what it is, a dimmed line about it, and its controls at
// the right. Its text has the sizes of a Switch's label and description, so a row reads the same
// beside a switch.
export function SecurityRow({
  label,
  description,
  children,
}: {
  label: ReactNode
  description?: ReactNode
  children?: ReactNode
}) {
  return (
    <Group justify="space-between" wrap="nowrap">
      <Stack gap={0}>
        <Text size="sm">{label}</Text>
        {description ? (
          <Text size="xs" c="dimmed">
            {description}
          </Text>
        ) : null}
      </Stack>
      {children ? (
        <Group gap="xs" wrap="nowrap">
          {children}
        </Group>
      ) : null}
    </Group>
  )
}
