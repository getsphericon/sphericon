import { Button, Group, Modal, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Fragment } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteBrandKitGetOptions,
  siteEmailBroadcastsCreateMutation,
  siteIntegrationsListOptions,
  siteSmsBroadcastsCreateMutation,
  siteTelegramBroadcastsCreateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { BroadcastChannel } from '../../generated/site/types.gen.ts'
import { zBroadcastChannel, zSiteCreateBroadcastFields } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { channelIcons } from '../../utils/channelIcons.ts'
import { channelRoutes } from '../../utils/channelRoutes.ts'

// The create's form: the name every Channel's create takes, and the Channel whose create it calls.
const createSchema = zSiteCreateBroadcastFields
  .pick({ name: true })
  .extend({ channel: zBroadcastChannel })
type CreateBroadcastValues = z.input<typeof createSchema>

// A new Broadcast is made from what it cannot be without (docs/standards/ui.md, "Page header"):
// its name and its Channel, which it keeps from then on (ADR 0080). Create makes the draft and opens
// its editor, where the rest is written, its audience included (ADR 0202).
export function CreateBroadcastModal({
  opened,
  onClose,
}: {
  opened: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  return (
    <Modal opened={opened} onClose={onClose} title={t(($) => $.broadcasts.createTitle)}>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.broadcasts.channelsLoadError)}
      >
        <CreateBroadcastBody onClose={onClose} />
      </QueryBoundary>
    </Modal>
  )
}

// Mounted with the modal, so each opening starts blank, once the Integrations are read: the form
// opens on the first Channel the Workspace can send on. Its values are the name the Channel's create
// takes (ADR 0203) and the Channel itself; the draft's other fields take their defaults.
function CreateBroadcastBody({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { workspaceId } = workspaceRoute.useParams()

  const { data: integrations } = useSuspenseQuery(
    siteIntegrationsListOptions({ path: { workspaceId } }),
  )
  // A new email Broadcast starts with the Brand kit's footer, copied into it (ADR 0255).
  const { data: kit } = useSuspenseQuery(siteBrandKitGetOptions({ path: { workspaceId } }))
  const sendable = (channel: BroadcastChannel) =>
    integrations.some((i) => i.enabled && i.channel === channel)
  const unavailable = zBroadcastChannel.options.filter((channel) => !sendable(channel))

  const blank: CreateBroadcastValues = {
    name: '',
    channel: zBroadcastChannel.options.find((c) => sendable(c)) ?? 'email',
  }
  const form = useAppForm({
    defaultValues: blank,
    validators: {
      onDynamic: createSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, create(value)),
    },
  })
  // Each opens the new draft's editor, its Channel's (broadcastRoutes); the write stays pending
  // until it opens.
  const created = {
    successMessage: t(($) => $.notifications.broadcastCreated),
    errorTitle: t(($) => $.alerts.broadcastSaveErrorTitle),
    form,
  }
  // Each Channel has a create of its own (ADR 0210), which takes the name and leaves the content
  // blank.
  const createEmail = useResourceMutation({
    mutation: siteEmailBroadcastsCreateMutation(),
    ...created,
    onDone: async (draft) =>
      navigate({ to: broadcastRoutes.email.edit, params: { workspaceId, broadcastId: draft.id } }),
  })
  const createSms = useResourceMutation({
    mutation: siteSmsBroadcastsCreateMutation(),
    ...created,
    onDone: async (draft) =>
      navigate({ to: broadcastRoutes.sms.edit, params: { workspaceId, broadcastId: draft.id } }),
  })
  const createTelegram = useResourceMutation({
    mutation: siteTelegramBroadcastsCreateMutation(),
    ...created,
    onDone: async (draft) =>
      navigate({
        to: broadcastRoutes.telegram.edit,
        params: { workspaceId, broadcastId: draft.id },
      }),
  })
  const pending = createEmail.isPending || createSms.isPending || createTelegram.isPending
  // The form's submit and the mutations each name the other: a function declaration is hoisted.
  // An email draft starts with the footer, the others with nothing written.
  const creates = {
    email: async (name: string) =>
      createEmail.mutateAsync({
        path: { workspaceId },
        body: { name, content: { channel: 'email', doc: kit.footer } },
      }),
    sms: async (name: string) => createSms.mutateAsync({ path: { workspaceId }, body: { name } }),
    telegram: async (name: string) =>
      createTelegram.mutateAsync({ path: { workspaceId }, body: { name } }),
  } satisfies Record<BroadcastChannel, unknown>
  async function create(value: CreateBroadcastValues) {
    await creates[value.channel](value.name)
  }
  const channelName = (c: BroadcastChannel) => t(($) => $.broadcasts.channels[c])

  return (
    <SaveForm form={form} pending={pending}>
      <Stack>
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
            <Stack gap={4}>
              <field.SegmentedControlField
                label={t(($) => $.broadcasts.channelLabel)}
                description={t(($) => $.broadcasts.createDescription)}
                withAsterisk
                fullWidth
                data={zBroadcastChannel.options.map((c) => {
                  const Icon = channelIcons[c]
                  return {
                    value: c,
                    disabled: !sendable(c),
                    label: (
                      <Group gap={6} justify="center" wrap="nowrap">
                        <Icon size={16} aria-hidden />
                        <span>{channelName(c)}</span>
                      </Group>
                    ),
                  }
                })}
              />
              <ChannelDescription channel={field.state.value} />
              {unavailable.length > 0 ? (
                // Each Channel without a provider links to its own settings page (ADR 0220).
                <Text size="xs" c="dimmed">
                  {t(($) => $.broadcasts.channelsNeedProvider)}{' '}
                  {unavailable.map((c, index) => (
                    <Fragment key={c}>
                      {index > 0 ? ', ' : null}
                      <AnchorLink size="xs" to={channelRoutes[c]} params={{ workspaceId }}>
                        {channelName(c)}
                      </AnchorLink>
                    </Fragment>
                  ))}
                </Text>
              ) : null}
            </Stack>
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={pending}>
            {t(($) => $.actions.create)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}

// What a Channel's broadcast is, under the choice of it.
function ChannelDescription({ channel }: { channel: BroadcastChannel }) {
  const { t } = useTranslation()
  return (
    <Text size="xs" c="dimmed">
      {t(($) => $.broadcasts.channelDescriptions[channel])}
    </Text>
  )
}
