import { Card, Group, Progress, SimpleGrid, Stack, Stat, Text } from '@mantine/core'
import type { ReactNode } from 'react'

import { PageHeader } from '../../components/PageHeader.tsx'

// The narrowest a card of the overview's foot gets beside another one, and a half of a card beside
// its other half. A screen narrower than that is one column.
const CARD_WIDTH = 'min(100%, 25rem)'
const HALF_WIDTH = 'min(100%, 18rem)'

// FigureCards sets the cards side by side where they fit; a card alone takes the whole width.
export function FigureCards({ children }: { children: ReactNode }) {
  return (
    <SimpleGrid minColWidth={CARD_WIDTH} autoFlow="auto-fit" spacing="lg">
      {children}
    </SimpleGrid>
  )
}

// FigureCard is one of the cards at the overview's foot, each read from top to bottom: the period's
// figure with its course over the period, then what it is made of. In a wide card the two halves
// stand beside each other, at the same width in every card.
export function FigureCard({
  title,
  link,
  figure,
  breakdown,
  children,
}: {
  title: string
  link?: ReactNode
  figure: ReactNode
  breakdown: ReactNode
  // What is said under both halves.
  children?: ReactNode
}) {
  return (
    <Card component="section" withBorder padding="lg">
      <PageHeader order={2} title={title}>
        {link}
      </PageHeader>
      <Stack gap="md">
        <SimpleGrid minColWidth={HALF_WIDTH} autoFlow="auto-fit" spacing="xl">
          <Stack gap="md">{figure}</Stack>
          {breakdown}
        </SimpleGrid>
        {children}
      </Stack>
    </Card>
  )
}

// Figure is one labelled figure of a card, with its previous period and the change since under it.
export function Figure({
  label,
  value,
  comparison,
  size = 'xs',
}: {
  label: string
  value: string
  comparison: { label: string; value: string; change: string | null }
  size?: 'xs' | 'md'
}) {
  return (
    <Stat size={size}>
      <Stat.Label>{label}</Stat.Label>
      <Stat.Value>{value}</Stat.Value>
      <Text size="xs" c="dimmed">
        {comparison.label}: {comparison.value}
        {comparison.change === null ? null : ` (${comparison.change})`}
      </Text>
    </Stat>
  )
}

interface Share {
  key: string
  label: string
  value: string
  // The part of the whole, 0 to 1, and the same in words.
  share: number
  percent: string
  color: string
}

// ShareBars is what a figure is made of, a bar per part. A bar repeats the share written over it, so
// it is hidden from assistive technology.
export function ShareBars({ shares }: { shares: Share[] }) {
  return (
    <Stack gap="sm">
      {shares.map((part) => (
        <Stack key={part.key} gap={4}>
          <Group justify="space-between" wrap="nowrap">
            <Text size="sm">{part.label}</Text>
            <Text size="sm">
              {part.value}
              {' · '}
              {part.percent}
            </Text>
          </Group>
          <Progress value={part.share * 100} color={part.color} size="sm" aria-hidden />
        </Stack>
      ))}
    </Stack>
  )
}
