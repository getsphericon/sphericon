import { Button, Group, Input, Modal, SegmentedControl, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { shownError } from '../../forms/fieldState.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../forms/showFieldErrors.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteBroadcastsCreateMutation,
  siteIntegrationsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { BroadcastChannel } from '../../generated/site/types.gen.ts'
import { zBroadcastChannel, zCreateBroadcastInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/settings/channels/index.tsx'
import { channelIcons } from '../../utils/channelIcons.ts'

type CreateBroadcastValues = z.input<typeof zCreateBroadcastInput>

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

  const blank: CreateBroadcastValues = {
    name: '',
    content: { channel: zBroadcastChannel.options.find((c) => sendable(c)) ?? 'email' },
  }
  const form = useAppForm({
    defaultValues: blank,
    validators: { onChange: zCreateBroadcastInput },
    onSubmit: ({ value }) => create(value),
  })
  const mutation = useResourceMutation({
    mutation: siteBroadcastsCreateMutation(),
    successMessage: t(($) => $.notifications.broadcastCreated),
    errorTitle: t(($) => $.alerts.broadcastSaveErrorTitle),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    // The write stays pending until the editor opens.
    onDone: async (created) =>
      navigate({ to: broadcastsEditRoute.to, params: { workspaceId, broadcastId: created.id } }),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function create(value: CreateBroadcastValues) {
    mutation.mutate({ path: { workspaceId }, body: value })
  }
  const submitted = useSelector(form.store, (state) => state.submissionAttempts > 0)
  const channelName = (c: BroadcastChannel) => t(($) => $.broadcasts.channels[c])

  return (
    <SaveForm form={form} pending={mutation.isPending}>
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
        {/* The Channel is the content's: a choice of another starts its content blank. */}
        <form.Field name="content">
          {(field) => (
            <Input.Wrapper
              label={t(($) => $.broadcasts.channelLabel)}
              description={t(($) => $.broadcasts.createDescription)}
              withAsterisk
              error={shownError(field.state.meta, submitted)}
            >
              <Stack gap={4} mt={4}>
                <SegmentedControl
                  fullWidth
                  value={field.state.value.channel}
                  onChange={(next) =>
                    field.handleChange({ channel: zBroadcastChannel.parse(next) })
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
                <ChannelDescription channel={field.state.value.channel} />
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
          )}
        </form.Field>
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={mutation.isPending}>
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
