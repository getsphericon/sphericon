import { Avatar, Box, Group, Text, UnstyledButton, VisuallyHidden } from '@mantine/core'
import type { ElementProps, MantineRadius } from '@mantine/core'
import { IconSelector } from '@tabler/icons-react'

import { Icon } from './Icon.tsx'

// IdentityButton is the target of a sidebar's menu that is about someone or something: the Workspace
// at its top, the person at its foot. Its sides are a NavLink's, so its avatar stands over the
// navigation's icons and its arrow over the groups' chevrons. A name or an address too long for the
// sidebar is cut: the arrow keeps its place.
export function IdentityButton({
  label,
  name,
  secondary,
  radius = 'xl',
  ...button
}: {
  /** What the menu is of ("Workspace"), read before the name and not shown. */
  label: string
  name: string
  secondary?: string | undefined
  /** The avatar's corners: round, a person's, unless given. */
  radius?: MantineRadius
} & ElementProps<'button', 'name'>) {
  return (
    <UnstyledButton w="100%" px="sm" py="xs" {...button}>
      <Group gap="sm" wrap="nowrap">
        <Avatar name={name} color="initials" radius={radius} aria-hidden />
        <Box flex={1} miw={0}>
          <VisuallyHidden>{label}</VisuallyHidden>
          <Text size="sm" variant="strong" truncate>
            {name}
          </Text>
          {secondary ? (
            <Text size="xs" c="dimmed" truncate>
              {secondary}
            </Text>
          ) : null}
        </Box>
        <Box flex="none" lh={0}>
          <Icon icon={IconSelector} />
        </Box>
      </Group>
    </UnstyledButton>
  )
}
