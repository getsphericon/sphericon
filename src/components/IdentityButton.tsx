import { Avatar, NavLink, Text, VisuallyHidden } from '@mantine/core'
import type { MantineRadius, NavLinkProps } from '@mantine/core'
import { IconSelector } from '@tabler/icons-react'

import { Icon } from './Icon.tsx'

// IdentityButton is the target of a sidebar's menu that is about someone or something: the Workspace
// at its top, the person at its foot. It is a NavLink, so its avatar stands over the navigation's
// icons, its arrow over the groups' chevrons, and it is highlighted under the pointer as they are. A
// name or an address too long for the sidebar is cut: the arrow keeps its place.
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
} & Omit<NavLinkProps, 'label' | 'radius'>) {
  return (
    <NavLink
      component="button"
      py="xs"
      noWrap
      leftSection={<Avatar name={name} color="initials" radius={radius} aria-hidden />}
      label={
        <>
          <VisuallyHidden>{label}</VisuallyHidden>
          <Text component="span" size="sm" variant="strong">
            {name}
          </Text>
        </>
      }
      description={secondary}
      rightSection={<Icon icon={IconSelector} />}
      {...button}
    />
  )
}
