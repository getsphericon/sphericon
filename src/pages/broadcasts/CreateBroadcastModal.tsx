import { Button, Group, Input, Modal, SegmentedControl, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Fragment } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { blurOf, shownError } from '../../forms/fieldState.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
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
  const sendable = (channel: BroadcastChannel) =>
    integrations.some((i) => i.enabled && i.channel === channel)
  const unavailable = zBroadcastChannel.options.filter((channel) => !sendable(channel))

  const blank: CreateBroadcastValues = {
    name: '',
    channel: zBroadcastChannel.options.find((c) => sendable(c)) ?? 'email',
  }
  const form = useAppForm({
    defaultValues: blank,
    validators: { onBlur: createSchema },
    onSubmit: ({ value }) => create(value),
  })
  const attempts = useSelector(form.store, (state) => state.submissionAttempts)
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
  const creates = { email: createEmail, sms: createSms, telegram: createTelegram } satisfies Record<
    BroadcastChannel,
    unknown
  >
  function create(value: CreateBroadcastValues) {
    creates[value.channel].mutate({ path: { workspaceId }, body: { name: value.name } })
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
        <form.Field name="channel">
          {(field) => (
            <Input.Wrapper
              onBlur={blurOf(field)}
              label={t(($) => $.broadcasts.channelLabel)}
              description={t(($) => $.broadcasts.createDescription)}
              withAsterisk
              error={shownError(field.state.meta, attempts)}
            >
              <Stack gap={4} mt={4}>
                <SegmentedControl
                  fullWidth
                  value={field.state.value}
                  onChange={(next) => field.handleChange(zBroadcastChannel.parse(next))}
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
            </Input.Wrapper>
          )}
        </form.Field>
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
