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
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { exportRefused, useContactExport } from '../../hooks/useContactExport.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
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

// Nothing is held when every count is zero, no Contact exists and no tracking refusal stands (one is
// kept without a count of its own).
function holdsNothing(held: SiteContactHoldings): boolean {
  return (
    !held.contactHeld &&
    held.events === 0 &&
    held.deliveryRecords === 0 &&
    held.unsubscribes === 0 &&
    held.suppressions === 0 &&
    held.capturedMessages === 0 &&
    held.unsettledDeliveries === 0 &&
    held.whatsappUserIds === 0 &&
    held.trackingRefusals.length === 0
  )
}

// EraseAction is offered for every email address and phone number: the lookup informs, and an
// Erasure succeeds also when it finds nothing (ADR 0021).
function EraseAction({ workspaceId, address }: { workspaceId: string; address: string }) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const actionFeedback = useMutationFeedback()
  const erase = useSitePrivacyErasuresCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.privacy.erased)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.eraseErrorTitle),
        ),
    },
  })

  return (
    <Button
      variant="default"
      w="fit-content"
      loading={erase.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.settings.privacy.eraseConfirmTitle),
          name: address,
          description: t(($) => $.settings.privacy.eraseConfirmDescription),
          confirmLabel: t(($) => $.contacts.erase),
          onConfirm: () => erase.mutate({ workspaceId, data: { address } }),
        })
      }
    >
      {t(($) => $.contacts.erase)}
    </Button>
  )
}

// LookupResult shows what the Workspace holds for the looked-up address or number, as counts, and
// the refusals that still stand for it.
function LookupResult({
  workspaceId,
  address,
  held,
}: {
  workspaceId: string
  address: string
  held: SiteContactHoldings
}) {
  const { t } = useTranslation()

  if (holdsNothing(held)) {
    return (
      <Stack gap="xs">
        <Text>{t(($) => $.settings.privacy.nothingHeld)}</Text>
        <EraseAction workspaceId={workspaceId} address={address} />
      </Stack>
    )
  }
  return (
    <Stack gap="md">
      <Stack gap={4}>
        <Title order={3}>{t(($) => $.settings.privacy.resultTitle)}</Title>
        <Text>{t(($) => $.settings.privacy.unsubscribes, { n: held.unsubscribes })}</Text>
        <Text>{t(($) => $.settings.privacy.suppressions, { n: held.suppressions })}</Text>
      </Stack>
      <PersonHoldings workspaceId={workspaceId} address={address} held={held} />
      <Stack gap="xs">
        <Title order={3}>{t(($) => $.settings.privacy.standingTitle)}</Title>
        <StandingRefusals
          held={held}
          refreshQueryKey={privacyLookupOptions(workspaceId, address).queryKey}
        />
      </Stack>
    </Stack>
  )
}

// PersonHoldings is the Contact and the counts an Erasure removes, the Erase, and, for an email
// address, the Export: Export finds a person by email address alone.
function PersonHoldings({
  workspaceId,
  address,
  held,
}: {
  workspaceId: string
  address: string
  held: SiteContactHoldings
}) {
  const { t } = useTranslation()
  const exportMutation = useContactExport(workspaceId)
  const exportByKind = {
    email_address: (
      <DownloadTrigger
        data={async () => exportMutation.mutateAsync({ email: address })}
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
    ),
    phone_number: null,
  } satisfies Record<SiteContactHoldings['addressKind'], ReactNode>
  return (
    <Stack gap={4}>
      <Text>
        {held.contactHeld
          ? t(($) => $.settings.privacy.contactHeld)
          : t(($) => $.settings.privacy.contactNotHeld)}
      </Text>
      <Text>{t(($) => $.settings.privacy.events, { n: held.events })}</Text>
      <Text>{t(($) => $.settings.privacy.deliveryRecords, { n: held.deliveryRecords })}</Text>
      <Text>{t(($) => $.settings.privacy.whatsappUserIds, { n: held.whatsappUserIds })}</Text>
      <Text>{t(($) => $.settings.privacy.capturedMessages, { n: held.capturedMessages })}</Text>
      <Text>
        {t(($) => $.settings.privacy.unsettledDeliveries, {
          n: held.unsettledDeliveries,
        })}
      </Text>
      <Group mt="xs">
        {exportByKind[held.addressKind]}
        <EraseAction workspaceId={workspaceId} address={address} />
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
    // The address or number the result is about, as Export and Erase find the person by it.
    const looked = value.address.trim().toLowerCase()
    setAddress('')
    await lookupMutation.mutateAsync({ address: looked })
    setAddress(looked)
  }
  const lookup = useQuery({
    ...privacyLookupOptions(workspaceId, address),
    enabled: address !== '',
  })

  return (
    <Box>
      <SaveForm form={form} pending={lookupMutation.isPending} savesNothing>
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
          <LookupResult workspaceId={workspaceId} address={address} held={lookup.data} />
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
