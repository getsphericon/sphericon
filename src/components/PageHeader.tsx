import {
  Anchor,
  Box,
  Button,
  Center,
  Divider,
  Flex,
  Group,
  Menu,
  Stack,
  Text,
  Title,
  VisuallyHidden,
} from '@mantine/core'
import type { TitleOrder } from '@mantine/core'
import { IconChevronDown, IconExternalLink } from '@tabler/icons-react'
import type { RegisteredRouter, ValidateLinkOptions } from '@tanstack/react-router'
import type { ComponentProps, ReactElement, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { docsLink } from '../utils/docs.ts'
import type { DocsLinkId } from '../utils/docs.ts'
import { Icon } from './Icon.tsx'
import { ButtonLink } from './RouterLink.tsx'

// What a resource is: its type's icon and name.
export interface PageKind {
  icon: ReactNode
  label: string
}

// What a page's concept is, for a page whose name does not say it (docs/standards/ui.md, "Page
// header"): one line, and the documentation that says more.
export interface PageDescription {
  text: string
  docs: { id: DocsLinkId; label: string }
}

// The heading of a page (order 1) or of a section's collection (order 4): its name at the left and
// its controls, the children, at the right (docs/standards/ui.md, "Page header"). A collection's
// control is one of AddButton, AddButtonLink or AddSplitButton below, so every collection adds the
// same way; what acts on the table is in its toolbar. `leftSection` and `rightSection` sit at the
// sides of the name, centered on its line, as Mantine's own sections do. `kind` says what the
// page's resource is, after its name (`useResourceKind`): then the line is aligned on the title's
// baseline, but for `leftSection`, a picture with no baseline of its own. `description` is the line
// under both.
export function PageHeader({
  title,
  headingProps,
  order = 1,
  kind,
  wrapActions,
  leftSection,
  rightSection,
  description,
  children,
}: {
  title: ReactNode
  headingProps?: Pick<ComponentProps<typeof Title>, 'id' | 'ref' | 'tabIndex'>
  order?: TitleOrder
  kind?: PageKind
  wrapActions?: boolean
  leftSection?: ReactNode
  rightSection?: ReactNode
  description?: PageDescription | undefined
  children?: ReactNode
}) {
  return (
    <Stack gap="xs" mb={order === 1 ? 'md' : 'sm'}>
      <Group justify="space-between" align="center" wrap={kind || wrapActions ? 'wrap' : 'nowrap'}>
        <Group gap="sm" wrap="nowrap">
          {leftSection}
          <Group gap="sm" wrap="nowrap" align={kind ? 'baseline' : 'center'}>
            <Title {...headingProps} order={order}>
              {title}
            </Title>
            {kind ? <Kind order={order} {...kind} /> : null}
            {rightSection}
          </Group>
        </Group>
        {children}
      </Group>
      {description ? <Description {...description} /> : null}
    </Stack>
  )
}

function Description({ text, docs }: PageDescription) {
  const { t } = useTranslation()
  return (
    <Group gap="xs">
      <Text variant="description" size="sm" c="dimmed">
        {text}
      </Text>
      <Anchor href={docsLink(docs.id)} target="_blank" rel="noreferrer" size="sm">
        <Group component="span" gap={4} wrap="nowrap">
          {docs.label}
          <Icon icon={IconExternalLink} />
          <VisuallyHidden>{t(($) => $.accessibility.opensInNewTab)}</VisuallyHidden>
        </Group>
      </Anchor>
    </Group>
  )
}

// What a resource is, after its name (docs/standards/ui.md, "Page header"): a bar from the top of
// the title's capitals to its baseline, then the type's icon and name in small dimmed text. Only
// text has a baseline, so the bar and the icon are boxes one capital high (`1cap`) in their text's
// size, which a baseline line stands on their bottom; the icon is centered in its box.
function Kind({ order, icon, label }: { order: TitleOrder; icon: ReactNode; label: string }) {
  return (
    <>
      <Flex fz={`h${order}`} h="1cap">
        <Divider orientation="vertical" />
      </Flex>
      <Group gap={6} align="baseline" wrap="nowrap" c="dimmed">
        <Box fz="sm" w="1em" h="1cap" pos="relative">
          <Center pos="absolute" inset={0}>
            {icon}
          </Center>
        </Box>
        <Text size="sm" c="dimmed">
          {label}
        </Text>
      </Group>
    </>
  )
}

// The add control reads what it adds ("Add contact"), as the empty state's button does. It is the
// filled button of its page; a section's passes `variant="default"`, as a page has one filled button
// at most (docs/standards/ui.md, "Page header").
type AddVariant = 'filled' | 'default'

// Adds in one way: opens a modal.
export function AddButton({
  label,
  variant = 'filled',
  onClick,
}: {
  label: string
  variant?: AddVariant
  onClick: () => void
}) {
  return (
    <Button variant={variant} onClick={onClick}>
      {label}
    </Button>
  )
}

// AddButtonLink's own props beside the link's, as the component type ValidateLinkOptions reads.
type AddLinkProps = (props: { label: string; variant?: AddVariant }) => ReactNode

// Adds in one way: opens the create page. The overload keeps the router's inference of `to` and
// `params` for each caller (TanStack Router's ValidateLinkOptions).
export function AddButtonLink<TRouter extends RegisteredRouter, TOptions>(
  props: ValidateLinkOptions<TRouter, TOptions, string, AddLinkProps>,
): ReactElement
export function AddButtonLink({
  label,
  variant = 'filled',
  ...link
}: ValidateLinkOptions<RegisteredRouter, unknown, string, AddLinkProps>): ReactElement {
  return (
    // Most Adds open a dialog over this page, which stays where it was scrolled; a link to a
    // create page passes `resetScroll`.
    <ButtonLink resetScroll={false} {...link} variant={variant}>
      {label}
    </ButtonLink>
  )
}

// The Add of an empty state: the header's link, as the state's one action (docs/standards/ui.md,
// "Empty states"). It keeps the scroll as AddButtonLink does. The overload is AddButtonLink's.
export function EmptyAddLink<TRouter extends RegisteredRouter, TOptions>(
  props: ValidateLinkOptions<TRouter, TOptions, string, AddLinkProps>,
): ReactElement
export function EmptyAddLink({
  label,
  ...link
}: ValidateLinkOptions<RegisteredRouter, unknown, string, AddLinkProps>): ReactElement {
  return (
    <ButtonLink resetScroll={false} {...link} variant="default">
      {label}
    </ButtonLink>
  )
}

// AddSplitButton's own props beside the link's, as the component type ValidateLinkOptions reads.
type AddSplitProps = (props: {
  label: string
  moreLabel: string
  children?: ReactNode
}) => ReactNode

// Adds one record and, beside it, in other ways (from a file): a split button. Its main part does
// what every other Add does, so the click never turns into a menu when a list gains a second way;
// the chevron opens the others, `children` being their Menu.Items. Without any, only the main part
// shows (docs/standards/ui.md, "Page header"). The overload is AddButtonLink's.
export function AddSplitButton<TRouter extends RegisteredRouter, TOptions>(
  props: ValidateLinkOptions<TRouter, TOptions, string, AddSplitProps>,
): ReactElement
export function AddSplitButton({
  label,
  moreLabel,
  children,
  ...link
}: Omit<ValidateLinkOptions<RegisteredRouter, unknown, string, AddSplitProps>, 'children'> & {
  // The link's own `children` can be a function of its state; these are Menu.Items.
  children?: ReactNode
}): ReactElement {
  const main = (
    <ButtonLink resetScroll={false} {...link}>
      {label}
    </ButtonLink>
  )
  if (!children) {
    return main
  }
  return (
    <Button.Group>
      {main}
      <Menu position="bottom-end">
        <Menu.Target>
          <Button px={8} aria-label={moreLabel}>
            <Icon icon={IconChevronDown} />
          </Button>
        </Menu.Target>
        <Menu.Dropdown>{children}</Menu.Dropdown>
      </Menu>
    </Button.Group>
  )
}
