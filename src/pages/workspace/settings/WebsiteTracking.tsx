import {
  Anchor,
  Badge,
  Box,
  Code,
  Group,
  SegmentedControl,
  Stack,
  Switch,
  Tabs,
  Text,
  Title,
} from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Trans, useTranslation } from 'react-i18next'

import { HighlightedCode } from '../../../components/HighlightedCode.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import {
  siteTrackingDomainsListOptions,
  siteWorkspacesSetTrackerConsentMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { useWebsiteActivity } from '../../../hooks/useWebsiteActivity.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as domainsRoute } from '../../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { can } from '../../../utils/permissions.ts'

function WebsiteActivity({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const statusQuery = useWebsiteActivity(workspaceId)
  const lastEvent = statusQuery.data?.items[0]
  if (statusQuery.isPending) {
    return <Text size="sm">{t(($) => $.settings.installStatusChecking)}</Text>
  }
  if (statusQuery.isError) {
    return <Text size="sm">{t(($) => $.settings.installStatusUnavailable)}</Text>
  }
  if (!lastEvent) {
    return <Text size="sm">{t(($) => $.settings.installStatusWaiting)}</Text>
  }

  return (
    <Group gap="sm">
      <Badge color="teal">{t(($) => $.settings.installStatusReceived)}</Badge>
      <Text size="sm">
        {t(($) => $.settings.dataSources.lastActivity)}{' '}
        <RelativeTime value={lastEvent.receivedAt} />
      </Text>
    </Group>
  )
}

// Run the sample through the same /collect endpoint as the installed tracker.
function collectEventCommand(trackerUrl: string, collectKey: string, action: string) {
  const body = JSON.stringify({ events: [{ visitorId: 'test', action }] })
  return [
    `curl -X POST "${trackerUrl}/collect/events" \\`,
    `  -H "content-type: application/json" \\`,
    `  -H "x-collect-key: ${collectKey}" \\`,
    `  -d '${body}'`,
  ].join('\n')
}

function TestEvent({ collectKey, trackerUrl }: { collectKey: string; trackerUrl: string }) {
  const { t } = useTranslation()
  const command = collectEventCommand(trackerUrl, collectKey, 'test.event')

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

const MOBILE_SAMPLE_ACTION = 'app.setup_test'

function MobileSetup({
  workspace,
  trackerUrl,
}: {
  workspace: SiteWorkspaceResource
  trackerUrl: string
}) {
  const { t } = useTranslation()
  const command = collectEventCommand(trackerUrl, workspace.collectKey, MOBILE_SAMPLE_ACTION)
  return (
    <Stack gap="sm">
      <Text>{t(($) => $.settings.dataSources.mobileInstructions)}</Text>
      <Text>{t(($) => $.settings.dataSources.mobileTestInstructions)}</Text>
      <HighlightedCode
        code={command}
        language="bash"
        copyLabel={t(($) => $.settings.dataSources.copySampleRequest)}
      />
      <AnchorLink
        to={liveEventsRoute.to}
        params={{ workspaceId: workspace.id }}
        search={{ source: 'browser', call: 'event', action: MOBILE_SAMPLE_ACTION, page: 1 }}
        size="sm"
      >
        {t(($) => $.settings.viewActivity)}
      </AnchorLink>
    </Stack>
  )
}

function TrackingSection({
  collectKey,
  formUrl,
  trackerUrl,
}: {
  collectKey: string
  formUrl: string
  trackerUrl: string
}) {
  const { t } = useTranslation()
  const [method, setMethod] = useState<'direct' | 'tagManager'>('direct')
  // The stub creates the command queue the tracker drains once t.js has loaded, so
  // `_omq.push(['track', …])` works from the first line while t.js loads asynchronously.
  const snippet = `<script>
  window._omq = window._omq || [];
  _omq.push(['init', { collectKey: ${JSON.stringify(collectKey)}, baseUrl: ${JSON.stringify(trackerUrl)} }]);
  (function () {
    var s = document.createElement('script');
    s.async = true;
    s.src = ${JSON.stringify(`${formUrl}/t.js`)};
    document.head.appendChild(s);
  })();
</script>`

  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.settings.trackingTitle)}
      </Title>
      <SegmentedControl
        role="radiogroup"
        aria-label={t(($) => $.settings.dataSources.webMethod)}
        mb="sm"
        data={[
          { value: 'direct', label: t(($) => $.settings.dataSources.webDirect) },
          { value: 'tagManager', label: t(($) => $.settings.dataSources.webTagManager) },
        ]}
        value={method}
        onChange={setMethod}
      />
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {method === 'direct'
          ? t(($) => $.settings.trackingDescription)
          : t(($) => $.settings.dataSources.webTagManagerInstructions)}
      </Text>
      <HighlightedCode
        code={snippet}
        language="html"
        copyLabel={t(($) => $.settings.dataSources.copySnippet)}
      />
    </Box>
  )
}

export function TrackerConsentSetting({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const mutation = useResourceMutation({
    mutation: siteWorkspacesSetTrackerConsentMutation(),
    errorTitle: t(($) => $.settings.trackerConsent.error),
  })
  return (
    <Stack gap="xs">
      {can(workspace, 'workspace:update') ? (
        <Switch
          checked={workspace.requireTrackerConsent}
          disabled={mutation.isPending}
          label={t(($) => $.settings.trackerConsent.label)}
          description={t(($) => $.settings.trackerConsent.description)}
          onChange={(event) =>
            mutation.mutate({
              path: { workspaceId: workspace.id },
              body: {
                requireTrackerConsent: event.currentTarget.checked,
                revision: workspace.revision,
              },
            })
          }
        />
      ) : (
        <Text size="sm">
          {workspace.requireTrackerConsent
            ? t(($) => $.settings.trackerConsent.required)
            : t(($) => $.settings.trackerConsent.notRequired)}
        </Text>
      )}
      <Anchor href={docsLink('guide-tracker-consent')} target="_blank" rel="noreferrer" size="sm">
        {t(($) => $.settings.trackerConsent.guide)}
      </Anchor>
    </Stack>
  )
}

// The current serving Tracking domain receives events. The Instance's tracker origin handles
// events otherwise, including while the domain list loads or fails.
export function TrackerSetup({ workspace }: { workspace: SiteWorkspaceResource }) {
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
      <Tabs defaultValue="web" keepMounted={false}>
        <Tabs.List aria-label={t(($) => $.settings.dataSources.installation)}>
          <Tabs.Tab value="web">{t(($) => $.settings.dataSources.web)}</Tabs.Tab>
          <Tabs.Tab value="mobile">{t(($) => $.settings.dataSources.mobile)}</Tabs.Tab>
        </Tabs.List>
        <Tabs.Panel value="web" pt="md">
          <Stack gap="xl">
            <TrackingSection
              collectKey={workspace.collectKey}
              formUrl={workspace.formUrl}
              trackerUrl={trackerUrl}
            />
            <Stack gap="xs">
              <Title order={4}>{t(($) => $.settings.installStatusTitle)}</Title>
              <Text size="sm">
                <Trans
                  t={t}
                  i18nKey={($) => $.settings.dataSources.webVerify}
                  components={{ code: <Code /> }}
                />
              </Text>
              <WebsiteActivity workspaceId={workspace.id} />
              <AnchorLink
                to={liveEventsRoute.to}
                params={{ workspaceId: workspace.id }}
                search={{ source: 'browser', page: 1 }}
                size="sm"
              >
                {t(($) => $.settings.viewActivity)}
              </AnchorLink>
            </Stack>
            <TestEvent collectKey={workspace.collectKey} trackerUrl={trackerUrl} />
          </Stack>
        </Tabs.Panel>
        <Tabs.Panel value="mobile" pt="md">
          <MobileSetup workspace={workspace} trackerUrl={trackerUrl} />
        </Tabs.Panel>
      </Tabs>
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
      <Anchor href={docsLink('guide-tracking')} target="_blank" rel="noreferrer" size="sm">
        {t(($) => $.settings.sendEventsGuideLink)}
      </Anchor>
    </Stack>
  )
}
