import { Button, DataList, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { uniq } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { siteIntegrationsTestSendMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteIntegrationResource,
  SiteSetupSender,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { can } from '../../utils/permissions.ts'
import { headerControl } from '../headerControl.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { BusinessDetailsSetup } from './BusinessDetailsSetup.tsx'
import { DeliveryNoticesSetup } from './DeliveryNoticesSetup.tsx'
import { senderDomain } from './senderDomain.ts'
import { deliveryFeedback, senderSetupOptions, takesDeliveryNotices } from './senderSetup.ts'
import { SendingDomainSetup } from './SendingDomainSetup.tsx'
import { SetupSection } from './SetupSection.tsx'

// SenderSetupSections is everything left to do for a set of senders, each part a section that is
// done, or to do and open, in any order: the Sending domain of each distinct domain with its DNS
// records, the delivery notifications of each sender that takes them, the business details of
// marketing email, and the readiness for marketing and Transactional email with a test send. A part
// that does not apply to the senders' Channel or Provider is not shown. Nothing is stored: each
// part reads the checks the app already makes.
export function SenderSetupSections({
  workspace,
  senders,
}: {
  workspace: SiteWorkspaceResource
  senders: SiteIntegrationResource[]
}) {
  const { t } = useTranslation()
  const { data: setup } = useSuspenseQuery(senderSetupOptions(workspace.id))
  const canManage = can(workspace, 'integrations:manage')
  const email = senders.filter(({ channel }) => channel === 'email')
  const readiness = email.flatMap(({ id }) => setup.senders.find((entry) => entry.id === id) ?? [])
  const domains = uniq(senders.map((sender) => senderDomain(sender)).filter(Boolean))
  const section = (key: string, children: React.ReactNode) => (
    <QueryBoundary
      key={key}
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.sendingDomains.loadError)}
    >
      {children}
    </QueryBoundary>
  )
  return (
    <Stack gap="xl">
      {email.length > 0 &&
        section(
          'readiness',
          <ReadinessSection workspace={workspace} senders={email} readiness={readiness} />,
        )}
      {domains.map((domain) =>
        section(`domain-${domain}`, <SendingDomainSetup workspace={workspace} domain={domain} />),
      )}
      {senders
        .filter((sender) => takesDeliveryNotices(sender))
        .map((sender) =>
          section(
            `notices-${sender.id}`,
            <DeliveryNoticesSetup
              workspaceId={workspace.id}
              sender={sender}
              canManage={canManage}
            />,
          ),
        )}
      {readiness.length > 0 &&
        section(
          'business',
          <BusinessDetailsSetup
            workspace={workspace}
            needsPostalAddress={readiness.some(({ needsPostalAddress }) => needsPostalAddress)}
            needsConsent={readiness.some(({ needsConsent }) => needsConsent)}
          />,
        )}
    </Stack>
  )
}

// Marketing and Transactional email, each on a line, and a test send through every ready sender.
function ReadinessSection({
  workspace,
  senders,
  readiness,
}: {
  workspace: SiteWorkspaceResource
  senders: SiteIntegrationResource[]
  readiness: SiteSetupSender[]
}) {
  const { t } = useTranslation()
  const marketing = readiness.some(({ status }) => status === 'ready')
  const transactional = readiness.some(({ transactionalReady }) => transactionalReady)
  const canTest = can(workspace, 'integrations:manage')
  const ready = readiness.flatMap((entry) =>
    entry.status === 'ready' || entry.transactionalReady
      ? (senders.find(({ id }) => id === entry.id) ?? [])
      : [],
  )
  return (
    <SetupSection
      title={t(($) => $.settings.sendingProviders.setup.readinessTitle)}
      actions={
        canTest &&
        ready.length > 0 && (
          <Button.Group>
            {ready.map((sender) => (
              <TestSend key={sender.id} workspaceId={workspace.id} sender={sender} />
            ))}
          </Button.Group>
        )
      }
    >
      <DataList>
        <ReadinessRow
          label={t(($) => $.settings.sendingProviders.setup.marketingTitle)}
          ready={marketing}
        />
        <ReadinessRow
          label={t(($) => $.settings.sendingProviders.setup.transactionalTitle)}
          ready={transactional}
          why={
            !transactional && readiness.some(({ routeReady }) => routeReady)
              ? t(($) => $.settings.sendingProviders.emailSetupDetails.transactionalDefaultRequired)
              : undefined
          }
        />
        {readiness
          .filter(({ routeReady }) => !routeReady)
          .map(({ id, name, routeHold }) => (
            <ReadinessRow
              key={id}
              label={name}
              ready={false}
              why={
                routeHold
                  ? t(($) => $.holdReasons[routeHold])
                  : t(($) => $.settings.sendingProviders.emailSetupDetails.routeUnavailable)
              }
            />
          ))}
        {/* A sender whose Provider offers no way to set up delivery notifications has no section for
            them, and still says that bounces and complaints do not come back. */}
        {senders
          .filter((sender) => deliveryFeedback(sender)?.warning === 'noAdapter')
          .map((sender) => (
            <ReadinessRow
              key={sender.id}
              label={sender.name}
              ready
              why={t(($) => $.settings.integrations.feedback.missing)}
            />
          ))}
      </DataList>
    </SetupSection>
  )
}

function ReadinessRow({
  label,
  ready,
  why,
}: {
  label: string
  ready: boolean
  why?: string | undefined
}) {
  const { t } = useTranslation()
  return (
    <DataList.Item>
      <DataList.ItemLabel>{label}</DataList.ItemLabel>
      <DataList.ItemValue>
        <Stack gap={2}>
          <Text size="sm" c={ready ? 'teal' : 'dimmed'}>
            {ready
              ? t(($) => $.settings.sendingProviders.setup.ready)
              : t(($) => $.settings.sendingProviders.setup.notReady)}
          </Text>
          {why && (
            <Text size="sm" c="dimmed">
              {why}
            </Text>
          )}
        </Stack>
      </DataList.ItemValue>
    </DataList.Item>
  )
}

function TestSend({
  workspaceId,
  sender,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
}) {
  const { t } = useTranslation()
  const test = useResourceMutation({
    mutation: siteIntegrationsTestSendMutation(),
    errorTitle: t(($) => $.settings.sendingProviders.emailSetupDetails.testError),
    invalidate: false,
    // The outcome of the send is a toast (ui.md "Errors"), not an alert left on the page.
    successMessage: (result) =>
      result.sender === 'system'
        ? t(($) => $.settings.sendingProviders.emailSetupDetails.testSentSystem, {
            from: result.from,
          })
        : t(($) => $.settings.sendingProviders.emailSetupDetails.testSent, { from: result.from }),
  })
  return (
    <Button
      {...headerControl}
      loading={test.isPending}
      onClick={() => test.mutate({ path: { workspaceId, id: sender.id } })}
    >
      {t(($) => $.settings.sendingProviders.setup.sendTestFrom, { name: sender.name })}
    </Button>
  )
}
