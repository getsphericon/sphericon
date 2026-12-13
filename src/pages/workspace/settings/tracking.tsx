import { Anchor, Box, Badge, Group, Stack, Text, Title } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { Trans, useTranslation } from 'react-i18next'

import { HighlightedCode } from '../../../components/HighlightedCode.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import {
  siteEventsListOptions,
  siteTrackingDomainsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../../generated/site/types.gen.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as domainsRoute } from '../../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as trackingRoute } from '../../../routes/workspaces/$workspaceId/settings/tracking.tsx'
import { DOCS_URL, REPOSITORY_DOCS_URL } from '../../../utils/docs.ts'
import { can } from '../../../utils/permissions.ts'
import { EventSourcesSection } from './EventSourcesSection.tsx'
import { IdentitySecretSection } from './IdentitySecretSection.tsx'
import { LinkIdentitySection } from './LinkIdentitySection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// InstallStatus polls the events feed and tells the user whether their tracker
// is connected yet. Accurate only because the dashboard no longer self-tracks
// into the workspace (see App.tsx) — every event here comes from their own site.
function InstallStatus({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const statusQuery = useQuery({
    ...siteEventsListOptions({
      path: { workspaceId },
      query: { page: 1, pageSize: 1 },
    }),
    refetchInterval: 5000,
  })

  const totalItems = statusQuery.data?.totalItems ?? 0
  const received = totalItems > 0

  return (
    <Group mt="md" gap="sm">
      <Text fw={600}>{t(($) => $.settings.installStatusTitle)}:</Text>
      {received ? (
        <Badge color="teal" variant="light">
          {t(($) => $.settings.installStatusReceived)} ({formatNumber(totalItems)})
        </Badge>
      ) : (
        <Badge color="gray" variant="light">
          {t(($) => $.settings.installStatusWaiting)}
        </Badge>
      )}
      <AnchorLink to={liveEventsRoute.to} params={{ workspaceId }} size="sm">
        {t(($) => $.settings.viewActivity)}
      </AnchorLink>
    </Group>
  )
}

// TestEvent shows a copy-paste curl command that posts a real event through the
// /collect pipeline (RudderStack-style): the user runs it, then watches it land
// in the activity feed. No in-app injection, so test traffic stays explicit.
function TestEvent({ collectKey, trackerUrl }: { collectKey: string; trackerUrl: string }) {
  const { t } = useTranslation()
  const command = [
    `curl -X POST "${trackerUrl}/collect/events" \\`,
    `  -H "content-type: application/json" \\`,
    `  -H "x-collect-key: ${collectKey}" \\`,
    `  -d '{"events":[{"visitorId":"test","action":"test.event"}]}'`,
  ].join('\n')

  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.settings.testEventTitle)}
      </Title>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.testEventDescription)}
      </Text>
      <HighlightedCode code={command} language="bash" />
    </Box>
  )
}

// TrackingSection shows the embed snippet customers paste into their site. The host is the
// Workspace's Tracking domain while it serves, the Instance's tracker origin otherwise; the collect
// key identifies the workspace.
function TrackingSection({
  collectKey,
  trackerUrl,
  workspaceId,
}: {
  collectKey: string
  trackerUrl: string
  workspaceId: string
}) {
  const { t } = useTranslation()
  // The stub creates the command queue the tracker drains once t.js has loaded, so
  // `_omq.push(['track', …])` works from the first line while t.js loads asynchronously.
  const snippet = `<script>
  window._omq = window._omq || [];
  _omq.push(['init', { collectKey: ${JSON.stringify(collectKey)}, baseUrl: ${JSON.stringify(trackerUrl)} }]);
  (function () {
    var s = document.createElement('script');
    s.async = true;
    s.src = ${JSON.stringify(`${trackerUrl}/t.js`)};
    document.head.appendChild(s);
  })();
</script>`

  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.settings.trackingTitle)}
      </Title>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.trackingDescription)}
      </Text>
      <HighlightedCode code={snippet} language="html" />
      <InstallStatus workspaceId={workspaceId} />
    </Box>
  )
}

function SendEvents() {
  const { t } = useTranslation()
  const serverGuide = `${REPOSITORY_DOCS_URL}/sdks/README.md`
  const links = [
    { href: `${DOCS_URL}/guide/tracking`, label: t(($) => $.settings.sendEventsGuideLink) },
    { href: `${DOCS_URL}/sdk/analytics/`, label: t(($) => $.settings.browserSdkLink) },
    {
      href: `${REPOSITORY_DOCS_URL}/packages/node/README.md`,
      label: t(($) => $.settings.nodeSdkLink),
    },
    { href: `${serverGuide}#go`, label: 'Go' },
    { href: `${serverGuide}#java`, label: 'Java' },
    { href: `${serverGuide}#c`, label: 'C#' },
    { href: `${serverGuide}#python`, label: 'Python' },
    { href: `${serverGuide}#php`, label: 'PHP' },
    { href: `${serverGuide}#ruby`, label: 'Ruby' },
  ]

  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.settings.sendEventsTitle)}
      </Title>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.sendEventsDescription)}
      </Text>
      <Stack gap="xs">
        {links.map((link) => (
          <Anchor key={link.href} href={link.href} target="_blank" rel="noreferrer" size="sm">
            {link.label}
          </Anchor>
        ))}
      </Stack>
    </Box>
  )
}

// TrackerSetup builds the snippet and the test command on the host the Workspace's tracking is
// served on (ADR 0071): its current Tracking domain while that serves, the Instance's tracker origin
// otherwise (and while the list loads or fails, or when the Instance offers no Tracking domains). The
// Tracking domain itself is set up on Domains (ADR 0220), which the page links to while the Instance
// offers one.
function TrackerSetup({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const domainsQuery = useQuery({
    ...siteTrackingDomainsListOptions({ path: { workspaceId: workspace.id } }),
    enabled: Boolean(workspace.trackingTarget),
  })
  const current = domainsQuery.data?.find((domain) => domain.rotationState === 'current')
  const trackerUrl =
    current?.servingState === 'serving' ? `https://${current.host}` : workspace.trackerUrl

  return (
    <Stack gap="xl">
      <TrackingSection
        collectKey={workspace.collectKey}
        trackerUrl={trackerUrl}
        workspaceId={workspace.id}
      />
      <TestEvent collectKey={workspace.collectKey} trackerUrl={trackerUrl} />
      {can(workspace, 'tokens:manage') && <IdentitySecretSection workspaceId={workspace.id} />}
      {can(workspace, 'event_sources:manage') && <EventSourcesSection workspaceId={workspace.id} />}
      <LinkIdentitySection workspace={workspace} />
      {workspace.trackingTarget ? (
        <Text size="sm" c="dimmed">
          <Trans
            t={t}
            i18nKey={($) => $.settings.trackingDomainNote}
            components={{
              domains: (
                <AnchorLink to={domainsRoute.to} params={{ workspaceId: workspace.id }} size="sm" />
              ),
            }}
          />
        </Text>
      ) : null}
      <SendEvents />
    </Stack>
  )
}

export function TrackingPage() {
  const { t } = useTranslation()
  const { workspaceId } = trackingRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.tracking)}>
      {(workspace) => <TrackerSetup workspace={workspace} />}
    </SettingsFrame>
  )
}
