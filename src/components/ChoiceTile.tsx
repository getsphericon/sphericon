import { Group, Paper, Stack, Text, UnstyledButton } from '@mantine/core'
import type { ElementProps } from '@mantine/core'
import { createLink } from '@tanstack/react-router'
import type { LinkComponent } from '@tanstack/react-router'
import { forwardRef } from 'react'
import type { ReactNode } from 'react'

interface Choice {
  logo: ReactNode
  name: string
  description: string
  badge?: ReactNode
}

function ChoiceBody({ logo, name, description, badge }: Choice) {
  return (
    <Paper withBorder p="sm" h="100%">
      <Group gap="sm" wrap="nowrap" align="start">
        {logo}
        <Stack gap={4}>
          <Group gap="xs">
            <Text variant="strong">{name}</Text>
            {badge}
          </Group>
          {description && (
            <Text size="sm" c="dimmed" lineClamp={3}>
              {description}
            </Text>
          )}
        </Stack>
      </Group>
    </Paper>
  )
}

// One of the things a catalog offers (a Provider, a Data source): its mark, name and what it does.
// ChoiceLink opens its page and ChoiceAnchor a page outside the app.

type ChoiceAnchorProps = Choice & ElementProps<'a', keyof Choice>

export const ChoiceAnchor = forwardRef<HTMLAnchorElement, ChoiceAnchorProps>(function ChoiceAnchor(
  { logo, name, description, badge, ...props },
  ref,
) {
  return (
    <UnstyledButton ref={ref} component="a" {...props}>
      <ChoiceBody logo={logo} name={name} description={description} badge={badge} />
    </UnstyledButton>
  )
})

const ChoiceLinkCreated = createLink(ChoiceAnchor)

export const ChoiceLink: LinkComponent<typeof ChoiceAnchor> = (props) => (
  <ChoiceLinkCreated preload="intent" {...props} />
)
