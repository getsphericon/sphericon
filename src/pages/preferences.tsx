import { Card, Divider, Loader, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../components/ApiErrorAlert.tsx'
import { CenteredLayout } from '../components/CenteredLayout.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { PublicBrand, PublicBrandButton } from '../components/PublicBrand.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import type {
  SendingSource,
  SitePreferenceChannel,
  SitePreferencePage,
  SitePreferenceSource,
  SitePreferenceTopic,
  SitePreferenceTracking,
  SitePreferenceGrant,
  SitePublicBrand,
} from '../generated/site-orval/models.ts'
import {
  getSitePublicPreferencesReadSuspenseQueryOptions,
  useSitePublicPreferencesCreateOptOut,
  useSitePublicPreferencesCreateReturn,
  useSitePublicPreferencesCreateEngagementTrackingRefusal,
  useSitePublicPreferencesCreateEngagementTrackingGrant,
  useSitePublicPreferencesCreateFreshLink,
  useSitePublicPreferencesCreateConfirmationRequest,
} from '../generated/site-orval/site-consent/site-consent.ts'
import { Route } from '../routes/preferences.tsx'
import {
  hasErrorStatus,
  isForbiddenError,
  isInvalidReferenceError,
  isRateLimitedError,
} from '../utils/apiErrors.ts'
import { preferenceState } from '../utils/preferenceState.ts'

export function PreferencesPage() {
  const { token } = Route.useSearch()
  const { t } = useTranslation()
  return (
    <CenteredLayout maw={560} align="center">
      <Card withBorder w="100%" padding="md">
        {token ? (
          <QueryBoundary
            fallback={<Loader />}
            errorTitle={t(($) => $.preferences.loadFailed)}
            renderError={(error) =>
              isInvalidReferenceError(error) || hasErrorStatus(error, [404]) ? (
                <InvalidLink />
              ) : undefined
            }
          >
            <Preferences token={token} />
          </QueryBoundary>
        ) : (
          <InvalidLink />
        )}
      </Card>
    </CenteredLayout>
  )
}

function InvalidLink() {
  const { t } = useTranslation()
  return (
    <Stack align="center" gap="sm">
      <PageHeader title={t(($) => $.preferences.invalidTitle)} />
      <Text ta="center">{t(($) => $.preferences.invalidBody)}</Text>
    </Stack>
  )
}

function sourceKey(source: SendingSource) {
  return source.automationId ?? (source.topicId ? `topic:${source.topicId}` : source.kind)
}

// What the Channel's marketing is called.
type MarketingNoun = 'mail' | 'messages'

// `transactional`: the Channel has Transactional messages, which the full opt-out does not stop.
const channelDisplay: Record<
  SitePreferenceChannel,
  {
    startRestoresSources?: boolean
    phoneSuffix: boolean
    channelWideStop: boolean
    transactional: boolean
    marketing: MarketingNoun
  }
> = {
  email: { phoneSuffix: false, channelWideStop: false, transactional: true, marketing: 'mail' },
  sms: { phoneSuffix: true, channelWideStop: true, transactional: false, marketing: 'messages' },
  telegram: {
    phoneSuffix: false,
    channelWideStop: false,
    transactional: false,
    marketing: 'messages',
  },
  whatsapp: {
    startRestoresSources: true,
    phoneSuffix: true,
    channelWideStop: false,
    transactional: false,
    marketing: 'messages',
  },
}

function standsOptedOutOfAll(sources: SitePreferenceSource[]) {
  return sources.some(({ source, state }) => source.kind === 'everything' && state === 'opted_out')
}

// The link's source, to be shown first and alone, and the rest of the sources and Topics without it.
function splitByFirstAction(page: SitePreferencePage) {
  const firstKey = page.firstAction && sourceKey(page.firstAction)
  const firstTopic = page.topics.find(({ source }) => sourceKey(source.source) === firstKey)
  const first = page.sources.find(({ source }) => sourceKey(source) === firstKey)
  // A link sent before its Automation joined a Topic names the Automation under that Topic.
  const firstNested = page.topics
    .flatMap(({ automations }) => automations)
    .find(({ source }) => sourceKey(source) === firstKey)
  const others = page.sources.filter(({ source }) => sourceKey(source) !== firstKey)
  const topics = page.topics
    .filter((topic) => topic !== firstTopic)
    .map((topic) => ({
      ...topic,
      automations: topic.automations.filter(({ source }) => sourceKey(source) !== firstKey),
    }))
  return { first, firstNested, firstTopic, others, topics }
}

function Preferences({ token }: { token: string }) {
  const { t } = useTranslation()
  const { data: page } = useSuspenseQuery(getSitePublicPreferencesReadSuspenseQueryOptions(token))
  const destination = page.destination?.label
  const display = page.channel && channelDisplay[page.channel]
  const { first, firstNested, firstTopic, others, topics } = splitByFirstAction(page)
  // Topics stand between the Broadcasts and the Automations on their own and the full opt-out, which
  // stays the last of the sources.
  const beforeTopics = others.filter(({ source }) => source.kind !== 'everything')
  const fullOptOut = others.find(({ source }) => source.kind === 'everything')
  const choiceProps = {
    fullOptOutStands: standsOptedOutOfAll(page.sources),
    brand: page.brand,
    token,
    marketing: display?.marketing ?? 'messages',
    channelWideStop: display?.channelWideStop ?? false,
    transactional: display?.transactional ?? false,
    widening: page.widening,
  }
  return (
    <PublicBrand brand={page.brand} align="flex-start">
      <PageHeader title={t(($) => $.preferences.title)} />
      <Text variant="strong">{page.workspaceName}</Text>
      {destination ? (
        <Text>
          {display?.phoneSuffix
            ? t(($) => $.preferences.maskedSms, { digits: destination })
            : destination}
        </Text>
      ) : null}
      {page.test ? (
        <TestOptOut brand={page.brand} token={token} />
      ) : (
        <Stack w="100%">
          {first ? <SourceChoice {...choiceProps} prominent choice={first} /> : null}
          {firstNested ? <SourceChoice {...choiceProps} prominent choice={firstNested} /> : null}
          {firstTopic ? <TopicChoice {...choiceProps} prominent topic={firstTopic} /> : null}
          <ChannelStop page={page} />
          <WideningReason reason={page.wideningReason} />
          {first?.source.kind === 'everything' ? <Divider /> : null}
          {beforeTopics.map((choice) => (
            <SourceChoice key={sourceKey(choice.source)} {...choiceProps} choice={choice} />
          ))}
          {topics.map((topic) => (
            <TopicChoice key={sourceKey(topic.source.source)} {...choiceProps} topic={topic} />
          ))}
          {fullOptOut ? (
            <>
              <Divider />
              <SourceChoice {...choiceProps} choice={fullOptOut} />
            </>
          ) : null}
          {page.tracking ? (
            <TrackingChoice
              brand={page.brand}
              token={token}
              marketing={choiceProps.marketing}
              tracking={page.tracking}
              showGrantReason={page.tracking.grantReason !== page.wideningReason}
            />
          ) : null}
        </Stack>
      )}
    </PublicBrand>
  )
}

function WideningReason({ reason }: { reason: string | undefined }) {
  const { t } = useTranslation()
  if (reason === 'cannot_deliver') {
    return <Text>{t(($) => $.preferences.cannotDeliver)}</Text>
  }
  if (reason === 'no_sender') {
    return <Text>{t(($) => $.preferences.noSender)}</Text>
  }
  return null
}

function optedOut(choice: SitePreferenceSource) {
  return choice.state === 'opted_out'
}

function hasOptOut(page: SitePreferencePage) {
  return (
    page.sources.some(optedOut) ||
    page.topics.some((topic) => optedOut(topic.source) || topic.automations.some(optedOut))
  )
}

function ChannelStop({ page }: { page: SitePreferencePage }) {
  const { t } = useTranslation()
  if (
    page.channel &&
    channelDisplay[page.channel].startRestoresSources &&
    page.widening === 'unavailable' &&
    hasOptOut(page)
  ) {
    return <Text>{t(($) => $.preferences.whatsappStart)}</Text>
  }
  const stop = page.channelStop
  if (stop === undefined) {
    return null
  }
  const instructions = {
    start_keyword: t(($) => $.preferences.startKeyword),
    bot_start: t(($) => $.preferences.botStart),
  }
  return <Text>{instructions[stop]}</Text>
}

function TopicChoice({
  topic,
  prominent = false,
  ...props
}: {
  prominent?: boolean
  fullOptOutStands: boolean
  brand: SitePublicBrand
  token: string
  topic: SitePreferenceTopic
  marketing: MarketingNoun
  channelWideStop: boolean
  transactional: boolean
  widening: SitePreferenceGrant
}) {
  const { automations } = topic
  return (
    <Stack gap="xs">
      <SourceChoice {...props} prominent={prominent} choice={topic.source} />
      {automations.length > 0 ? (
        <Stack gap="xs" pl="md">
          {automations.map((choice) => (
            <SourceChoice key={sourceKey(choice.source)} {...props} choice={choice} />
          ))}
        </Stack>
      ) : null}
    </Stack>
  )
}

// What the page calls a source in a row's states, and its opt-out button. The full opt-out stops
// marketing only, so it is named by that, in the Channel's word for it.
function useSourceNames(
  source: SendingSource,
  publicName: string | undefined,
  marketing: MarketingNoun,
) {
  const { t } = useTranslation()
  if (source.kind === 'everything') {
    return marketing === 'mail'
      ? {
          label: t(($) => $.preferences.allMarketingEmail),
          optOutLabel: t(($) => $.preferences.optOutMarketingEmail),
        }
      : {
          label: t(($) => $.preferences.allMarketingMessages),
          optOutLabel: t(($) => $.preferences.optOutMarketingMessages),
        }
  }
  const label =
    source.kind === 'broadcasts'
      ? t(($) => $.preferences.allBroadcasts)
      : (publicName ?? t(($) => $.preferences.automation))
  return { label, optOutLabel: t(($) => $.preferences.optOut, { source: label }) }
}

function SourceChoice({
  brand,
  token,
  choice,
  marketing,
  channelWideStop,
  transactional,
  widening,
  fullOptOutStands,
  prominent = false,
}: {
  // Whether the Destination stands opted out of all marketing, which covers every other source.
  fullOptOutStands: boolean
  // The source the link came from: its opt-out is the page's one prominent action.
  prominent?: boolean
  brand: SitePublicBrand
  token: string
  choice: SitePreferenceSource
  marketing: MarketingNoun
  channelWideStop: boolean
  transactional: boolean
  widening: SitePreferenceGrant
}) {
  const { t } = useTranslation()
  const perform = useSitePublicPreferencesCreateOptOut()
  const returnToSource = useSitePublicPreferencesCreateReturn()
  const { source, state, publicName, covered } = choice
  const isFullOptOut = source.kind === 'everything'
  const returnPath = isFullOptOut ? choice.widening : widening
  const smsStop = channelWideStop && isFullOptOut
  const { label, optOutLabel } = useSourceNames(source, publicName, marketing)
  const shown = preferenceState(choice, fullOptOutStands)
  const stateText = {
    receiving: t(($) => $.preferences.receiving, { source: label }),
    opted_out: t(($) => $.preferences.optedOut, { source: label }),
    covered: t(($) => $.preferences.covered, { source: label }),
    coveredByMarketing:
      marketing === 'mail'
        ? t(($) => $.preferences.coveredByMarketingEmail, { source: label })
        : t(($) => $.preferences.coveredByMarketingMessages, { source: label }),
  }[shown]
  const action = () => {
    // A Topic the person left takes its Automations' own actions with it. The full opt-out does
    // not: leaving one source under it still counts after a return.
    if (covered) {
      return null
    }
    if (state === 'opted_out') {
      return (
        <>
          {returnPath === 'direct' ? (
            <PublicBrandButton
              brand={brand}
              secondary
              loading={returnToSource.isPending}
              onClick={() => returnToSource.mutate({ token, data: { source } })}
            >
              {t(($) => $.preferences.returnTo, { source: label })}
            </PublicBrandButton>
          ) : null}
          {returnPath === 'fresh_link' ? (
            <RequestFreshLinkButton brand={brand} token={token} marketing={marketing} />
          ) : null}
          {returnPath === 'confirmation_request' ? (
            <RequestConfirmationButton brand={brand} token={token} />
          ) : null}
          {returnToSource.isError ? <OptOutError error={returnToSource.error} /> : null}
        </>
      )
    }
    // A Channel-wide stop is the one opt-out of its page.
    if (channelWideStop && !smsStop) {
      return null
    }
    return (
      <>
        <PublicBrandButton
          brand={brand}
          secondary={!prominent}
          loading={perform.isPending}
          onClick={() => perform.mutate({ token, data: { source } })}
        >
          {smsStop ? t(($) => $.preferences.stopSms) : optOutLabel}
        </PublicBrandButton>
        {perform.isError ? <OptOutError error={perform.error} /> : null}
      </>
    )
  }
  return (
    <Stack gap="xs" align="start">
      <Text component="output">{stateText}</Text>
      {source.kind === 'broadcasts' ? (
        <Text variant="description" size="sm">
          {t(($) => $.preferences.broadcastsExplained)}
        </Text>
      ) : null}
      {action()}
      {isFullOptOut && transactional ? (
        <Text size="sm">{t(($) => $.preferences.stillArrives)}</Text>
      ) : null}
    </Stack>
  )
}

function TrackingChoice({
  brand,
  token,
  marketing,
  tracking,
  showGrantReason,
}: {
  brand: SitePublicBrand
  token: string
  marketing: MarketingNoun
  tracking: SitePreferenceTracking
  showGrantReason: boolean
}) {
  const { t } = useTranslation()
  const refuse = useSitePublicPreferencesCreateEngagementTrackingRefusal()
  const grant = useSitePublicPreferencesCreateEngagementTrackingGrant()
  const pending = refuse.isPending || grant.isPending
  const error = refuse.error ?? grant.error
  // Allowing is offered only where it would change something: the Workspace's default may track
  // already, with nothing said by the person.
  const canOfferGrant = tracking.effective !== 'track'
  return (
    <Stack gap="xs" align="start">
      <Divider w="100%" mb="xs" />
      <Title order={2}>{t(($) => $.preferenceTracking.title)}</Title>
      <Text component="output">
        {tracking.effective === 'track'
          ? t(($) => $.preferenceTracking.allowed)
          : t(($) => $.preferenceTracking.refused)}
      </Text>
      {tracking.state !== 'denied' ? (
        <PublicBrandButton
          brand={brand}
          secondary
          loading={pending}
          onClick={() => {
            grant.reset()
            refuse.mutate({ token })
          }}
        >
          {t(($) => $.preferenceTracking.refuse)}
        </PublicBrandButton>
      ) : null}
      {canOfferGrant && (
        <>
          {tracking.grant === 'direct' ? (
            <PublicBrandButton
              brand={brand}
              secondary
              loading={pending}
              onClick={() => {
                refuse.reset()
                grant.mutate({ token })
              }}
            >
              {t(($) => $.preferenceTracking.grant)}
            </PublicBrandButton>
          ) : null}
          {tracking.grant === 'fresh_link' ? (
            <RequestFreshLinkButton brand={brand} token={token} marketing={marketing} />
          ) : null}
          {showGrantReason && <WideningReason reason={tracking.grantReason} />}
        </>
      )}
      {error ? <OptOutError error={error} /> : null}
    </Stack>
  )
}

function RequestFreshLinkButton({
  brand,
  token,
  marketing,
}: {
  brand: SitePublicBrand
  token: string
  marketing: MarketingNoun
}) {
  const { t } = useTranslation()
  const request = useSitePublicPreferencesCreateFreshLink({
    mutation: { meta: { invalidates: false } },
  })
  return (
    <LinkRequest
      brand={brand}
      request={request}
      onRequest={() => request.mutate({ token })}
      explanation={
        // Only email and Telegram send a fresh link (ADR 0121).
        marketing === 'mail'
          ? t(($) => $.preferences.oldLinkAddress)
          : t(($) => $.preferences.oldLinkChat)
      }
      label={t(($) => $.preferences.requestFreshLink)}
      done={t(($) => $.preferences.freshLinkRequested)}
    />
  )
}

function RequestConfirmationButton({ brand, token }: { brand: SitePublicBrand; token: string }) {
  const { t } = useTranslation()
  const request = useSitePublicPreferencesCreateConfirmationRequest({
    mutation: { meta: { invalidates: false } },
  })
  return (
    <LinkRequest
      brand={brand}
      request={request}
      onRequest={() => request.mutate({ token })}
      label={t(($) => $.preferences.requestConfirmation)}
      done={t(($) => $.preferences.confirmationRequested)}
    />
  )
}

// A button that asks the sender to mail a link, and says so once it has.
function LinkRequest({
  brand,
  request,
  onRequest,
  explanation,
  label,
  done,
}: {
  brand: SitePublicBrand
  request: {
    data?: { test: boolean } | undefined
    isPending: boolean
    isError: boolean
    error: unknown
  }
  onRequest: () => void
  explanation?: string
  label: string
  done: string
}) {
  const { t } = useTranslation()
  if (request.data) {
    return (
      <Text component="output">{request.data.test ? t(($) => $.preferences.testDone) : done}</Text>
    )
  }
  return (
    <>
      {explanation ? (
        <Text variant="description" size="sm">
          {explanation}
        </Text>
      ) : null}
      <PublicBrandButton brand={brand} secondary loading={request.isPending} onClick={onRequest}>
        {label}
      </PublicBrandButton>
      {request.isError ? <OptOutError error={request.error} /> : null}
    </>
  )
}

function TestOptOut({ brand, token }: { brand: SitePublicBrand; token: string }) {
  const { t } = useTranslation()
  const perform = useSitePublicPreferencesCreateOptOut({
    mutation: { meta: { invalidates: false } },
  })
  return (
    <>
      <Text>{t(($) => $.preferences.testLink)}</Text>
      {perform.data?.test ? (
        <Text component="output">{t(($) => $.preferences.testDone)}</Text>
      ) : (
        <PublicBrandButton
          brand={brand}
          loading={perform.isPending}
          onClick={() => perform.mutate({ token, data: {} })}
        >
          {t(($) => $.preferences.testAction)}
        </PublicBrandButton>
      )}
      {perform.isError ? <OptOutError error={perform.error} /> : null}
    </>
  )
}

function OptOutError({ error }: { error: unknown }) {
  const { t } = useTranslation()
  if (isRateLimitedError(error)) {
    return <ApiErrorAlert error={error} title={t(($) => $.notifications.rateLimited)} />
  }
  if (isForbiddenError(error)) {
    return <ApiErrorAlert error={error} title={t(($) => $.preferences.freshLinkRequired)} />
  }
  return <ApiErrorAlert error={error} title={t(($) => $.preferences.failed)} />
}
