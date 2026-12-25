import {
  Anchor,
  Breadcrumbs,
  Button,
  Group,
  MantineThemeProvider,
  Menu,
  Stack,
  Text,
  Title,
  VisuallyHidden,
} from '@mantine/core'
import type { TitleOrder } from '@mantine/core'
import { IconChevronDown } from '@tabler/icons-react'
import type { RegisteredRouter, ValidateLinkOptions } from '@tanstack/react-router'
import type { ComponentProps, ReactElement, ReactNode } from 'react'
import { use } from 'react'
import { createPortal } from 'react-dom'
import { useTranslation } from 'react-i18next'

import { trailTheme } from '../theme.tsx'
import { docsLink } from '../utils/docs.ts'
import { Icon } from './Icon.tsx'
import { conceptGuides } from './pageConcepts.ts'
import type { PageConcept } from './pageConcepts.ts'
import { PageTrailContext } from './pageTrailContext.ts'
import { ButtonLink } from './RouterLink.tsx'

// The heading of a page (order 1) or of a section's collection (order 2): its name at the left and
// its controls, the children, at the right (docs/standards/ui.md, "Page header"). A collection's
// control is one of AddButton, AddButtonLink or AddSplitButton below, so every collection adds the
// same way; what acts on the table is in its toolbar. `leftSection` and `rightSection` sit at the
// sides of the name, centered on its line, as Mantine's own sections do. `trail` is the links to
// the pages this one is under, its list first: the shell's header shows them between the shell's
// home and the page itself (PageTrailContext), so a list passes none. `description` is the concept
// the page is about, said in one line under the name with a link to its guide.
export function PageHeader({
  title,
  headingProps,
  order = 1,
  trail,
  leftSection,
  rightSection,
  description,
  children,
}: {
  title: ReactNode
  headingProps?: Pick<ComponentProps<typeof Title>, 'id' | 'ref' | 'tabIndex'>
  order?: TitleOrder
  trail?: ReactElement | ReactElement[]
  leftSection?: ReactNode
  rightSection?: ReactNode
  description?: PageConcept | undefined
  children?: ReactNode
}) {
  const inShell = use(PageTrailContext) !== null
  return (
    <Stack gap="xs" mb={order === 1 ? 'md' : 'sm'}>
      {order === 1 && (inShell || trail) ? <Trail current={title}>{trail}</Trail> : null}
      <Group justify="space-between" align="center" wrap={trail ? 'wrap' : 'nowrap'}>
        <Group gap="sm" wrap="nowrap">
          {leftSection}
          <Title {...headingProps} order={order}>
            {title}
          </Title>
          {rightSection}
        </Group>
        {children}
      </Group>
      {description ? <Description concept={description} /> : null}
    </Stack>
  )
}

// The width a long name is cut at in the path: the title right below says it in full.
const CURRENT_MAX_WIDTH = 200

// In the shell's header the path has one line: what does not fit goes into Mantine's menu, the page
// itself last.
function Trail({
  current,
  children,
}: {
  current: ReactNode
  children?: ReactElement | ReactElement[] | undefined
}) {
  const { t } = useTranslation()
  const shell = use(PageTrailContext)
  const slot = shell?.slot ?? null
  const path = (
    <MantineThemeProvider theme={trailTheme}>
      <Breadcrumbs
        collapse={slot !== null}
        minVisibleItems={1}
        aria-label={t(($) => $.nav.breadcrumbs)}
        overflowButtonProps={{ 'aria-label': t(($) => $.nav.breadcrumbsHidden) }}
      >
        {shell?.home}
        {children}
        <Text aria-current="page" c="dimmed" fz="inherit" truncate maw={CURRENT_MAX_WIDTH}>
          {current}
        </Text>
      </Breadcrumbs>
    </MantineThemeProvider>
  )
  return slot ? createPortal(path, slot) : path
}

function Description({ concept }: { concept: PageConcept }) {
  const { t } = useTranslation()
  const guide = conceptGuides[concept]
  return (
    <Group gap="xs">
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.pageConcepts[concept])}
      </Text>
      <Anchor href={docsLink(guide)} target="_blank" rel="noreferrer" size="sm">
        {t(($) => $.guides[guide])}
        <VisuallyHidden> {t(($) => $.accessibility.opensInNewTab)}</VisuallyHidden>
      </Anchor>
    </Group>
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
