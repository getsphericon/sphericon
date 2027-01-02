import {
  IconActivity,
  IconBroadcast,
  IconChartBar,
  IconLayoutDashboard,
  IconMailOff,
  IconMailbox,
  IconPalette,
  IconPhoto,
  IconSend,
  IconTag,
  IconUsers,
} from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../components/Icon.tsx'
import {
  useChannelReportTabs,
  useEventsTabs,
  useMessagesTabs,
  usePeopleReportTabs,
} from '../components/pageTabSets.ts'
import type { PageTabSet } from '../components/pageTabSets.ts'
import { useCarriedPeriod } from '../hooks/useCarriedPeriod.ts'
import { Route as adLinksRoute } from '../routes/workspaces/$workspaceId/analytics/ad-links.tsx'
import { Route as adSpendRoute } from '../routes/workspaces/$workspaceId/analytics/ad-spend.tsx'
import { Route as campaignsRoute } from '../routes/workspaces/$workspaceId/analytics/campaigns.tsx'
import { Route as clicksByLinkRoute } from '../routes/workspaces/$workspaceId/analytics/clicks-by-link.tsx'
import { Route as controlGroupRoute } from '../routes/workspaces/$workspaceId/analytics/control-group.tsx'
import { Route as resultsRoute } from '../routes/workspaces/$workspaceId/analytics/results.tsx'
import { Route as summaryRoute } from '../routes/workspaces/$workspaceId/analytics/summary.tsx'
import { Route as automationsRoute } from '../routes/workspaces/$workspaceId/automations.tsx'
import { Route as brandKitRoute } from '../routes/workspaces/$workspaceId/brand-kit.tsx'
import { Route as broadcastSeriesRoute } from '../routes/workspaces/$workspaceId/broadcast-series.tsx'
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
  const messages = useMessagesTabs()
  const channelReports = useChannelReportTabs()
  const peopleReports = usePeopleReportTabs()
  const events = useEventsTabs()
  // The analytics period rides along from one report to the next; outside analytics it is the
  // default.
  const period = useCarriedPeriod()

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

  // The reports, grouped by what they measure; every link carries the chosen window.
  const reports = [
    { route: summaryRoute, label: t(($) => $.analytics.nav.summary) },
    tabbed(channelReports),
    tabbed(peopleReports),
    { route: clicksByLinkRoute, label: t(($) => $.analytics.nav.clicksByLink) },
    tabbed(events),
    { route: resultsRoute, label: t(($) => $.settings.results.title) },
    { route: campaignsRoute, label: t(($) => $.analytics.campaigns.title) },
    { route: adSpendRoute, label: t(($) => $.adSpend.title) },
    { route: adLinksRoute, label: t(($) => $.adLinks.title) },
    { route: controlGroupRoute, label: t(($) => $.settings.controlGroup.title) },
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
    // Broadcasts and the series that make them are a click away; the groups and what shows on the site follow.
    {
      page: {
        route: broadcastsRoute,
        label: t(($) => $.nav.broadcasts),
        icon: <Icon icon={IconMailbox} />,
      },
    },
    {
      page: {
        route: broadcastSeriesRoute,
        label: t(($) => $.nav.broadcastSeries),
        icon: <Icon icon={resourceIcons.broadcastSeries} />,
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
