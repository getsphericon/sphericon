import { Card, Loader, Stack, Text } from '@mantine/core'
import { useMutation, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../components/ApiErrorAlert.tsx'
import { CenteredLayout } from '../components/CenteredLayout.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { PublicBrand, PublicBrandButton } from '../components/PublicBrand.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import {
  sitePublicPreferencesGrantTrackingMutation,
  sitePublicPreferencesOptOutMutation,
  sitePublicPreferencesReadOptions,
  sitePublicPreferencesRefuseTrackingMutation,
  sitePublicPreferencesRequestConfirmationMutation,
  sitePublicPreferencesRequestFreshLinkMutation,
  sitePublicPreferencesReturnToSourceMutation,
} from '../generated/site/@tanstack/react-query.gen.ts'
import type {
  SendingSource,
  SitePreferenceChannel,
  SitePreferenceChannelStop,
  SitePreferenceSource,
  SitePreferenceTopic,
  SitePreferenceTracking,
  SitePreferenceWidening,
  SitePublicBrand,
} from '../generated/site/types.gen.ts'
import { Route } from '../routes/preferences.tsx'
import {
  hasErrorStatus,
  isForbiddenError,
  isInvalidReferenceError,
  isRateLimitedError,
} from '../utils/apiErrors.ts'

export function PreferencesPage() {
  const { token } = Route.useSearch()
  const { t } = useTranslation()
  return (
    <CenteredLayout maw={560} align="center">
      <Card withBorder w="100%" padding="xl">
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

const channelDisplay: Record<
  SitePreferenceChannel,
  { phoneSuffix: boolean; channelWideStop: boolean }
> = {
  email: { phoneSuffix: false, channelWideStop: false },
  sms: { phoneSuffix: true, channelWideStop: true },
  telegram: { phoneSuffix: false, channelWideStop: false },
}

function Preferences({ token }: { token: string }) {
  const { t } = useTranslation()
  const { data: page } = useSuspenseQuery(sitePublicPreferencesReadOptions({ path: { token } }))
  const destination = page.destination?.label
  const display = page.channel && channelDisplay[page.channel]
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
  // Topics stand between the Broadcasts and the Automations on their own and Everything, which stays last.
  const everythingAt = others.findIndex(({ source }) => source.kind === 'everything')
  const beforeTopics = everythingAt === -1 ? others : others.slice(0, everythingAt)
  const afterTopics = everythingAt === -1 ? [] : others.slice(everythingAt)
  const channelWideStop = display?.channelWideStop ?? false
  const choiceProps = { brand: page.brand, token, channelWideStop, widening: page.widening }
  return (
    <PublicBrand brand={page.brand}>
      <PageHeader title={t(($) => $.preferences.title)} />
      <Text fw={500}>{page.workspaceName}</Text>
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
          {first ? <SourceChoice {...choiceProps} choice={first} /> : null}
          {firstNested ? <SourceChoice {...choiceProps} choice={firstNested} /> : null}
          {firstTopic ? <TopicChoice {...choiceProps} topic={firstTopic} /> : null}
          <ChannelStop stop={page.channelStop} />
          {page.wideningReason === 'cannot_deliver' ? (
            <Text>{t(($) => $.preferences.cannotDeliver)}</Text>
          ) : null}
          {page.wideningReason === 'no_sender' ? (
            <Text>{t(($) => $.preferences.noSender)}</Text>
          ) : null}
          {beforeTopics.map((choice) => (
            <SourceChoice key={sourceKey(choice.source)} {...choiceProps} choice={choice} />
          ))}
          {topics.map((topic) => (
            <TopicChoice key={sourceKey(topic.source.source)} {...choiceProps} topic={topic} />
          ))}
          {afterTopics.map((choice) => (
            <SourceChoice key={sourceKey(choice.source)} {...choiceProps} choice={choice} />
          ))}
          {page.tracking ? (
            <TrackingChoice
              brand={page.brand}
              token={token}
              tracking={page.tracking}
              showGrantReason={page.tracking.grantReason !== page.wideningReason}
            />
          ) : null}
        </Stack>
      )}
    </PublicBrand>
  )
}

function ChannelStop({ stop }: { stop: SitePreferenceChannelStop | undefined }) {
  const { t } = useTranslation()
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
  ...props
}: {
  brand: SitePublicBrand
  token: string
  topic: SitePreferenceTopic
  channelWideStop: boolean
  widening: SitePreferenceWidening
}) {
  const { automations } = topic
  return (
    <Stack gap="xs">
      <SourceChoice {...props} choice={topic.source} />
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

function SourceChoice({
  brand,
  token,
  choice,
  channelWideStop,
  widening,
}: {
  brand: SitePublicBrand
  token: string
  choice: SitePreferenceSource
  channelWideStop: boolean
  widening: SitePreferenceWidening
}) {
  const { t } = useTranslation()
  const perform = useMutation(sitePublicPreferencesOptOutMutation())
  const returnToSource = useMutation(sitePublicPreferencesReturnToSourceMutation())
  const { source, state, publicName, covered } = choice
  const returnPath = source.kind === 'everything' ? choice.widening : widening
  const smsStop = channelWideStop && source.kind === 'everything'
  let label = publicName ?? t(($) => $.preferences.automation)
  if (source.kind === 'everything') {
    label = t(($) => $.preferences.everything)
  } else if (source.kind === 'broadcasts') {
    label = t(($) => $.preferences.allBroadcasts)
  }
  if (covered) {
    return <Text component="output">{t(($) => $.preferences.covered, { source: label })}</Text>
  }
  if (state === 'opted_out') {
    return (
      <Stack gap="xs" align="start">
        <Text component="output">{t(($) => $.preferences.optedOut, { source: label })}</Text>
        {returnPath === 'direct' ? (
          <PublicBrandButton
            brand={brand}
            loading={returnToSource.isPending}
            onClick={() => returnToSource.mutate({ path: { token }, body: { source } })}
          >
            {t(($) => $.preferences.returnTo, { source: label })}
          </PublicBrandButton>
        ) : null}
        {returnPath === 'fresh_link' ? (
          <RequestFreshLinkButton brand={brand} token={token} />
        ) : null}
        {returnPath === 'confirmation_request' ? (
          <RequestConfirmationButton brand={brand} token={token} />
        ) : null}
        {returnToSource.isError ? <OptOutError error={returnToSource.error} /> : null}
      </Stack>
    )
  }
  if (channelWideStop && !smsStop) {
    return <Text>{t(($) => $.preferences.receiving, { source: label })}</Text>
  }
  return (
    <Stack gap="xs" align="start">
      <PublicBrandButton
        brand={brand}
        loading={perform.isPending}
        onClick={() => perform.mutate({ path: { token }, body: { source } })}
      >
        {smsStop
          ? t(($) => $.preferences.stopSms)
          : t(($) => $.preferences.optOut, { source: label })}
      </PublicBrandButton>
      {perform.isError ? <OptOutError error={perform.error} /> : null}
    </Stack>
  )
}

function TrackingChoice({
  brand,
  token,
  tracking,
  showGrantReason,
}: {
  brand: SitePublicBrand
  token: string
  tracking: SitePreferenceTracking
  showGrantReason: boolean
}) {
  const { t } = useTranslation()
  const refuse = useMutation(sitePublicPreferencesRefuseTrackingMutation())
  const grant = useMutation(sitePublicPreferencesGrantTrackingMutation())
  const pending = refuse.isPending || grant.isPending
  const error = refuse.error ?? grant.error
  const canOfferGrant = tracking.state !== 'granted'
  return (
    <Stack gap="xs" align="start">
      <Text fw={500}>{t(($) => $.preferenceTracking.title)}</Text>
      <Text component="output">
        {tracking.effective === 'track'
          ? t(($) => $.preferenceTracking.allowed)
          : t(($) => $.preferenceTracking.refused)}
      </Text>
      {tracking.state !== 'denied' ? (
        <PublicBrandButton
          brand={brand}
          loading={pending}
          onClick={() => {
            grant.reset()
            refuse.mutate({ path: { token } })
          }}
        >
          {t(($) => $.preferenceTracking.refuse)}
        </PublicBrandButton>
      ) : null}
      {canOfferGrant && tracking.grant === 'direct' ? (
        <PublicBrandButton
          brand={brand}
          loading={pending}
          onClick={() => {
            refuse.reset()
            grant.mutate({ path: { token } })
          }}
        >
          {t(($) => $.preferenceTracking.grant)}
        </PublicBrandButton>
      ) : null}
      {canOfferGrant && tracking.grant === 'fresh_link' ? (
        <RequestFreshLinkButton brand={brand} token={token} />
      ) : null}
      {canOfferGrant && showGrantReason && tracking.grantReason === 'cannot_deliver' ? (
        <Text>{t(($) => $.preferences.cannotDeliver)}</Text>
      ) : null}
      {canOfferGrant && showGrantReason && tracking.grantReason === 'no_sender' ? (
        <Text>{t(($) => $.preferences.noSender)}</Text>
      ) : null}
      {error ? <OptOutError error={error} /> : null}
    </Stack>
  )
}

function RequestFreshLinkButton({ brand, token }: { brand: SitePublicBrand; token: string }) {
  const { t } = useTranslation()
  const request = useMutation({
    ...sitePublicPreferencesRequestFreshLinkMutation(),
    meta: { invalidates: false },
  })
  if (request.isSuccess) {
    return (
      <Text component="output">
        {request.data.test
          ? t(($) => $.preferences.testDone)
          : t(($) => $.preferences.freshLinkRequested)}
      </Text>
    )
  }
  return (
    <>
      <PublicBrandButton
        brand={brand}
        loading={request.isPending}
        onClick={() => request.mutate({ path: { token } })}
      >
        {t(($) => $.preferences.requestFreshLink)}
      </PublicBrandButton>
      {request.isError ? <OptOutError error={request.error} /> : null}
    </>
  )
}

function RequestConfirmationButton({ brand, token }: { brand: SitePublicBrand; token: string }) {
  const { t } = useTranslation()
  const request = useMutation({
    ...sitePublicPreferencesRequestConfirmationMutation(),
    meta: { invalidates: false },
  })
  if (request.isSuccess) {
    return (
      <Text component="output">
        {request.data.test
          ? t(($) => $.preferences.testDone)
          : t(($) => $.preferences.confirmationRequested)}
      </Text>
    )
  }
  return (
    <>
      <PublicBrandButton
        brand={brand}
        loading={request.isPending}
        onClick={() => request.mutate({ path: { token } })}
      >
        {t(($) => $.preferences.requestConfirmation)}
      </PublicBrandButton>
      {request.isError ? <OptOutError error={request.error} /> : null}
    </>
  )
}

function TestOptOut({ brand, token }: { brand: SitePublicBrand; token: string }) {
  const { t } = useTranslation()
  const perform = useMutation({
    ...sitePublicPreferencesOptOutMutation(),
    meta: { invalidates: false },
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
          onClick={() => perform.mutate({ path: { token }, body: {} })}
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
