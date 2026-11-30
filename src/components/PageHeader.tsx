import { Button, Divider, Group, Menu, Stack, Text, Title } from '@mantine/core'
import type { ButtonProps, TitleOrder } from '@mantine/core'
import { IconPlus } from '@tabler/icons-react'
import { createLink } from '@tanstack/react-router'
import type { LinkComponent } from '@tanstack/react-router'
import { forwardRef } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

// The heading of a collection: a page's list (order 1) or a section's (order 4). The collection's
// name, then, after a short divider, the one control that adds to it (docs/standards/ui.md, "Lists
// and tables"). The control is one of AddButton, AddButtonLink or AddMenu below, so every
// collection adds the same way. A `description` sits dimmed under the name, inside the header, so the
// gap below the header parts it from what follows and not from its title.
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
      <Group align="center">
        <Title order={order}>{title}</Title>
        {add ? (
          <>
            <Divider orientation="vertical" my={2} />
            {add}
          </>
        ) : null}
      </Group>
      {description ? (
        <Text c="dimmed" size={page ? 'md' : 'sm'}>
          {description}
        </Text>
      ) : null}
    </Stack>
  )
}

// The add control reads "Add" beside the collection's name and is named in full for a screen
// reader ("Add automation"), which is also the label of the empty state's button.
const addControl = {
  variant: 'subtle',
  color: 'gray',
  c: 'var(--mantine-color-text)',
  size: 'compact-sm',
  fw: 500,
} as const satisfies ButtonProps

function AddLabel() {
  const { t } = useTranslation()
  return t(($) => $.actions.add)
}

const addIcon = <IconPlus size={14} aria-hidden />

// Adds in one way: opens a modal.
export function AddButton({ label, onClick }: { label: string; onClick: () => void }) {
  return (
    <Button {...addControl} rightSection={addIcon} aria-label={label} onClick={onClick}>
      <AddLabel />
    </Button>
  )
}

type AddButtonLinkBaseProps = Omit<ButtonProps, 'href' | keyof typeof addControl> & {
  label: string
}

const AddButtonLinkBase = forwardRef<HTMLAnchorElement, AddButtonLinkBaseProps>(
  function AddButtonLinkBase({ label, ...props }, ref) {
    return (
      <Button
        ref={ref}
        component="a"
        {...props}
        {...addControl}
        rightSection={addIcon}
        aria-label={label}
      >
        <AddLabel />
      </Button>
    )
  },
)

const AddButtonLinkCreated = createLink(AddButtonLinkBase)

// Adds in one way: opens the create page.
export const AddButtonLink: LinkComponent<typeof AddButtonLinkBase> = (props) => (
  <AddButtonLinkCreated preload="intent" {...props} />
)

// Adds in several ways (by hand, from a file): `children` are the Menu.Items.
export function AddMenu({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Menu position="bottom-start">
      <Menu.Target>
        <Button {...addControl} rightSection={addIcon} aria-label={label}>
          <AddLabel />
        </Button>
      </Menu.Target>
      <Menu.Dropdown>{children}</Menu.Dropdown>
    </Menu>
  )
}
