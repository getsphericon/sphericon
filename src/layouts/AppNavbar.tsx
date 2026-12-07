import { Badge, NavLink, Stack } from '@mantine/core'
import {
  IconActivity,
  IconAlertCircle,
  IconBell,
  IconBrowser,
  IconChartBar,
  IconForms,
  IconLayoutBottombar,
  IconLayoutDashboard,
  IconMail,
  IconMailbox,
  IconMailFast,
  IconMailOff,
  IconPalette,
  IconRoute,
  IconSettings,
  IconTag,
  IconUsers,
} from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useMatch, useMatchRoute } from '@tanstack/react-router'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { useAnalyticsChannelNames } from '../hooks/useAnalyticsChannelNames.ts'
import { attentionRowsOptions } from '../hooks/useAttentionRows.ts'
import { Route as clicksByLinkRoute } from '../routes/workspaces/$workspaceId/analytics/clicks-by-link.tsx'
import { Route as eventsRoute } from '../routes/workspaces/$workspaceId/analytics/events.tsx'
import { Route as newPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { Route as recentActivityRoute } from '../routes/workspaces/$workspaceId/analytics/recent-activity.tsx'
import { Route as analyticsRoute } from '../routes/workspaces/$workspaceId/analytics/route.tsx'
import { Route as subscribedPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/subscribed-people.tsx'
import { Route as attentionRoute } from '../routes/workspaces/$workspaceId/attention.tsx'
import { Route as automationsRoute } from '../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as brandKitRoute } from '../routes/workspaces/$workspaceId/brand-kit.tsx'
import { Route as broadcastsRoute } from '../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { Route as capturedMessagesRoute } from '../routes/workspaces/$workspaceId/captured-messages/index.tsx'
import { Route as contactsRoute } from '../routes/workspaces/$workspaceId/contacts/index.tsx'
import { Route as customFieldsRoute } from '../routes/workspaces/$workspaceId/custom-fields/index.tsx'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as liveEventsRoute } from '../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as rulesRoute } from '../routes/workspaces/$workspaceId/rules/index.tsx'
import { Route as segmentsRoute } from '../routes/workspaces/$workspaceId/segments/index.tsx'
import { Route as settingsRoute } from '../routes/workspaces/$workspaceId/settings/index.tsx'
import { Route as suppressionsRoute } from '../routes/workspaces/$workspaceId/suppressions/index.tsx'
import { Route as tagsRoute } from '../routes/workspaces/$workspaceId/tags/index.tsx'
import { Route as templatesRoute } from '../routes/workspaces/$workspaceId/templates/index.tsx'
import { Route as transactionalEmailsRoute } from '../routes/workspaces/$workspaceId/transactional-emails/index.tsx'
import { analyticsChannels, analyticsReportRoutes } from '../utils/analyticsReports.ts'
import { resourceIcons } from '../utils/resourceIcons.ts'
import { WorkspaceNavLink } from './WorkspaceNavLink.tsx'
import type { WorkspaceNavPage, WorkspaceNavSearch } from './WorkspaceNavLink.tsx'

// A group of the sidebar: closed by default and open when one of its pages is being viewed.
// `search` rides along on every page of the group. The navigation stays mounted from page to page,
// so the group opens whenever the route enters it (a link outside the navigation leads there too),
// and the person may close it again; closed, it is marked active while one of its pages is viewed.
function NavGroup({
  workspaceId,
  label,
  icon,
  pages,
  search,
}: {
  workspaceId: string
  label: string
  icon: ReactNode
  pages: WorkspaceNavPage[]
  search?: WorkspaceNavSearch
}) {
  const matchRoute = useMatchRoute()
  const viewing = pages.some(({ route }) =>
    Boolean(matchRoute({ to: route.to, params: { workspaceId }, fuzzy: true })),
  )
  const [opened, setOpened] = useState(viewing)
  // Derived during render, the documented alternative to setState in an effect.
  const [wasViewing, setWasViewing] = useState(viewing)
  if (viewing !== wasViewing) {
    setWasViewing(viewing)
    if (viewing) {
      setOpened(true)
    }
  }
  return (
    <NavLink
      component="button"
      label={label}
      leftSection={icon}
      opened={opened}
      onChange={setOpened}
      active={viewing && !opened}
    >
      {pages.map((page) => (
        <WorkspaceNavLink
          key={page.route.to}
          workspaceId={workspaceId}
          page={page}
          search={search}
        />
      ))}
    </NavLink>
  )
}

// AttentionBadge is how many rows Needs attention holds, in a neutral badge whatever their
// severity, and nothing while it holds none (ADR 0209). A plain query rather than a boundary: the
// navigation stays mounted from page to page, so a read that failed or is still loading shows no
// badge and holds nothing back, and the next read the page or a later visit makes brings it in.
// The badge shows only on a successful read: TanStack Query keeps the last rows when a read
// again fails, and their count would then be stale.
function AttentionBadge({ workspaceId }: { workspaceId: string }) {
  const { data: rows = [], isSuccess } = useQuery(attentionRowsOptions(workspaceId))
  return !isSuccess || rows.length === 0 ? null : (
    <Badge variant="light" color="gray">
      {rows.length}
    </Badge>
  )
}

// AppNavbar renders the workspace-scoped sidebar: one link per section, active on the
// section's route or anything under it (the overview only on itself).
export function AppNavbar({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const channelNames = useAnalyticsChannelNames()
  // The analytics window rides along from one report to the next; outside analytics, the overview
  // included, it is the default.
  const range = useMatch({
    from: analyticsRoute.id,
    shouldThrow: false,
    select: (match) => match.search.range,
  })

  // Everything that describes or selects the people a workspace talks to.
  const people = [
    {
      route: contactsRoute,
      label: t(($) => $.nav.contacts),
      icon: <resourceIcons.contact size={18} />,
    },
    {
      route: segmentsRoute,
      label: t(($) => $.nav.segments),
      icon: <resourceIcons.segment size={18} />,
    },
    { route: tagsRoute, label: t(($) => $.nav.tags), icon: <IconTag size={18} /> },
    {
      route: customFieldsRoute,
      label: t(($) => $.nav.customFields),
      icon: <IconForms size={18} />,
    },
    {
      route: suppressionsRoute,
      label: t(($) => $.nav.suppressions),
      icon: <IconMailOff size={18} />,
    },
  ]

  const emails = [
    {
      route: templatesRoute,
      label: t(($) => $.nav.templates),
      icon: <resourceIcons.template size={18} />,
    },
    {
      route: transactionalEmailsRoute,
      label: t(($) => $.nav.transactionalEmails),
      icon: <IconMailFast size={18} />,
    },
    { route: brandKitRoute, label: t(($) => $.nav.brandKit), icon: <IconPalette size={18} /> },
    {
      route: capturedMessagesRoute,
      label: t(($) => $.nav.capturedMessages),
      icon: <resourceIcons.capturedMessage size={18} />,
    },
  ]

  // What a workspace does on its own: Automations walk a contact through steps, Rules react to
  // a single Event.
  const workflows = [
    {
      route: automationsRoute,
      label: t(($) => $.nav.automations),
      icon: <resourceIcons.automation size={18} />,
    },
    { route: rulesRoute, label: t(($) => $.nav.rules), icon: <resourceIcons.rule size={18} /> },
  ]

  // What a workspace shows on its own site. None of it exists yet: the pages are announced, not linked.
  const website = [
    { label: t(($) => $.nav.forms), icon: <IconForms size={18} /> },
    { label: t(($) => $.nav.popups), icon: <IconLayoutBottombar size={18} /> },
    { label: t(($) => $.nav.banners), icon: <IconBell size={18} /> },
  ]

  // The reports, grouped by what they measure; every link carries the chosen window. A Channel's
  // report is current on its pages too (email's Opens by hour and Deliverability), which it links.
  // The Channels' reports come from their table, in the contract's order, so a Channel the contract
  // gains has its entry once it has its report.
  const reports = [
    { route: newPeopleRoute, label: t(($) => $.analytics.nav.newPeople) },
    { route: subscribedPeopleRoute, label: t(($) => $.analytics.nav.subscribedPeople) },
    ...analyticsChannels.map((channel) => ({
      route: analyticsReportRoutes[channel],
      label: channelNames[channel],
    })),
    { route: clicksByLinkRoute, label: t(($) => $.analytics.nav.clicksByLink) },
    { route: recentActivityRoute, label: t(($) => $.recentActivity.title) },
    { route: eventsRoute, label: t(($) => $.analytics.nav.events) },
  ]

  return (
    <Stack gap="xs">
      <WorkspaceNavLink
        workspaceId={workspaceId}
        page={{
          route: overviewRoute,
          label: t(($) => $.nav.overview),
          icon: <IconLayoutDashboard size={18} />,
          exact: true,
        }}
      />
      <WorkspaceNavLink
        workspaceId={workspaceId}
        page={{
          route: attentionRoute,
          label: t(($) => $.attention.title),
          icon: <IconAlertCircle size={18} />,
          rightSection: <AttentionBadge workspaceId={workspaceId} />,
        }}
      />
      <NavGroup
        workspaceId={workspaceId}
        label={t(($) => $.nav.people)}
        icon={<IconUsers size={18} />}
        pages={people}
      />
      <WorkspaceNavLink
        workspaceId={workspaceId}
        page={{
          route: broadcastsRoute,
          label: t(($) => $.nav.broadcasts),
          icon: <IconMailbox size={18} />,
        }}
      />
      <NavGroup
        workspaceId={workspaceId}
        label={t(($) => $.nav.emails)}
        icon={<IconMail size={18} />}
        pages={emails}
      />
      <NavGroup
        workspaceId={workspaceId}
        label={t(($) => $.nav.workflows)}
        icon={<IconRoute size={18} />}
        pages={workflows}
      />
      <NavLink
        component="button"
        label={t(($) => $.nav.website)}
        leftSection={<IconBrowser size={18} />}
      >
        {website.map((item) => (
          <NavLink
            key={item.label}
            label={item.label}
            leftSection={item.icon}
            rightSection={<Badge variant="light">{t(($) => $.nav.soon)}</Badge>}
            disabled
          />
        ))}
      </NavLink>
      <NavGroup
        workspaceId={workspaceId}
        label={t(($) => $.nav.analytics)}
        icon={<IconChartBar size={18} />}
        pages={reports}
        search={{ range }}
      />
      <WorkspaceNavLink
        workspaceId={workspaceId}
        page={{
          route: liveEventsRoute,
          label: t(($) => $.liveEvents.title),
          icon: <IconActivity size={18} />,
        }}
      />
      <WorkspaceNavLink
        workspaceId={workspaceId}
        page={{
          route: settingsRoute,
          label: t(($) => $.nav.settings),
          icon: <IconSettings size={18} />,
        }}
      />
    </Stack>
  )
}
