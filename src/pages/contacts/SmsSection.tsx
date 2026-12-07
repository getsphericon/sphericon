import { Button, Group, Modal, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconBan, IconCircleCheck } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../components/headerControl.ts'
import { PageHeader } from '../../components/PageHeader.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteContactConsentsGetOptions,
  siteSmsConsentsConfirmMutation,
  siteSmsConsentsOptOutMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConfirmationProvenance,
  ConsentEvidence,
  OptOutVia,
} from '../../generated/site/types.gen.ts'
import { zConsentEvidence } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { AttributeTable } from './AttributeTable.tsx'
import { ConsentHistory, PastConsent } from './ConsentHistory.tsx'

interface Props {
  workspaceId: string
  contactId: string
}

const blankEvidence: ConsentEvidence = { wording: '', source: '', brand: '' }

// Whether the contact's phone may be texted (ADR 0077): a text goes only to a number with an SMS
// Confirmation and no SMS opt-out. The card shows both, keyed by the number, with how the person
// opted out (a STOP, the link in a text, a send Twilio refused, by hand), and records what
// reached the Workspace by another route: consent collected elsewhere, with its evidence, and an
// opt-out. A contact without a phone has nothing to show but the Consent history of a number it
// had, when one is kept. The phone's state and its history come from the contact's consent read,
// its SMS entry.
export function SmsSection({ workspaceId, contactId }: Props) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const confirmOptOut = useConfirmation()
  const [consentOpened, { open: openConsent, close: closeConsent }] = useDisclosure(false)
  const path = { workspaceId, contactId }
  const consent = useQuery(siteContactConsentsGetOptions({ path }))

  const optOutVias: Record<OptOutVia, string> = {
    keyword: t(($) => $.contacts.smsOptOutViaKeyword),
    button: t(($) => $.contacts.smsOptOutViaButton),
    block: t(($) => $.contacts.smsOptOutViaBlock),
    link: t(($) => $.contacts.smsOptOutViaLink),
    // An email-only way; the type covers every Channel, so the SMS section names it too.
    one_click: t(($) => $.contacts.smsOptOutViaOneClick),
    refused_send: t(($) => $.contacts.smsOptOutViaRefusedSend),
    manual: t(($) => $.contacts.smsOptOutViaManual),
    imported: t(($) => $.contacts.smsOptOutViaImported),
  }

  const provenances: Record<ConfirmationProvenance, string> = {
    double_opt_in: t(($) => $.contacts.smsProvenanceDoubleOptIn),
    keyword: t(($) => $.contacts.smsProvenanceKeyword),
    imported: t(($) => $.contacts.smsProvenanceImported),
    grandfathered: t(($) => $.contacts.smsProvenanceGrandfathered),
  }

  const optOut = useResourceMutation({
    mutation: siteSmsConsentsOptOutMutation(),
    successMessage: t(($) => $.contacts.smsOptOutRecorded),
    errorTitle: t(($) => $.contacts.smsOptOutError),
  })

  const sms = consent.data?.channels.find((entry) => entry.channel === 'sms')
  if (!sms) {
    return null
  }
  if (sms.destination === null) {
    return (
      <PastConsent
        title={t(($) => $.contacts.smsTitle)}
        workspaceId={workspaceId}
        history={sms.history}
      />
    )
  }
  const confirmation = sms.confirmation
  // An SMS opt-out is of every SMS of the Workspace: the one opt-out the phone has.
  const stop = sms.optOuts[0]

  const onOptOut = () =>
    confirmOptOut({
      title: t(($) => $.contacts.smsOptOutConfirmTitle),
      description: t(($) => $.contacts.smsOptOutConfirmDescription),
      confirmLabel: t(($) => $.contacts.smsRecordOptOut),
      onConfirm: () => optOut.mutate({ path }),
    })

  return (
    <Stack>
      <PageHeader order={5} title={t(($) => $.contacts.smsTitle)}>
        <Button.Group>
          <Button
            {...headerControl}
            leftSection={<IconCircleCheck size={14} aria-hidden />}
            onClick={openConsent}
          >
            {t(($) => $.contacts.smsRecordConsent)}
          </Button>
          {stop ? null : (
            <Button
              {...headerControl}
              leftSection={<IconBan size={14} aria-hidden />}
              loading={optOut.isPending}
              onClick={onOptOut}
            >
              {t(($) => $.contacts.smsRecordOptOut)}
            </Button>
          )}
        </Button.Group>
      </PageHeader>
      {stop ? (
        <Stack gap={0}>
          <Text c="red" size="sm">
            {t(($) => $.contacts.smsOptedOut, { at: formatDateTime(stop.optedOutAt) })}
          </Text>
          {/* An opt-out recorded before the way was kept says nothing of how. */}
          {stop.via ? (
            <Text c="dimmed" size="sm">
              {t(($) => $.contacts.smsOptOutVia, { via: optOutVias[stop.via] })}
            </Text>
          ) : null}
        </Stack>
      ) : null}
      {confirmation ? (
        <AttributeTable
          rows={[
            {
              label: t(($) => $.contacts.smsConfirmedAt),
              value: formatDateTime(confirmation.confirmedAt),
            },
            {
              label: t(($) => $.contacts.smsProvenance),
              value: provenances[confirmation.provenance],
            },
            { label: t(($) => $.contacts.smsWording), value: confirmation.wording ?? '' },
            { label: t(($) => $.contacts.smsSource), value: confirmation.source ?? '' },
            { label: t(($) => $.contacts.smsBrand), value: confirmation.brand ?? '' },
          ]}
        />
      ) : (
        <Text c="dimmed" size="sm">
          {t(($) => $.contacts.smsNoConsent)}
        </Text>
      )}
      <ConsentHistory workspaceId={workspaceId} history={sms.history} />
      <Modal
        opened={consentOpened}
        onClose={closeConsent}
        title={t(($) => $.contacts.smsRecordConsent)}
      >
        <ConsentForm path={path} onDone={closeConsent} />
      </Modal>
    </Stack>
  )
}

// ConsentForm records the evidence of a consent collected elsewhere, each part as typed: the server
// trims it and refuses a part left blank (ADR 0206).
function ConsentForm({ path, onDone }: { path: Props; onDone: () => void }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: blankEvidence,
    validators: { onChange: zConsentEvidence },
    onSubmit: ({ value }) => save(value),
  })
  const confirm = useResourceMutation({
    mutation: siteSmsConsentsConfirmMutation(),
    successMessage: t(($) => $.contacts.smsConsentRecorded),
    errorTitle: t(($) => $.contacts.smsConsentError),
    form,
    onDone,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(body: ConsentEvidence) {
    confirm.mutate({ path, body })
  }

  return (
    <SaveForm form={form} pending={confirm.isPending}>
      <Stack>
        <Text size="sm" c="dimmed">
          {t(($) => $.contacts.smsConsentHint)}
        </Text>
        <form.AppField name="wording">
          {(field) => (
            <field.TextareaField
              label={t(($) => $.contacts.smsWording)}
              description={t(($) => $.contacts.smsWordingHint)}
              withAsterisk
              autosize
              minRows={2}
              data-autofocus
            />
          )}
        </form.AppField>
        <form.AppField name="source">
          {(field) => (
            <field.TextField
              label={t(($) => $.contacts.smsSource)}
              description={t(($) => $.contacts.smsSourceHint)}
              withAsterisk
            />
          )}
        </form.AppField>
        <form.AppField name="brand">
          {(field) => (
            <field.TextField
              label={t(($) => $.contacts.smsBrand)}
              description={t(($) => $.contacts.smsBrandHint)}
              withAsterisk
            />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={onDone}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={confirm.isPending}>
            {t(($) => $.contacts.smsRecordConsent)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}
