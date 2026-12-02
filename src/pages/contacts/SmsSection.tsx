import { Button, Group, Modal, Stack, Text, Textarea, TextInput } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconBan, IconCircleCheck } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { headerControl } from '../../components/headerControl.ts'
import { PageHeader } from '../../components/PageHeader.tsx'
import {
  siteSmsConsentsConfirmMutation,
  siteSmsConsentsGetOptions,
  siteSmsConsentsOptOutMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { ConfirmationProvenance, OptOutVia } from '../../generated/site/types.gen.ts'
import { zConsentEvidence } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { trimmed, useSchemaForm } from '../../resources/schemaForm.ts'
import { AttributeTable } from './AttributeTable.tsx'

interface Props {
  workspaceId: string
  contactId: string
}

// The evidence a member records, each part trimmed and judged by the contract's rules.
const evidenceSchema = z.object({
  wording: trimmed(zConsentEvidence.shape.wording),
  source: trimmed(zConsentEvidence.shape.source),
  brand: trimmed(zConsentEvidence.shape.brand),
})

// Whether the contact's phone may be texted (ADR 0077): a text goes only to a number with an SMS
// Confirmation and no SMS opt-out. The card shows both, keyed by the number, with how the person
// opted out (a STOP, the link in a text, a send Twilio refused, by hand), and records what
// reached the Workspace by another route: consent collected elsewhere, with its evidence, and an
// opt-out. A contact without a phone has nothing to show.
export function SmsSection({ workspaceId, contactId }: Props) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const confirmOptOut = useConfirmation()
  const [consentOpened, { open: openConsent, close: closeConsent }] = useDisclosure(false)
  const path = { workspaceId, contactId }
  const consent = useQuery(siteSmsConsentsGetOptions({ path }))
  const form = useSchemaForm(evidenceSchema, { wording: '', source: '', brand: '' })

  const optOutVias: Record<OptOutVia, string> = {
    keyword: t(($) => $.contacts.smsOptOutViaKeyword),
    button: t(($) => $.contacts.smsOptOutViaButton),
    block: t(($) => $.contacts.smsOptOutViaBlock),
    link: t(($) => $.contacts.smsOptOutViaLink),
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

  const confirm = useResourceMutation({
    mutation: siteSmsConsentsConfirmMutation(),
    successMessage: t(($) => $.contacts.smsConsentRecorded),
    errorTitle: t(($) => $.contacts.smsConsentError),
    onDone: () => {
      form.reset()
      closeConsent()
    },
  })
  const optOut = useResourceMutation({
    mutation: siteSmsConsentsOptOutMutation(),
    successMessage: t(($) => $.contacts.smsOptOutRecorded),
    errorTitle: t(($) => $.contacts.smsOptOutError),
  })

  const state = consent.data
  if (!state?.phone) {
    return null
  }
  const confirmation = state.confirmation
  const stop = state.optOut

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
          {/* Not red: a consent recorded later undoes an opt-out (docs/standards/ui.md). */}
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
          <Text c="dimmed" size="sm">
            {t(($) => $.contacts.smsOptOutVia, { via: optOutVias[stop.via] })}
          </Text>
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
      <Modal
        opened={consentOpened}
        onClose={closeConsent}
        title={t(($) => $.contacts.smsRecordConsent)}
      >
        <form onSubmit={form.onSubmit((body) => confirm.mutate({ path, body }))}>
          <Stack>
            <Text size="sm" c="dimmed">
              {t(($) => $.contacts.smsConsentHint)}
            </Text>
            <Textarea
              label={t(($) => $.contacts.smsWording)}
              description={t(($) => $.contacts.smsWordingHint)}
              withAsterisk
              autosize
              minRows={2}
              data-autofocus
              {...form.getInputProps('wording')}
            />
            <TextInput
              label={t(($) => $.contacts.smsSource)}
              description={t(($) => $.contacts.smsSourceHint)}
              withAsterisk
              {...form.getInputProps('source')}
            />
            <TextInput
              label={t(($) => $.contacts.smsBrand)}
              description={t(($) => $.contacts.smsBrandHint)}
              withAsterisk
              {...form.getInputProps('brand')}
            />
            <Group justify="flex-end">
              <Button variant="default" onClick={closeConsent}>
                {t(($) => $.actions.cancel)}
              </Button>
              <Button type="submit" loading={confirm.isPending}>
                {t(($) => $.contacts.smsRecordConsent)}
              </Button>
            </Group>
          </Stack>
        </form>
      </Modal>
    </Stack>
  )
}
