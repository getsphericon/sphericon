import { ActionIcon, Button, Kbd } from '@mantine/core'
import { useOs } from '@mantine/hooks'
import { createSpotlight, Spotlight } from '@mantine/spotlight'
import type { SpotlightActionData, SpotlightActionGroupData } from '@mantine/spotlight'
import { IconAlertCircle, IconSearch, IconSettings } from '@tabler/icons-react'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Route as attentionRoute } from '../routes/workspaces/$workspaceId/attention.tsx'
import { Route as settingsRoute } from '../routes/workspaces/$workspaceId/settings/index.tsx'
import { useWorkspaceNavigation } from './workspaceNavigation.tsx'
import type { WorkspaceNavPage, WorkspaceNavSearch } from './WorkspaceNavLink.tsx'

// WorkspaceSearch is the header's way to a page of the Workspace by its name: Mantine's Spotlight
// over the sidebar's pages, with Needs attention and the settings, which its foot holds. The
// header's button opens it, and so do Mantine's default shortcuts (Cmd+K, Ctrl+K), which leave a
// field or an editor being typed in alone (use-hotkeys skips inputs, textareas, selects and
// contentEditable by default).
// The pages of their own come first and the groups after them, whose label would otherwise seem to
// head the page that follows. Each mount holds its own store rather than Mantine's global one,
// whose open state would outlive the layout (a test's, or a sign-out's) and open on the next.
export function WorkspaceSearch({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const os = useOs()
  const entries = useWorkspaceNavigation()
  const label = t(($) => $.header.search)
  const [[store, spotlight]] = useState(createSpotlight)

  const action = (page: WorkspaceNavPage, search?: WorkspaceNavSearch): SpotlightActionData => ({
    id: page.route.to,
    label: page.label,
    leftSection: page.icon,
    onClick: () => {
      void navigate({ to: page.route.to, params: { workspaceId }, ...(search ? { search } : {}) })
    },
  })

  const pages = entries.flatMap((entry) => ('page' in entry ? [action(entry.page)] : []))
  const groups = entries.flatMap((entry) =>
    'group' in entry
      ? [
          {
            group: entry.group.label,
            actions: entry.group.pages.map((page) => action(page, entry.group.search)),
          },
        ]
      : [],
  )
  const actions: (SpotlightActionData | SpotlightActionGroupData)[] = [
    ...pages,
    action({
      route: attentionRoute,
      label: t(($) => $.attention.title),
      icon: <IconAlertCircle size={18} />,
    }),
    action({
      route: settingsRoute,
      label: t(($) => $.nav.settings),
      icon: <IconSettings size={18} />,
    }),
    ...groups,
  ]

  return (
    <>
      <Button
        variant="default"
        visibleFrom="md"
        w={280}
        justify="space-between"
        leftSection={<IconSearch size={16} />}
        rightSection={<Kbd size="xs">{os === 'macos' ? '⌘ K' : 'Ctrl K'}</Kbd>}
        onClick={spotlight.open}
      >
        {label}
      </Button>
      <ActionIcon
        variant="default"
        size="lg"
        hiddenFrom="md"
        aria-label={label}
        title={label}
        onClick={spotlight.open}
      >
        <IconSearch size={18} />
      </ActionIcon>
      <Spotlight
        store={store}
        actions={actions}
        nothingFound={t(($) => $.header.nothingFound)}
        highlightQuery
        scrollable
        maxHeight={400}
        searchProps={{
          leftSection: <IconSearch size={18} />,
          placeholder: t(($) => $.header.searchPlaceholder),
          'aria-label': label,
        }}
      />
    </>
  )
}
