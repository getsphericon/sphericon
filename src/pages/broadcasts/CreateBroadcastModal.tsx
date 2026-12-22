import { Button, Group, Modal, Stack, Text } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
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
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useCloseDialog } from '../../hooks/useCloseDialog.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as broadcastsRoute } from '../../routes/workspaces/$workspaceId/broadcasts.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { channelIcons } from '../../utils/channelIcons.ts'

// The create's form: the name every Channel's create takes, and the Channel whose create it calls,
// none picked until the person picks one.
const createSchema = zSiteCreateBroadcastFields
  .pick({ name: true })
  .extend({ channel: chosen(zBroadcastChannel) })
type CreateBroadcastValues = z.input<typeof createSchema>

// A new Broadcast is made from what it cannot be without (docs/standards/ui.md, "Page header"):
// its name and its Channel, which it keeps from then on (ADR 0080). Create makes the draft and opens
// its editor, where the rest is written, its audience included (ADR 0202).
// The dialog is over the list, at an address of its own (ADR 0348).
export function NewBroadcastModal() {
  const { t } = useTranslation()
  const close = useCloseDialog(broadcastsRoute.to)
  return (
    <Modal opened onClose={() => close()} title={t(($) => $.broadcasts.createTitle)}>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.broadcasts.channelsLoadError)}
      >
        <CreateBroadcastBody onClose={() => close()} />
      </QueryBoundary>
    </Modal>
  )
}

// Mounted with the modal, so each opening starts blank, once the Integrations are read. Its values
// are the name the Channel's create takes (ADR 0203) and the Channel itself, none picked: a default
// would be a choice the person never made, and it cannot be changed later. The draft's other fields
// take their defaults.
function CreateBroadcastBody({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { workspaceId } = workspaceRoute.useParams()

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
  // Each opens the new draft's editor, its Channel's (broadcastRoutes); the write stays pending
  // until it opens.
  const actionFeedback = useMutationFeedback()
  const onError = (error: unknown) =>
    actionFeedback.error(
      error,
      t(($) => $.alerts.broadcastSaveErrorTitle),
      form,
    )
  // Each Channel has a create of its own (ADR 0210), which takes the name and leaves the content
  // blank.
  const createEmail = useSiteEmailBroadcastsCreate({
    mutation: {
      onError,
      onSuccess: async (draft) => {
        actionFeedback.success(t(($) => $.notifications.broadcastCreated))
        await navigate({
          to: broadcastRoutes.email.edit,
          params: { workspaceId, broadcastId: draft.id },
          replace: true,
        })
      },
    },
  })
  const createSms = useSiteSmsBroadcastsCreate({
    mutation: {
      onError,
      onSuccess: async (draft) => {
        actionFeedback.success(t(($) => $.notifications.broadcastCreated))
        await navigate({
          to: broadcastRoutes.sms.edit,
          params: { workspaceId, broadcastId: draft.id },
          replace: true,
        })
      },
    },
  })
  const createTelegram = useSiteTelegramBroadcastsCreate({
    mutation: {
      onError,
      onSuccess: async (draft) => {
        actionFeedback.success(t(($) => $.notifications.broadcastCreated))
        await navigate({
          to: broadcastRoutes.telegram.edit,
          params: { workspaceId, broadcastId: draft.id },
          replace: true,
        })
      },
    },
  })
  const pending = createEmail.isPending || createSms.isPending || createTelegram.isPending
  // The form's submit and the mutations each name the other: a function declaration is hoisted.
  // An email draft starts with the footer, the others with nothing written.
  const creates = {
    email: async (name: string) =>
      createEmail.mutateAsync({
        workspaceId,
        data: { name, content: { channel: 'email', doc: kit.footer } },
      }),
    sms: async (name: string) => createSms.mutateAsync({ workspaceId, data: { name } }),
    telegram: async (name: string) => createTelegram.mutateAsync({ workspaceId, data: { name } }),
  } satisfies Record<BroadcastChannel, unknown>
  async function create(value: CreateBroadcastValues) {
    if (value.channel !== null) {
      await creates[value.channel](value.name)
    }
  }
  // Every Channel can be picked: a draft is written before its Channel can send, and its editor
  // opens the sender's setup (ADR 0299). The Channels that can send come first, and each that
  // cannot yet shows grey: one flat list, no group headings.
  const channelOptions = zBroadcastChannel.options
    .toSorted((a, b) => Number(sendable(b)) - Number(sendable(a)))
    .map((c) => ({ value: c, label: t(($) => $.broadcasts.channels[c]) }))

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
          {(field) => {
            const picked = field.state.value
            const PickedIcon = picked === null ? null : channelIcons[picked]
            return (
              <field.SelectField
                label={t(($) => $.broadcasts.channelLabel)}
                description={t(($) => $.broadcasts.createDescription)}
                placeholder={t(($) => $.broadcasts.channelPlaceholder)}
                withAsterisk
                allowDeselect={false}
                data={channelOptions}
                leftSection={PickedIcon ? <PickedIcon size={16} aria-hidden /> : undefined}
                renderOption={({ option }) => {
                  const channel = zBroadcastChannel.parse(option.value)
                  return <ChannelOption channel={channel} ready={sendable(channel)} />
                }}
              />
            )
          }}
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
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </SaveForm>
  )
}

// A Channel in the picker's list: its icon and name on the first line, what its broadcast is under
// them, from the same edge. A Channel that cannot send yet shows grey.
function ChannelOption({ channel, ready }: { channel: BroadcastChannel; ready: boolean }) {
  const { t } = useTranslation()
  const Icon = channelIcons[channel]
  return (
    <Stack gap={0} c={ready ? 'inherit' : 'dimmed'}>
      <Group gap="xs" wrap="nowrap">
        <Icon size={16} aria-hidden />
        <Text size="sm">{t(($) => $.broadcasts.channels[channel])}</Text>
      </Group>
      <Text size="xs" c="dimmed">
        {t(($) => $.broadcasts.channelDescriptions[channel])}
      </Text>
    </Stack>
  )
}
