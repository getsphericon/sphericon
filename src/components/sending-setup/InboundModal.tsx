import { Alert, Button, Group, Modal, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteIntegrationsGetOptions,
  siteIntegrationsRegenerateKeyMutation,
  siteIntegrationsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  InboundAdapterName,
  SiteInbound,
  SiteInboundInput,
  SiteIntegrationResource,
} from '../../generated/site/types.gen.ts'
import { zSiteUpdateIntegrationInput } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useIntegrationGone } from '../../hooks/useIntegrationGone.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { CodeBlock } from '../CodeBlock.tsx'
import { CopyTextButton } from '../CopyTextButton.tsx'
import { LeaveDialog } from '../LeaveDialog.tsx'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'

// The Integration as the form holds it: the update's input, which the read is (ADR 0206). The
// adapter's secrets are read blank, and a secret left blank keeps the stored one.
type InboundValues = z.input<typeof zSiteUpdateIntegrationInput>

type Adapter = SiteInboundInput['adapter']
type SesForm = Extract<SiteInboundInput, { adapter: 'ses' }>['form']['form']

// What a form of SES's callbacks newly chosen starts from, as blank as an adapter's.
const BLANK_SES_FORM = {
  sns: () => ({ form: 'sns', topic: '' }),
  eventPublishing: () => ({ form: 'eventPublishing', user: '', secret: '' }),
} satisfies Record<SesForm, () => Extract<SiteInboundInput, { adapter: 'ses' }>['form']>

// What an adapter newly chosen starts from: its settings blank. No setting of another adapter
// carries over, and a secret is required. A table keyed by every adapter the contract names, so
// one it adds fails to compile until it has its blank.
const BLANK = {
  ses: () => ({ adapter: 'ses', form: BLANK_SES_FORM.sns() }),
  postmark: () => ({ adapter: 'postmark', user: '', secret: '' }),
  mailgun: () => ({ adapter: 'mailgun', signingKey: '' }),
  twilio: () => ({ adapter: 'twilio', authToken: '' }),
  telegram: () => ({ adapter: 'telegram' }),
} satisfies Record<Adapter, () => SiteInboundInput>

// The secrets the saved adapter reads as rotating, which the form's alert names.
function retiringOf(saved: SiteInbound | null): readonly string[] {
  switch (saved?.adapter) {
    case 'ses':
      return saved.form.form === 'eventPublishing' ? saved.form.secretsRetiring : []
    case 'postmark':
    case 'mailgun':
    case 'twilio':
      return saved.secretsRetiring
    case 'telegram':
    case undefined:
      break
  }
  return []
}

function useInboundTexts(telegram: boolean) {
  const { t } = useTranslation()
  return {
    description: telegram
      ? t(($) => $.settings.integrations.inbound.telegramDescription)
      : t(($) => $.settings.integrations.inbound.description),
    regenerateConfirm: telegram
      ? t(($) => $.settings.integrations.inbound.telegramRegenerateConfirm)
      : t(($) => $.settings.integrations.inbound.regenerateConfirm),
  }
}

// The inbound side of the Integration as read (ADR 0254): its hook URL with the operations on it,
// and the Inbound adapter its provider callbacks are read with. A Telegram bot's and a Twilio
// account's adapter are fixed; a Twilio Auth Token is a setting of its adapter to rotate here. A
// Save the server accepts closes the modal.
export function InboundForm({
  workspaceId,
  id,
  onClose,
  onSaved = onClose,
  onSkip,
}: {
  workspaceId: string
  id: string
  onClose: () => void
  onSaved?: (sender: SiteIntegrationResource) => void
  onSkip?: (sender: SiteIntegrationResource) => void
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const path = { workspaceId, id }
  const { data } = useSuspenseQuery(siteIntegrationsGetOptions({ path }))
  const telegram = data.provider === 'telegram'
  // The read is the write's shape: its secrets are blank and its secretsSet and secretsRetiring
  // are taken and ignored by a write.
  const values: InboundValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateIntegrationInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const gone = useIntegrationGone(onClose)
  const saveError = t(($) => $.settings.integrations.inbound.saveError)
  const mutation = useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    successMessage: t(($) => $.settings.integrations.inbound.saved),
    errorTitle: saveError,
    // An Integration deleted while the modal was open closes it, and the list drops it.
    handleError: (error) => gone(error, saveError),
    form,
    onDone: onSaved,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: InboundValues) {
    await mutation.mutateAsync({ path, body })
  }
  // Retiring the old secrets of a rotation and a new hook key act on the stored Integration: they
  // wait while the form holds a change or a write is under way.
  const retire = useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    successMessage: t(($) => $.settings.integrations.inbound.retired),
    errorTitle: saveError,
    handleError: (error) => gone(error, saveError),
  })
  const regenerateError = t(($) => $.settings.integrations.inbound.regenerateError)
  const regenerate = useResourceMutation({
    mutation: siteIntegrationsRegenerateKeyMutation(),
    successMessage: t(($) => $.settings.integrations.inbound.regenerated),
    errorTitle: regenerateError,
    handleError: (error) => gone(error, regenerateError),
  })
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const held = useSelector(form.store, (state) => state.values.inbound ?? null)
  const adapters = data.inboundAdapters
  const busy = changed || mutation.isPending || retire.isPending || regenerate.isPending
  const saved = data.inbound
  const retiring = retiringOf(saved)
  const texts = useInboundTexts(telegram)

  // A secret the saved adapter holds says a blank keeps it and a new one starts a rotation; one of
  // another adapter (or form) is not stored, and is required.
  const secretProps = (stored: boolean) =>
    stored
      ? {
          placeholder: t(($) => $.settings.integrations.inbound.secretKeep),
          description: t(($) => $.settings.integrations.inbound.secretRotates),
        }
      : { required: true }
  const adapterLabels = {
    ses: t(($) => $.settings.integrations.inbound.adapterSes),
    postmark: t(($) => $.settings.integrations.inbound.adapterPostmark),
    mailgun: t(($) => $.settings.integrations.inbound.adapterMailgun),
    twilio: t(($) => $.settings.integrations.inbound.adapterTwilio),
    telegram: t(($) => $.settings.integrations.inbound.adapterTelegram),
  } satisfies Record<InboundAdapterName, string>
  const sesFormLabels = {
    sns: t(($) => $.settings.integrations.inbound.sesFormSns),
    eventPublishing: t(($) => $.settings.integrations.inbound.sesFormEventPublishing),
  } satisfies Record<SesForm, string>

  // The fields of SES's form the form holds.
  const sesFields = (ses: Extract<SiteInboundInput, { adapter: 'ses' }>) => {
    switch (ses.form.form) {
      case 'sns':
        return (
          <>
            <Text size="sm">{t(($) => $.settings.integrations.inbound.sesSnsSetup)}</Text>
            <form.AppField name="inbound.form.topic">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.inbound.sesTopic)}
                  description={t(($) => $.settings.integrations.inbound.sesTopicHint)}
                  placeholder="arn:aws:sns:eu-west-1:123456789012:ses-events"
                  required
                />
              )}
            </form.AppField>
          </>
        )
      case 'eventPublishing':
        return (
          <>
            <Text size="sm">
              {t(($) => $.settings.integrations.inbound.sesEventPublishingSetup)}
            </Text>
            <form.AppField name="inbound.form.user">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.inbound.sesUser)}
                  description={t(($) => $.settings.integrations.inbound.sesUserHint)}
                  required
                />
              )}
            </form.AppField>
            <form.AppField name="inbound.form.secret">
              {(field) => (
                <field.PasswordField
                  label={t(($) => $.settings.integrations.inbound.sesSecret)}
                  description={t(($) => $.settings.integrations.inbound.sesSecretHint)}
                  {...secretProps(
                    saved?.adapter === 'ses' &&
                      saved.form.form === 'eventPublishing' &&
                      saved.form.secretsSet.includes('secret'),
                  )}
                />
              )}
            </form.AppField>
          </>
        )
    }
    return null
  }

  // The fields of the adapter the form holds.
  const adapterFields = () => {
    switch (held?.adapter) {
      case 'ses':
        return (
          <>
            <form.AppField name="inbound.form">
              {(field) => (
                <field.SelectOfField<typeof held.form>
                  label={t(($) => $.settings.integrations.inbound.sesForm)}
                  data={Object.entries(sesFormLabels).map(([value, label]) => ({ value, label }))}
                  toOption={(value) => value.form}
                  // A newly chosen form starts blank: nothing of the other carries over.
                  fromOption={(option) =>
                    option === 'eventPublishing'
                      ? BLANK_SES_FORM.eventPublishing()
                      : BLANK_SES_FORM.sns()
                  }
                  allowDeselect={false}
                />
              )}
            </form.AppField>
            {sesFields(held)}
          </>
        )
      case 'postmark':
        return (
          <>
            <Text size="sm">{t(($) => $.settings.integrations.inbound.postmarkSetup)}</Text>
            <form.AppField name="inbound.user">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.integrations.inbound.postmarkUser)}
                  description={t(($) => $.settings.integrations.inbound.postmarkUserHint)}
                  required
                />
              )}
            </form.AppField>
            <form.AppField name="inbound.secret">
              {(field) => (
                <field.PasswordField
                  label={t(($) => $.settings.integrations.inbound.postmarkSecret)}
                  {...secretProps(
                    saved?.adapter === 'postmark' && saved.secretsSet.includes('secret'),
                  )}
                />
              )}
            </form.AppField>
          </>
        )
      case 'mailgun':
        return (
          <>
            <Text size="sm">{t(($) => $.settings.integrations.inbound.mailgunSetup)}</Text>
            <form.AppField name="inbound.signingKey">
              {(field) => (
                <field.PasswordField
                  label={t(($) => $.settings.integrations.inbound.mailgunSigningKey)}
                  description={t(($) => $.settings.integrations.inbound.mailgunSigningKeyHint)}
                  {...secretProps(
                    saved?.adapter === 'mailgun' && saved.secretsSet.includes('signingKey'),
                  )}
                />
              )}
            </form.AppField>
          </>
        )
      case 'twilio':
        return (
          <form.AppField name="inbound.authToken">
            {(field) => (
              <field.PasswordField
                label={t(($) => $.settings.integrations.fields.authToken)}
                description={t(($) => $.settings.integrations.fields.authTokenHint)}
                {...secretProps(
                  saved?.adapter === 'twilio' && saved.secretsSet.includes('authToken'),
                )}
              />
            )}
          </form.AppField>
        )
      case 'telegram':
      case undefined:
        break
    }
    return null
  }

  const onRegenerate = () => {
    confirm({
      title: t(($) => $.settings.integrations.inbound.regenerateConfirmTitle),
      description: texts.regenerateConfirm,
      confirmLabel: t(($) => $.settings.integrations.inbound.regenerate),
      onConfirm: () => regenerate.mutate({ path }),
    })
  }

  return (
    <>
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
          <Text size="sm" fw={500}>
            {t(($) => $.settings.integrations.inbound.hookUrl)}
          </Text>
          <CodeBlock>{data.hookUrl}</CodeBlock>
          <Group>
            <CopyTextButton value={data.hookUrl} size="compact-sm" />
            <Button
              size="compact-sm"
              variant="light"
              loading={regenerate.isPending}
              disabled={busy}
              onClick={onRegenerate}
            >
              {t(($) => $.settings.integrations.inbound.regenerate)}
            </Button>
          </Group>
        </Stack>
        {data.channel !== 'telegram' && (
          <DeliveryNoticeStatus lastReceivedAt={data.lastDeliveryNoticeAt} />
        )}
        {retiring.length > 0 ? (
          <Alert
            color="yellow"
            variant="light"
            title={t(($) => $.settings.integrations.inbound.rotating)}
          >
            <Stack gap="xs" align="flex-start">
              <Text size="sm">
                {t(($) => $.settings.integrations.inbound.rotatingDescription, {
                  names: retiring.join(', '),
                })}
              </Text>
              <Button
                size="compact-sm"
                variant="light"
                loading={retire.isPending}
                disabled={busy}
                onClick={() => retire.mutate({ path, body: { retireSecrets: true } })}
              >
                {t(($) => $.settings.integrations.inbound.retire)}
              </Button>
            </Stack>
          </Alert>
        ) : null}
        {telegram ? null : (
          <SaveForm form={form} pending={mutation.isPending}>
            <Stack>
              {adapters.length === 0 ? null : (
                <form.AppField name="inbound">
                  {(field) => (
                    <field.SelectOfField<SiteInboundInput | null | undefined>
                      label={t(($) => $.settings.integrations.inbound.adapter)}
                      placeholder={t(($) => $.settings.integrations.inbound.noAdapter)}
                      data={adapters.map((a) => ({ value: a, label: adapterLabels[a] }))}
                      toOption={(value) => value?.adapter ?? null}
                      // A newly chosen adapter starts blank: nothing of another carries over.
                      fromOption={(option) => {
                        const chosen = adapters.find((a) => a === option)
                        return chosen === undefined ? null : BLANK[chosen]()
                      }}
                      clearable
                    />
                  )}
                </form.AppField>
              )}
              {adapterFields()}
              <Group justify="flex-end">
                {onSkip && (
                  <Button variant="default" onClick={() => onSkip(data)}>
                    {t(($) => $.settings.integrations.feedback.skip)}
                  </Button>
                )}
                {(!onSkip || held) && (
                  <Button type="submit" loading={mutation.isPending}>
                    {t(($) =>
                      onSkip
                        ? $.settings.integrations.feedback.save
                        : $.settings.integrations.inbound.save,
                    )}
                  </Button>
                )}
              </Group>
            </Stack>
          </SaveForm>
        )}
      </Stack>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

export function TwilioFeedbackDetails({ sender }: { sender: SiteIntegrationResource }) {
  const { t } = useTranslation()
  return (
    <Stack>
      <Alert color="yellow" title={t(($) => $.settings.integrations.twilioCallbacks.title)}>
        {t(($) => $.settings.integrations.twilioCallbacks.body)}
      </Alert>
      <Stack gap={4} align="flex-start">
        <Text size="sm" fw={500}>
          {t(($) => $.settings.integrations.inbound.hookUrl)}
        </Text>
        <CodeBlock maw="100%">{sender.hookUrl}</CodeBlock>
        <CopyTextButton value={sender.hookUrl} size="compact-sm" />
      </Stack>
      <DeliveryNoticeStatus lastReceivedAt={sender.lastDeliveryNoticeAt} />
    </Stack>
  )
}

function DeliveryNoticeStatus({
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

interface InboundModalProps {
  workspaceId: string
  integration: SiteIntegrationResource | null
  onClose: () => void
}

// The inbound side of an Integration (ADR 0254) in a modal.
export function InboundModal({ workspaceId, integration, onClose }: InboundModalProps) {
  const { t } = useTranslation()
  return (
    <Modal
      opened={integration !== null}
      onClose={onClose}
      size="lg"
      title={t(($) => $.settings.integrations.inbound.title, { name: integration?.name ?? '' })}
    >
      {integration ? (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.integrations.loadError)}
        >
          {integration.config.kind === 'connectedSms' ? (
            <TwilioFeedbackDetails sender={integration} />
          ) : (
            <InboundForm workspaceId={workspaceId} id={integration.id} onClose={onClose} />
          )}
        </QueryBoundary>
      ) : null}
    </Modal>
  )
}
