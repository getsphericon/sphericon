import {
  ActionIcon,
  Alert,
  Button,
  Group,
  Stack,
  Text,
  useModalCloseGuard,
  Modal,
} from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconPencil } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { settingsDefaults, useSchemaParts } from '../../forms/schemaForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteUpdateIntegrationInput as zSiteUpdateIntegrationInput } from '../../generated/site-orval/forms.ts'
import type {
  IntegrationChannel,
  SiteInboundInput,
  SiteIntegrationResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteIntegrationsGetSuspenseQueryOptions,
  useSiteIntegrationsUpdate,
  useSiteIntegrationsCreateKeyRotation,
} from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useIntegrationGone } from '../../hooks/useIntegrationGone.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Icon } from '../Icon.tsx'
import { ReadOnlyValue } from '../ReadOnlyValue.tsx'
import { accountCallbackOf, callbackSetupOf, verifyTokenOf } from './senderSetup.ts'
import { useProviderName } from './useProviderName.ts'

// Whether the Channel's sender is told what to send back by a bot's updates, not by delivery notices:
// a table over every Channel, so a new Channel names its answer.
const READS_UPDATES: Record<IntegrationChannel, boolean> = {
  email: false,
  sms: false,
  telegram: true,
  whatsapp: false,
}

// What the adapter's form holds: the update's input, of which only `inbound` is written (ADR 0206).
// No read shows the adapter's secrets, and a secret left blank keeps the stored one.
type AdapterValues = z.input<typeof zSiteUpdateIntegrationInput>

function useInboundTexts(telegram: boolean) {
  const { t } = useTranslation()
  return {
    description: telegram
      ? t(($) => $.settings.integrations.inbound.telegramDescription)
      : t(($) => $.settings.integrations.inbound.description),
    rotateConfirm: telegram
      ? t(($) => $.settings.integrations.inbound.telegramRotateUrlConfirm)
      : t(($) => $.settings.integrations.inbound.rotateUrlConfirm),
  }
}

function plainFrame({ actions, body }: { actions: ReactNode; body: ReactNode }) {
  return (
    <Stack>
      {actions}
      {body}
    </Stack>
  )
}

// The inbound side of the Integration as read (ADR 0254, ADR 0319): its hook URL with the operations
// on it, and the Inbound adapter its provider callbacks are read with, which a pencil opens in a
// dialog. The adapter's name and fields come from its Provider's manifest, so the frontend knows no
// adapter. A Telegram bot's adapter is fixed.
export function InboundForm({
  workspaceId,
  id,
  onClose,
  onSkip,
  frame = plainFrame,
}: {
  workspaceId: string
  id: string
  onClose: () => void
  onSkip?: () => void
  // Where the form's actions (Skip, Rotate URL) go: a setup section puts them in its header.
  frame?: (parts: { actions: ReactNode; body: ReactNode }) => ReactNode
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const path = { workspaceId, integrationId: id }
  const { data } = useSuspenseQuery(
    getSiteIntegrationsGetSuspenseQueryOptions(path.workspaceId, path.integrationId),
  )
  const telegram = READS_UPDATES[data.channel]
  const [editing, { open: openEdit, close: closeEdit }] = useDisclosure(false)
  const gone = useIntegrationGone(onClose)
  const saveError = t(($) => $.settings.integrations.inbound.saveError)
  // Retiring the old secrets of a rotation and a new hook key act on the stored Integration.
  const retire = useSiteIntegrationsUpdate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.integrations.inbound.retired)),
      onError: (error) => {
        if (!gone(error, saveError)) {
          actionFeedback.error(error, saveError)
        }
      },
    },
  })
  const rotateError = t(($) => $.settings.integrations.inbound.rotateUrlError)
  const rotate = useSiteIntegrationsCreateKeyRotation({
    mutation: {
      onSuccess: () =>
        actionFeedback.success(t(($) => $.settings.integrations.inbound.rotateUrlDone)),
      onError: (error) => {
        if (!gone(error, rotateError)) {
          actionFeedback.error(error, rotateError)
        }
      },
    },
  })
  const busy = retire.isPending || rotate.isPending
  const saved = data.inbound
  const retiring = saved?.secretsRetiring ?? []
  const texts = useInboundTexts(telegram)

  const onRotate = () => {
    confirm({
      title: t(($) => $.settings.integrations.inbound.rotateUrlConfirmTitle),
      name: data.name,
      description: texts.rotateConfirm,
      confirmLabel: t(($) => $.settings.integrations.inbound.rotateUrl),
      onConfirm: () => rotate.mutate(path),
    })
  }

  const actions = (
    <Group gap="xs">
      {onSkip && !telegram && (
        <Button variant="default" size="compact-sm" onClick={onSkip}>
          {t(($) => $.settings.integrations.feedback.skip)}
        </Button>
      )}
      <Button
        size="compact-sm"
        variant="default"
        loading={rotate.isPending}
        disabled={busy}
        onClick={onRotate}
      >
        {t(($) => $.settings.integrations.inbound.rotateUrl)}
      </Button>
    </Group>
  )
  const body = (
    <Stack>
      {onSkip && !saved && (
        <Alert color="yellow" title={t(($) => $.settings.integrations.feedback.missing)}>
          {t(($) => $.settings.integrations.feedback.missingBody)}
        </Alert>
      )}
      <Text c="dimmed" size="sm">
        {texts.description}
      </Text>
      <Stack gap={4}>
        <Text size="sm" variant="strong">
          {t(($) => $.settings.integrations.inbound.hookUrl)}
        </Text>
        <ReadOnlyValue
          value={data.hookUrl}
          copyLabel={t(($) => $.settings.copyValue, {
            value: t(($) => $.settings.integrations.inbound.hookUrl),
          })}
        />
      </Stack>
      {!telegram && <DeliveryNoticeStatus lastReceivedAt={data.lastDeliveryNoticeAt} />}
      {retiring.length > 0 ? (
        <Alert
          color="yellow"
          variant="light"
          title={t(($) => $.settings.integrations.inbound.rotating)}
        >
          <Stack gap="xs" align="flex-start">
            <Text size="sm">
              {t(($) => $.settings.integrations.inbound.rotatingDescription, {
                names: retiring,
              })}
            </Text>
            <Button
              size="compact-sm"
              variant="default"
              loading={retire.isPending}
              disabled={busy}
              onClick={() => retire.mutate({ ...path, data: { retireSecrets: true } })}
            >
              {t(($) => $.settings.integrations.inbound.retire)}
            </Button>
          </Stack>
        </Alert>
      ) : null}
      {telegram ? null : (
        <Group gap="xs">
          <Text size="sm" variant="strong">
            {t(($) => $.settings.integrations.inbound.adapter)}
          </Text>
          <Text size="sm">
            {saved?.adapter ?? t(($) => $.settings.integrations.inbound.noAdapter)}
          </Text>
          {data.inboundAdapters.length > 0 && (
            <ActionIcon
              variant="subtle"
              aria-label={t(($) => $.settings.integrations.inbound.change)}
              disabled={busy}
              onClick={openEdit}
            >
              <Icon icon={IconPencil} />
            </ActionIcon>
          )}
        </Group>
      )}
    </Stack>
  )

  return (
    <>
      {frame({ actions, body })}
      <Modal
        opened={editing}
        onClose={closeEdit}
        title={t(($) => $.settings.integrations.inbound.change)}
      >
        <AdapterForm path={path} data={data} onClose={closeEdit} />
      </Modal>
    </>
  )
}

// The form of the Inbound adapter: the adapter chosen among the ones the Provider's manifest lists
// (none clears it), and its fields drawn from the adapter's schema (ADR 0307). A newly chosen adapter
// starts from its own defaults: nothing of another carries over, and its secrets are required. The
// saved adapter starts from what the read shows, its secrets blank: a blank one keeps the stored one
// and a new value starts a rotation.
function AdapterForm({
  path,
  data,
  onClose,
}: {
  path: { workspaceId: string; integrationId: string }
  data: SiteIntegrationResource
  onClose: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const cancel = useModalCloseGuard()
  const setup = useSchemaParts()
  const saved = data.inbound
  const defaultValues: AdapterValues = {
    inbound: saved ? { adapter: saved.adapter, values: saved.values, secrets: {} } : null,
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zSiteUpdateIntegrationInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const gone = useIntegrationGone(onClose)
  const saveError = t(($) => $.settings.integrations.inbound.saveError)
  const mutation = useSiteIntegrationsUpdate({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.integrations.inbound.saved))
        onClose()
      },
      onError: (error) => {
        if (!gone(error, saveError)) {
          actionFeedback.error(error, saveError, form)
        }
      },
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: AdapterValues) {
    await mutation.mutateAsync({ ...path, data: body })
  }
  const held = useSelector(form.store, (state) => state.values.inbound ?? null)
  const adapters = data.inboundAdapters
  const chosen = adapters.find((a) => a.name === held?.adapter)
  const stored = held !== null && saved?.adapter === held.adapter

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="inbound">
          {(field) => (
            <field.SelectOfField<SiteInboundInput | null | undefined>
              label={t(($) => $.settings.integrations.inbound.adapter)}
              placeholder={t(($) => $.settings.integrations.inbound.noAdapter)}
              data={adapters.map((a) => ({ value: a.name, label: a.name }))}
              toOption={(value) => value?.adapter ?? null}
              fromOption={(option) => {
                const next = adapters.find((a) => a.name === option)
                if (next === undefined) {
                  return null
                }
                // The saved adapter comes back as it was read; another starts from its defaults.
                return saved?.adapter === next.name
                  ? { adapter: next.name, values: saved.values, secrets: {} }
                  : { adapter: next.name, ...settingsDefaults(next.secretSchema) }
              }}
              clearable
              clearButtonProps={{ 'aria-label': t(($) => $.actions.clear) }}
            />
          )}
        </form.AppField>
        {chosen && (
          <form.AppField name="inbound.values" validators={setup.validators}>
            {(field) => (
              <field.SettingsField
                secrets="inbound.secrets"
                // A newly chosen adapter draws its own fields afresh.
                key={chosen.name}
                schema={chosen.secretSchema}
                parts={setup.parts}
                editing={
                  stored
                    ? { secretNote: t(($) => $.settings.integrations.inbound.secretRotates) }
                    : undefined
                }
              />
            )}
          </form.AppField>
        )}
        <Group justify="flex-end">
          <Button variant="default" disabled={mutation.isPending} onClick={cancel}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={mutation.isPending}>
            {t(($) => $.settings.integrations.inbound.save)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}

// What a Connection's SMS sender says of its callbacks, from its Callback setup: the hook URL to
// paste when the app could not set it, that there are none when the sender has no callback.
export function SmsCallbackDetails({
  workspaceId,
  sender,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
}) {
  const { t } = useTranslation()
  const provider = useProviderName(workspaceId, sender.provider)
  const setup = callbackSetupOf(sender)
  // Present only for a manual setup of a Provider that asks for a token beside the address.
  const verifyToken = verifyTokenOf(sender)
  // A Provider that also posts to the account's own address: the sender's is named apart from it.
  const account = accountCallbackOf(sender)
  return (
    <Stack>
      {account && (
        <Text size="sm" variant="strong">
          {t(($) => $.settings.integrations.smsCallbacks.numberAddress)}
        </Text>
      )}
      {account && setup === 'registered' && (
        <Text size="sm">
          {t(($) => $.settings.integrations.smsCallbacks.accountRegistered, { provider })}
        </Text>
      )}
      {setup === 'manual' && (
        <Alert color="yellow" title={t(($) => $.settings.integrations.smsCallbacks.title)}>
          {verifyToken
            ? t(($) => $.settings.integrations.smsCallbacks.verifyBody, { provider })
            : t(($) => $.settings.integrations.smsCallbacks.body, { provider })}
        </Alert>
      )}
      {setup === 'none' ? (
        <Text size="sm">{t(($) => $.settings.integrations.smsCallbacks.none, { provider })}</Text>
      ) : (
        <Stack gap={4} align="flex-start">
          <Text size="sm" variant="strong">
            {t(($) => $.settings.integrations.inbound.hookUrl)}
          </Text>
          <ReadOnlyValue
            value={sender.hookUrl}
            copyLabel={t(($) => $.settings.copyValue, {
              value: t(($) => $.settings.integrations.inbound.hookUrl),
            })}
          />
        </Stack>
      )}
      {verifyToken && (
        <Stack gap={4} align="flex-start">
          <Text size="sm" variant="strong">
            {t(($) => $.settings.integrations.smsCallbacks.verifyToken)}
          </Text>
          <ReadOnlyValue
            value={verifyToken}
            copyLabel={t(($) => $.settings.copyValue, {
              value: t(($) => $.settings.integrations.smsCallbacks.verifyToken),
            })}
          />
        </Stack>
      )}
      {account && <AccountCallbackDetails provider={provider} callback={account} />}
      <DeliveryNoticeStatus lastReceivedAt={sender.lastDeliveryNoticeAt} />
    </Stack>
  )
}

// The account's own callback address: that it is registered, or what to paste while it is not.
function AccountCallbackDetails({
  provider,
  callback,
}: {
  provider: string
  callback: NonNullable<SiteIntegrationResource['config']['accountCallback']>
}) {
  const { t } = useTranslation()
  const { url, verifyToken } = callback
  return (
    <Stack gap="xs" align="flex-start">
      <Text size="sm" variant="strong">
        {t(($) => $.settings.integrations.smsCallbacks.accountAddress)}
      </Text>
      {callback.setup === 'manual' ? (
        <Alert color="yellow" title={t(($) => $.settings.integrations.smsCallbacks.accountTitle)}>
          {t(($) => $.settings.integrations.smsCallbacks.accountBody, { provider })}
        </Alert>
      ) : (
        <Text size="sm">
          {t(($) => $.settings.integrations.smsCallbacks.accountRegistered, { provider })}
        </Text>
      )}
      {url && (
        <ReadOnlyValue
          value={url}
          copyLabel={t(($) => $.settings.copyValue, {
            value: t(($) => $.settings.integrations.smsCallbacks.accountAddress),
          })}
        />
      )}
      {verifyToken && (
        <ReadOnlyValue
          value={verifyToken}
          copyLabel={t(($) => $.settings.copyValue, {
            value: t(($) => $.settings.integrations.smsCallbacks.verifyToken),
          })}
        />
      )}
    </Stack>
  )
}

export function DeliveryNoticeStatus({
  lastReceivedAt,
}: {
  lastReceivedAt: SiteIntegrationResource['lastDeliveryNoticeAt']
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  return (
    <Text size="sm">
      {lastReceivedAt
        ? t(($) => $.settings.integrations.inbound.lastDeliveryNotice, {
            at: formatDateTime(lastReceivedAt),
          })
        : t(($) => $.settings.integrations.inbound.noDeliveryNotice)}
    </Text>
  )
}
