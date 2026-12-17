import { Badge, Group, Stack, Text, Title } from '@mantine/core'
import type { ReactNode } from 'react'
import { useId } from 'react'
import { useTranslation } from 'react-i18next'

// SetupSection is one part of a sender's setup: a region named by its heading, marked done or to
// do in words. A finished part is its heading and one line; an open one shows what is left. A
// section without `done` is only a region (the readiness lines).
export function SetupSection({
  title,
  done,
  doneText,
  headingOrder = 2,
  children,
}: {
  title: string
  done?: boolean
  doneText?: string
  headingOrder?: 2 | 3
  children?: ReactNode
}) {
  const { t } = useTranslation()
  const headingId = useId()
  return (
    <Stack component="section" aria-labelledby={headingId} gap="sm">
      <Group gap="xs">
        <Title id={headingId} order={headingOrder}>
          {title}
        </Title>
        {done !== undefined && (
          <Badge variant="light" color={done ? 'teal' : 'gray'}>
            {done
              ? t(($) => $.settings.sendingProviders.setup.done)
              : t(($) => $.settings.sendingProviders.setup.toDo)}
          </Badge>
        )}
      </Group>
      {done && doneText ? <Text size="sm">{doneText}</Text> : children}
    </Stack>
  )
}
