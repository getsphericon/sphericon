import { Button, Group, Radio, Stack, Text, useModalCloseGuard } from '@mantine/core'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { Icon } from '../../components/Icon.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { chosen } from '../../forms/chosen.ts'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  BroadcastChannel as zBroadcastChannel,
  SiteCreateBroadcastFields as zSiteCreateBroadcastFields,
} from '../../generated/site-orval/forms.ts'
import type { BroadcastChannel } from '../../generated/site-orval/models.ts'
import { getSiteBrandKitGetSuspenseQueryOptions } from '../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import {
  useSiteEmailBroadcastsCreate,
  useSiteSmsBroadcastsCreate,
  useSiteTelegramBroadcastsCreate,
  useSiteWhatsAppBroadcastsCreate,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { getSiteSegmentsGetSuspenseQueryOptions } from '../../generated/site-orval/site-segments/site-segments.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { Route as newBroadcastRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { BROADCAST_CHANNELS, broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { channelIcons } from '../../utils/channelIcons.ts'

// The create's form: the name every Channel's create takes, and the Channel whose create it calls,
// none picked until the person picks one.
const createSchema = zSiteCreateBroadcastFields
  .pick({ name: true })
  .extend({ channel: chosen(zBroadcastChannel.exclude(['whatsapp'])) })
type CreateBroadcastValues = z.input<typeof createSchema>

// A new Broadcast is made from what it cannot be without (docs/standards/ui.md, "Page header"):
// its name and its Channel, which it keeps from then on (ADR 0080). Create makes the draft and opens
// its editor, where the rest is written, its audience included (ADR 0202). Opened from a Segment's
// page, it names that Segment, and the draft starts with it as its audience.
// The dialog is over the list, at an address of its own (ADR 0348).
export function NewBroadcastModal() {
  const { t } = useTranslation()
  return (
    <RoutedDialog
      list={broadcastsRoute.to}
      title={t(($) => $.broadcasts.createTitle)}
      ownSearch={['segmentId']}
    >
      {() => (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.broadcasts.channelsLoadError)}
        >
          <CreateBroadcastBody />
        </QueryBoundary>
      )}
    </RoutedDialog>
  )
}

// Mounted with the modal, so each opening starts blank, once the Integrations are read. Its values
// are the name the Channel's create takes (ADR 0203) and the Channel itself, none picked: a default
// would be a choice the person never made, and it cannot be changed later. The draft's other fields
// take their defaults.
function CreateBroadcastBody() {
  const { t } = useTranslation()
  const cancel = useModalCloseGuard()
  const navigate = useNavigate()
  const { workspaceId } = workspaceRoute.useParams()
  const { segmentId } = newBroadcastRoute.useSearch()
  const audience = segmentId === undefined ? {} : { segmentId }

  // A new email Broadcast starts with the Brand kit's footer, copied into it (ADR 0255).
  const [{ data: integrations }, { data: kit }] = useSuspenseQueries({
    queries: [
      getSiteIntegrationsListSuspenseQueryOptions(workspaceId),
      getSiteBrandKitGetSuspenseQueryOptions(workspaceId),
    ],
  })
  const sendable = (channel: BroadcastChannel) =>
    integrations.some((i) => i.enabled && i.channel === channel)

  const blank: CreateBroadcastValues = { name: '', channel: null }
  const form = useAppForm({
    defaultValues: blank,
    validators: {
      onDynamic: createSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, create(value)),
    },
  })
  const actionFeedback = useMutationFeedback()
  // Each Channel has a create of its own (ADR 0210), which takes the name and leaves the content
  // blank.
  const mutation = {
    onSuccess: () => actionFeedback.success(t(($) => $.notifications.broadcastCreated)),
    onError: (error: unknown) =>
      actionFeedback.error(
        error,
        t(($) => $.alerts.broadcastSaveErrorTitle),
        form,
      ),
  }
  const createEmail = useSiteEmailBroadcastsCreate({ mutation })
  const createSms = useSiteSmsBroadcastsCreate({ mutation })
  const createTelegram = useSiteTelegramBroadcastsCreate({ mutation })
  const createWhatsApp = useSiteWhatsAppBroadcastsCreate({ mutation })
  const creating = [createEmail, createSms, createTelegram, createWhatsApp]
  // Still pending once created, until the draft's editor opens.
  const pending = creating.some(({ isPending, isSuccess }) => isPending || isSuccess)
  // Each opens the new draft's editor, its Channel's (broadcastRoutes): a callback of the call, so
  // it does not run once the dialog is gone.
  const opening = (channel: BroadcastChannel) => ({
    onSuccess: (draft: { id: string }) =>
      void navigate({
        to: broadcastRoutes[channel].edit,
        params: { workspaceId, broadcastId: draft.id },
        replace: true,
        ignoreBlocker: true,
      }),
  })
  // The form's submit and the mutations each name the other: a function declaration is hoisted.
  // An email draft starts with the footer, the others with nothing written.
  const creates = {
    email: async (name: string) =>
      createEmail.mutateAsync(
        {
          workspaceId,
          data: { name, ...audience, variants: [{ channel: 'email', doc: kit.footer }] },
        },
        opening('email'),
      ),
    sms: async (name: string) =>
      createSms.mutateAsync({ workspaceId, data: { name, ...audience } }, opening('sms')),
    telegram: async (name: string) =>
      createTelegram.mutateAsync({ workspaceId, data: { name, ...audience } }, opening('telegram')),
    whatsapp: async (name: string) =>
      createWhatsApp.mutateAsync({ workspaceId, data: { name, ...audience } }, opening('whatsapp')),
  } satisfies Record<(typeof BROADCAST_CHANNELS)[number], unknown>
  async function create(value: CreateBroadcastValues) {
    if (value.channel !== null) {
      await creates[value.channel](value.name)
    }
  }
  // Every Channel can be picked: a draft is written before its Channel can send, and its editor
  // opens the sender's setup (ADR 0299). The Channels that can send come first, and each that
  // cannot yet shows grey: one flat list, no group headings.
  const channels = BROADCAST_CHANNELS.toSorted((a, b) => Number(sendable(b)) - Number(sendable(a)))

  return (
    <SaveForm form={form} pending={pending}>
      <Stack>
        {segmentId !== undefined && (
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.broadcasts.audience.lookupFailed)}
          >
            <ChosenAudience workspaceId={workspaceId} segmentId={segmentId} />
          </QueryBoundary>
        )}
        <form.AppField name="name">
          {(field) => (
            <field.TextField
              label={t(($) => $.broadcasts.nameLabel)}
              description={t(($) => $.broadcasts.nameDescription)}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        {/* The Channel picks the create: a draft's content starts blank on its Channel. */}
        <form.AppField name="channel">
          {(field) => (
            <field.RadioGroupField
              label={t(($) => $.broadcasts.channelLabel)}
              description={t(($) => $.broadcasts.createDescription)}
              withAsterisk
              withBlockChildren
            >
              <Stack gap="xs">
                {channels.map((channel) => (
                  <ChannelRadio key={channel} channel={channel} ready={sendable(channel)} />
                ))}
              </Stack>
            </field.RadioGroupField>
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={cancel}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={pending}>
            {t(($) => $.actions.create)}
          </Button>
        </Group>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </SaveForm>
  )
}

function ChosenAudience({ workspaceId, segmentId }: { workspaceId: string; segmentId: string }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(getSiteSegmentsGetSuspenseQueryOptions(workspaceId, segmentId))
  return <Text size="sm">{t(($) => $.broadcasts.audience.chosen, { name: data.name })}</Text>
}

// A Channel of the choice: its icon and name, and what its broadcast is under them. A Channel that
// cannot send yet shows grey.
function ChannelRadio({ channel, ready }: { channel: BroadcastChannel; ready: boolean }) {
  const { t } = useTranslation()
  const Glyph = channelIcons[channel]
  return (
    <Radio
      value={channel}
      label={
        <Group gap="xs" wrap="nowrap" c={ready ? 'inherit' : 'dimmed'}>
          <Icon icon={Glyph} />
          <Text size="sm">{t(($) => $.broadcasts.channels[channel])}</Text>
        </Group>
      }
      description={t(($) => $.broadcasts.channelDescriptions[channel])}
    />
  )
}
