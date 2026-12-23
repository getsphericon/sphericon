import { Box, Button, DownloadTrigger, Group, Modal, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SitePrivacyLookupsCreateBody as zSitePrivacyLookupsCreateBody } from '../../generated/site-orval/forms.ts'
import type { SiteContactHoldings } from '../../generated/site-orval/models.ts'
import {
  getSitePrivacyLookupsCreateQueryOptions,
  useSitePrivacyErasuresCreate,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { exportRefused, useContactExport } from '../../hooks/useContactExport.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import { StandingRefusals } from './StandingRefusals.tsx'

// The lookup of a Privacy request is a read that travels as a POST, so that the address is in the
// body and no URL: Orval generates its query options (`readPost` in orval.config.ts).
function privacyLookupOptions(workspaceId: string, address: string) {
  return getSitePrivacyLookupsCreateQueryOptions(
    workspaceId,
    { address },
    { query: { retry: false } },
  )
}

// The two decisions the lookup drives. Erase is possible exactly while Erasure would find
// something: a Contact, delivery records, captured messages or unsettled store order deliveries
// hold the address (kept opt-outs alone do not count). Nothing is held when every count is zero,
// no Contact exists and no tracking refusal stands (one is kept without a count of its own).
function canErase(held: SiteContactHoldings): boolean {
  return (
    held.contactHeld ||
    held.deliveryRecords > 0 ||
    held.capturedMessages > 0 ||
    held.unsettledOrderDeliveries > 0
  )
}

function holdsNothing(held: SiteContactHoldings): boolean {
  return (
    !held.contactHeld &&
    held.events === 0 &&
    held.deliveryRecords === 0 &&
    held.unsubscribes === 0 &&
    held.suppressions === 0 &&
    held.capturedMessages === 0 &&
    held.unsettledOrderDeliveries === 0 &&
    held.trackingRefusals.length === 0
  )
}

// EraseAction is offered while canErase holds. A not-found answer means someone erased
// it meanwhile: say so; the QueryClient reads the lookup again, as after any write.
function EraseAction({
  workspaceId,
  email,
  held,
}: {
  workspaceId: string
  email: string
  held: SiteContactHoldings
}) {
  const { t } = useTranslation()
  const notify = useNotify()
  const confirm = useConfirmation()
  const apiErrorMessage = useApiErrorMessage()
  const erase = useSitePrivacyErasuresCreate({
    mutation: {
      onSuccess: () => {
        notify({
          outcome: 'success',
          title: t(($) => $.notifications.successTitle),
          message: t(($) => $.settings.privacy.erased),
        })
      },
      onError: (error) => {
        if (hasErrorStatus(error, [404])) {
          notify({ message: t(($) => $.settings.privacy.nothingFound) })
          return
        }
        notify({
          outcome: 'error',
          title: t(($) => $.alerts.eraseErrorTitle),
          message: apiErrorMessage(
            error,
            t(($) => $.notifications.errorMessage),
          ),
        })
      },
    },
  })

  return (
    <Button
      variant="default"
      w="fit-content"
      disabled={!canErase(held)}
      loading={erase.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.settings.privacy.eraseConfirmTitle, { email }),
          description: t(($) => $.settings.privacy.eraseConfirmDescription),
          confirmLabel: t(($) => $.contacts.erase),
          onConfirm: () => erase.mutate({ workspaceId, data: { email } }),
        })
      }
    >
      {t(($) => $.contacts.erase)}
    </Button>
  )
}

// LookupResult shows what the Workspace holds for the looked-up address, as counts, and the
// refusals that still stand for it. Erase and Export build on this result: Erase reads the same
// lookup (canErase) to decide whether it is offered. A phone number leads to neither, since both
// find a person by email address, so its result is the refusals alone.
function LookupResult({
  workspaceId,
  email,
  held,
}: {
  workspaceId: string
  email: string
  held: SiteContactHoldings
}) {
  const { t } = useTranslation()

  if (holdsNothing(held)) {
    return <Text>{t(($) => $.settings.privacy.nothingHeld)}</Text>
  }
  const byKind = {
    email_address: <EmailHoldings workspaceId={workspaceId} email={email} held={held} />,
    phone_number: (
      <Text variant="description" c="dimmed" size="sm">
        {t(($) => $.settings.privacy.phoneHint)}
      </Text>
    ),
  } satisfies Record<SiteContactHoldings['addressKind'], ReactNode>
  return (
    <Stack gap="md">
      <Stack gap={4}>
        <Title order={3}>{t(($) => $.settings.privacy.resultTitle)}</Title>
        <Text>{t(($) => $.settings.privacy.unsubscribes, { n: held.unsubscribes })}</Text>
        <Text>{t(($) => $.settings.privacy.suppressions, { n: held.suppressions })}</Text>
      </Stack>
      {byKind[held.addressKind]}
      <Stack gap="xs">
        <Title order={3}>{t(($) => $.settings.privacy.standingTitle)}</Title>
        <StandingRefusals
          held={held}
          refreshQueryKey={privacyLookupOptions(workspaceId, email).queryKey}
        />
      </Stack>
    </Stack>
  )
}

// EmailHoldings is what only an email address has: the Contact and the counts Erasure removes,
// and the Export and Erase that find the person by the address.
function EmailHoldings({
  workspaceId,
  email,
  held,
}: {
  workspaceId: string
  email: string
  held: SiteContactHoldings
}) {
  const { t } = useTranslation()
  const exportMutation = useContactExport(workspaceId)
  return (
    <Stack gap={4}>
      <Text>
        {held.contactHeld
          ? t(($) => $.settings.privacy.contactHeld)
          : t(($) => $.settings.privacy.contactNotHeld)}
      </Text>
      <Text>{t(($) => $.settings.privacy.events, { n: held.events })}</Text>
      <Text>{t(($) => $.settings.privacy.deliveryRecords, { n: held.deliveryRecords })}</Text>
      <Text>{t(($) => $.settings.privacy.capturedMessages, { n: held.capturedMessages })}</Text>
      <Text>
        {t(($) => $.settings.privacy.unsettledOrderDeliveries, {
          n: held.unsettledOrderDeliveries,
        })}
      </Text>
      <Group mt="xs">
        <DownloadTrigger
          data={async () => exportMutation.mutateAsync({ email })}
          onError={exportRefused}
        >
          {({ download, loading }) => (
            <Button
              variant="default"
              disabled={!held.contactHeld}
              loading={loading}
              onClick={download}
            >
              {t(($) => $.contacts.export)}
            </Button>
          )}
        </DownloadTrigger>
        <EraseAction workspaceId={workspaceId} email={email} held={held} />
      </Group>
    </Stack>
  )
}

type LookupValues = z.input<typeof zSitePrivacyLookupsCreateBody>

// PrivacyLookup answers the first step of a Privacy request: type the address or the phone number
// the person wrote from and see what the Workspace holds for it. The address is a small form of
// its own (ADR 0203): its schema asks for one, and the server's refusal of it shows under it; a
// refusal that names no field is the toast. The result is the lookup's query, which the
// QueryClient reads again after an Erase. It mounts with its modal, so the address and what is
// held for it go when the modal closes.
function PrivacyLookup({ workspaceId }: { workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [address, setAddress] = useState('')
  const start: LookupValues = { address: '' }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: zSitePrivacyLookupsCreateBody,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, lookUp(value)),
    },
  })
  const lookupMutation = useMutation({
    mutationFn: async (values: LookupValues) =>
      queryClient.query(privacyLookupOptions(workspaceId, values.address)),
    meta: { invalidates: false },
    onError: (error) =>
      actionFeedback.error(
        error,
        t(($) => $.settings.privacy.lookupError),
        form,
      ),
  })
  async function lookUp(value: LookupValues) {
    // The address the result is about, as Export and Erase find the person by it.
    const looked = value.address.trim().toLowerCase()
    setAddress('')
    await lookupMutation.mutateAsync({ address: looked })
    setAddress(looked)
  }
  const lookup = useQuery({
    ...privacyLookupOptions(workspaceId, address),
    enabled: address !== '',
    retry: false,
  })

  return (
    <Box>
      <SaveForm form={form} pending={lookupMutation.isPending}>
        <form.AppField name="address">
          {(f) => (
            <f.TextField
              label={t(($) => $.settings.privacy.addressLabel)}
              miw={280}
              data-autofocus
              inputContainer={(input) => (
                <Group gap="xs" wrap="nowrap">
                  <Box flex={1}>{input}</Box>
                  <Button type="submit" loading={lookupMutation.isPending}>
                    {t(($) => $.settings.privacy.lookup)}
                  </Button>
                </Group>
              )}
            />
          )}
        </form.AppField>
      </SaveForm>
      <Stack mt="md">
        {/* The lookup read again (after an Erase) and failed. */}
        {lookup.isError ? (
          <ApiErrorAlert error={lookup.error} title={t(($) => $.settings.privacy.lookupError)} />
        ) : null}
        {lookup.data ? (
          <LookupResult workspaceId={workspaceId} email={address} held={lookup.data} />
        ) : null}
      </Stack>
    </Box>
  )
}

// PrivacyRequestsSection offers the lookup of a Privacy request; the caller shows it to owners and
// admins only. The lookup is a task, not a setting, so it opens in a modal (docs/standards/ui.md,
// "Settings"), wide enough for the refusals' table.
export function PrivacyRequestsSection({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)

  return (
    <Stack gap="sm" align="flex-start">
      <Text variant="description" c="dimmed" size="sm">
        {t(($) => $.settings.privacy.description)}
      </Text>
      <Button variant="default" onClick={open}>
        {t(($) => $.settings.privacy.open)}
      </Button>
      <Modal opened={opened} onClose={close} size="xl" title={t(($) => $.settings.privacy.open)}>
        <PrivacyLookup workspaceId={workspaceId} />
      </Modal>
    </Stack>
  )
}
