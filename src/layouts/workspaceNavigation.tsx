import {
  IconActivity,
  IconBroadcast,
  IconChartBar,
  IconHash,
  IconLayoutDashboard,
  IconMailOff,
  IconMailbox,
  IconPalette,
  IconPhoto,
  IconSend,
  IconTag,
  IconUsers,
} from '@tabler/icons-react'
import { useMatch } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../components/Icon.tsx'
import { useMessagesTabs } from '../components/pageTabSets.ts'
import type { PageTabSet } from '../components/pageTabSets.ts'
import { useAnalyticsChannelNames } from '../hooks/useAnalyticsChannelNames.ts'
import { Route as clicksByLinkRoute } from '../routes/workspaces/$workspaceId/analytics/clicks-by-link.tsx'
import { Route as eventsRoute } from '../routes/workspaces/$workspaceId/analytics/events.tsx'
import { Route as newPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { Route as recentActivityRoute } from '../routes/workspaces/$workspaceId/analytics/recent-activity.tsx'
import { Route as analyticsRoute } from '../routes/workspaces/$workspaceId/analytics/route.tsx'
import { Route as subscribedPeopleRoute } from '../routes/workspaces/$workspaceId/analytics/subscribed-people.tsx'
import { Route as summaryRoute } from '../routes/workspaces/$workspaceId/analytics/summary.tsx'
import { Route as automationsRoute } from '../routes/workspaces/$workspaceId/automations.tsx'
import { Route as brandKitRoute } from '../routes/workspaces/$workspaceId/brand-kit.tsx'
import { Route as broadcastsRoute } from '../routes/workspaces/$workspaceId/broadcasts.tsx'
import { Route as contactsRoute } from '../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as customFieldsRoute } from '../routes/workspaces/$workspaceId/custom-fields/index.tsx'
import { Route as overviewRoute } from '../routes/workspaces/$workspaceId/index.tsx'
import { Route as liveEventsRoute } from '../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as onsiteFormsRoute } from '../routes/workspaces/$workspaceId/onsite-forms.tsx'
import { Route as rulesRoute } from '../routes/workspaces/$workspaceId/rules/index.tsx'
import { Route as segmentsRoute } from '../routes/workspaces/$workspaceId/segments/index.tsx'
import { Route as suppressionsRoute } from '../routes/workspaces/$workspaceId/suppressions.tsx'
import { Route as tagsRoute } from '../routes/workspaces/$workspaceId/tags/index.tsx'
import { Route as templatesRoute } from '../routes/workspaces/$workspaceId/templates/index.tsx'
import { Route as topicsRoute } from '../routes/workspaces/$workspaceId/topics.tsx'
import { analyticsChannels, analyticsReportRoutes } from '../utils/analyticsReports.ts'
import { reportPeriodOf } from '../utils/reportPeriod.ts'
import { resourceIcons } from '../utils/resourceIcons.ts'
import type { WorkspaceNavPage, WorkspaceNavSearch } from './WorkspaceNavLink.tsx'

// A group of the Workspace's navigation; `search` rides along on every page of it.
export interface WorkspaceNavGroup {
  label: string
  icon: ReactNode
  pages: WorkspaceNavPage[]
  search?: WorkspaceNavSearch
}

// An entry of the Workspace's navigation, in its order: a page of its own or a group of pages.
export type WorkspaceNavEntry = { page: WorkspaceNavPage } | { group: WorkspaceNavGroup }

// The entry of pages that share one: it opens the first tab.
function tabbed({ title, tabs }: PageTabSet): WorkspaceNavPage {
  return { route: tabs[0].route, label: title, tabs }
}

// useWorkspaceNavigation is the Workspace's pages in the order of its sidebar, which renders them.
// A Channel adds a tab and no entry (ADR 0423).
export function useWorkspaceNavigation(): WorkspaceNavEntry[] {
  const { t } = useTranslation()
  const channelNames = useAnalyticsChannelNames()
  const messages = useMessagesTabs()
  // The analytics period rides along from one report to the next; outside analytics it is the
  // default.
  const search = useMatch({
    from: analyticsRoute.id,
    shouldThrow: false,
    select: (match) => match.search,
  })
  const period = search && reportPeriodOf(search)

  // Everything that describes or selects the people a workspace talks to.
  const people = [
    {
      route: contactsRoute,
      label: t(($) => $.nav.contacts),
      icon: <Icon icon={resourceIcons.contact} />,
    },
    {
      route: segmentsRoute,
      label: t(($) => $.nav.segments),
      icon: <Icon icon={resourceIcons.segment} />,
    },
    { route: topicsRoute, label: t(($) => $.nav.topics), icon: <Icon icon={IconHash} /> },
    { route: tagsRoute, label: t(($) => $.nav.tags), icon: <Icon icon={IconTag} /> },
    {
      route: customFieldsRoute,
      label: t(($) => $.nav.customFields),
      icon: <Icon icon={resourceIcons.onsiteForm} />,
    },
    {
      route: suppressionsRoute,
      label: t(($) => $.nav.suppressions),
      icon: <Icon icon={IconMailOff} />,
    },
  ]

  // What reacts to people on its own.
  const automations = [
    {
      route: automationsRoute,
      label: t(($) => $.nav.automations),
      icon: <Icon icon={resourceIcons.automation} />,
    },
    { route: rulesRoute, label: t(($) => $.nav.rules), icon: <Icon icon={resourceIcons.rule} /> },
  ]

  // What a message or a form is made of.
  const content = [
    {
      route: templatesRoute,
      label: t(($) => $.nav.templates),
      icon: <Icon icon={resourceIcons.template} />,
    },
    { route: brandKitRoute, label: t(($) => $.nav.brandKit), icon: <Icon icon={IconPalette} /> },
  ]

  // The reports, grouped by what they measure; every link carries the chosen window. A Channel's
  // report is current on its pages too (email's Opens by hour and Deliverability), which it links.
  // The Channels' reports come from their table, in the contract's order, so a Channel the contract
  // gains has its entry once it has its report.
  const reports = [
    { route: summaryRoute, label: t(($) => $.analytics.nav.summary) },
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

  // What went out and what came in.
  const activity = [
    { ...tabbed(messages), icon: <Icon icon={IconSend} /> },
    {
      route: liveEventsRoute,
      label: t(($) => $.liveEvents.title),
      icon: <Icon icon={IconBroadcast} />,
    },
  ]

  return [
    {
      page: {
        route: overviewRoute,
        label: t(($) => $.nav.overview),
        icon: <Icon icon={IconLayoutDashboard} />,
        exact: true,
      },
    },
    // Broadcasts go out once and are a click away; the groups and what shows on the site follow.
    {
      page: {
        route: broadcastsRoute,
        label: t(($) => $.nav.broadcasts),
        icon: <Icon icon={IconMailbox} />,
      },
    },
    {
      group: {
        label: t(($) => $.nav.automations),
        icon: <Icon icon={resourceIcons.automation} />,
        pages: automations,
      },
    },
    {
      page: {
        route: onsiteFormsRoute,
        label: t(($) => $.nav.onsite),
        icon: <Icon icon={resourceIcons.onsiteForm} />,
      },
    },
    { group: { label: t(($) => $.nav.people), icon: <Icon icon={IconUsers} />, pages: people } },
    { group: { label: t(($) => $.nav.content), icon: <Icon icon={IconPhoto} />, pages: content } },
    {
      group: {
        label: t(($) => $.nav.analytics),
        icon: <Icon icon={IconChartBar} />,
        pages: reports,
        ...(period ? { search: period } : {}),
      },
    },
    {
      group: {
        label: t(($) => $.nav.activity),
        icon: <Icon icon={IconActivity} />,
        pages: activity,
      },
    },
  ]
}
