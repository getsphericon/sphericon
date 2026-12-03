import {
  Button,
  Group,
  Input,
  Modal,
  SegmentedControl,
  Stack,
  Text,
  TextInput,
} from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import {
  siteBroadcastsCreateMutation,
  siteIntegrationsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { BroadcastChannel } from '../../generated/site/types.gen.ts'
import { zBroadcastChannel, zCreateBroadcastInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useSchemaForm } from '../../resources/schemaForm.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/settings/channels/index.tsx'
import { channelIcons } from '../../utils/channelIcons.ts'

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
// opens on the first Channel the Workspace can send on. Its values are the create's body as it is
// (ADR 0203): a name and the content of the Channel, whose other fields take their defaults.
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

  const form = useSchemaForm(zCreateBroadcastInput, {
    name: '',
    content: { channel: zBroadcastChannel.options.find((c) => sendable(c)) ?? 'email' },
  })
  const { channel } = form.values.content
  const channelName = (c: BroadcastChannel) => t(($) => $.broadcasts.channels[c])

  const mutation = useResourceMutation({
    mutation: siteBroadcastsCreateMutation(),
    successMessage: t(($) => $.notifications.broadcastCreated),
    errorTitle: t(($) => $.alerts.broadcastSaveErrorTitle),
    handleError: (error) => form.showFieldErrors(error) === undefined,
    onDone: async (created) =>
      navigate({ to: broadcastsEditRoute.to, params: { workspaceId, broadcastId: created.id } }),
  })

  return (
    <form onSubmit={form.onSubmit((body) => mutation.mutate({ path: { workspaceId }, body }))}>
      <Stack>
        <TextInput
          label={t(($) => $.broadcasts.nameLabel)}
          description={t(($) => $.broadcasts.nameDescription)}
          required
          data-autofocus
          {...form.getInputProps('name')}
        />
        <Input.Wrapper
          label={t(($) => $.broadcasts.channelLabel)}
          description={t(($) => $.broadcasts.createDescription)}
          required
          error={form.errors['content.channel']}
        >
          <Stack gap={4} mt={4}>
            <SegmentedControl
              fullWidth
              value={channel}
              onChange={(next) =>
                form.setFieldValue('content', { channel: zBroadcastChannel.parse(next) })
              }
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
            <ChannelDescription channel={channel} />
            {unavailable.length > 0 ? (
              <Text size="xs" c="dimmed">
                {t(($) => $.broadcasts.channelsNeedProvider, {
                  channels: unavailable.map((c) => channelName(c)).join(', '),
                })}{' '}
                <AnchorLink size="xs" to={channelsRoute.to} params={{ workspaceId }}>
                  {t(($) => $.broadcasts.channelNoneLink)}
                </AnchorLink>
              </Text>
            ) : null}
          </Stack>
        </Input.Wrapper>
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={mutation.isPending}>
            {t(($) => $.actions.create)}
          </Button>
        </Group>
      </Stack>
    </form>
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
