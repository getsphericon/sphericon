import { Button, Group, Menu, Stack, Text, Title } from '@mantine/core'
import type { TitleOrder } from '@mantine/core'
import { IconPlus } from '@tabler/icons-react'
import type { RegisteredRouter, ValidateLinkOptions } from '@tanstack/react-router'
import type { ReactElement, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { headerControl } from './headerControl.ts'
import { ButtonLink } from './RouterLink.tsx'

// The heading of a collection: a page's list (order 1) or a section's (order 4). The collection's
// name at the left, and at its right the one control that adds to it (docs/standards/ui.md, "Page
// header"). The control is one of AddButton, AddButtonLink or AddMenu below, so every collection
// adds the same way; what acts on the table is in its toolbar. A `description` sits dimmed under
// the name, inside the header, so the gap below the header parts it from what follows and not from
// its title.
export function PageHeader({
  title,
  order = 1,
  add,
  description,
}: {
  title: ReactNode
  order?: TitleOrder
  add?: ReactNode
  description?: ReactNode
}) {
  const page = order === 1
  return (
    <Stack gap="xs" mb={page ? 'md' : 'sm'}>
      <Group justify="space-between" align="center" wrap="nowrap">
        <Title order={order}>{title}</Title>
        {add}
      </Group>
      {description ? (
        <Text c="dimmed" size={page ? 'md' : 'sm'}>
          {description}
        </Text>
      ) : null}
    </Stack>
  )
}

// The add control reads "Add" and is named in full for a screen reader ("Add automation"), which is
// also the label of the empty state's button.
function AddLabel() {
  const { t } = useTranslation()
  return t(($) => $.actions.add)
}

const addIcon = <IconPlus size={14} aria-hidden />

// Adds in one way: opens a modal.
export function AddButton({ label, onClick }: { label: string; onClick: () => void }) {
  return (
    <Button {...headerControl} rightSection={addIcon} aria-label={label} onClick={onClick}>
      <AddLabel />
    </Button>
  )
}

// AddButtonLink's own props beside the link's, as the component type ValidateLinkOptions reads.
type AddLinkProps = (props: { label: string }) => ReactNode

// Adds in one way: opens the create page. The overload keeps the router's inference of `to` and
// `params` for each caller (TanStack Router's ValidateLinkOptions).
export function AddButtonLink<TRouter extends RegisteredRouter, TOptions>(
  props: ValidateLinkOptions<TRouter, TOptions, string, AddLinkProps>,
): ReactElement
export function AddButtonLink({
  label,
  ...link
}: ValidateLinkOptions<RegisteredRouter, unknown, string, AddLinkProps>): ReactElement {
  return (
    <ButtonLink {...link} {...headerControl} rightSection={addIcon} aria-label={label}>
      <AddLabel />
    </ButtonLink>
  )
}

// Adds in several ways (by hand, from a file): `children` are the Menu.Items.
export function AddMenu({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Menu position="bottom-start">
      <Menu.Target>
        <Button {...headerControl} rightSection={addIcon} aria-label={label}>
          <AddLabel />
        </Button>
      </Menu.Target>
      <Menu.Dropdown>{children}</Menu.Dropdown>
    </Menu>
  )
}
