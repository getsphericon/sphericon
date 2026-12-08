import {
  Alert,
  Box,
  Button,
  DownloadTrigger,
  Group,
  Stack,
  Text,
  TextInput,
  Title,
} from '@mantine/core'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { TableRefresh } from '../../components/TableRefresh.tsx'
import {
  siteContactsEraseMutation,
  siteContactsLookupOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteContactHoldings } from '../../generated/site/types.gen.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { exportRefused, useContactExport } from '../../hooks/useContactExport.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import { StandingRefusals } from './StandingRefusals.tsx'

// The two decisions the lookup drives. Erase is possible exactly while Erasure would find
// something: a Contact, delivery records or captured messages hold the address (kept
// opt-outs alone do not count). Nothing is held when every count is zero, no Contact exists and
// no tracking refusal stands (one is kept without a count of its own).
function canErase(held: SiteContactHoldings): boolean {
  return held.contactHeld || held.deliveryRecords > 0 || held.capturedMessages > 0
}

function holdsNothing(held: SiteContactHoldings): boolean {
  return (
    !held.contactHeld &&
    held.events === 0 &&
    held.deliveryRecords === 0 &&
    held.unsubscribes === 0 &&
    held.suppressions === 0 &&
    held.capturedMessages === 0 &&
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
  const erase = useMutation({
    ...siteContactsEraseMutation(),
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
  })

  return (
    <Button
      color="red"
      variant="light"
      w="fit-content"
      disabled={!canErase(held)}
      loading={erase.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.settings.privacy.eraseConfirmTitle, { email }),
          description: t(($) => $.settings.privacy.eraseConfirmDescription),
          confirmLabel: t(($) => $.contacts.erase),
          destructive: true,
          onConfirm: () => erase.mutate({ path: { workspaceId }, query: { email } }),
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
        <Title order={5}>{t(($) => $.settings.privacy.resultTitle)}</Title>
        <Text>{t(($) => $.settings.privacy.unsubscribes, { n: held.unsubscribes })}</Text>
        <Text>{t(($) => $.settings.privacy.suppressions, { n: held.suppressions })}</Text>
      </Stack>
      {byKind[held.addressKind]}
      <Stack gap="xs">
        <Group>
          <Title order={5}>{t(($) => $.settings.privacy.standingTitle)}</Title>
          <TableRefresh
            queryKey={
              siteContactsLookupOptions({ path: { workspaceId }, query: { address: email } })
                .queryKey
            }
          />
        </Group>
        <StandingRefusals held={held} />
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

// PrivacyRequestsSection answers the first step of a Privacy request: type the address or the
// phone number the person wrote from and see what the Workspace holds for it. The caller shows it
// to owners and admins only.
export function PrivacyRequestsSection({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const [draft, setDraft] = useState('')
  const [address, setAddress] = useState('')
  const lookup = useQuery({
    ...siteContactsLookupOptions({ path: { workspaceId }, query: { address } }),
    enabled: address !== '',
    retry: false,
  })

  return (
    <Box>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.privacy.description)}
      </Text>
      <form
        onSubmit={(event) => {
          event.preventDefault()
          setAddress(draft.trim().toLowerCase())
        }}
      >
        <Group align="flex-end">
          <TextInput
            label={t(($) => $.settings.privacy.addressLabel)}
            value={draft}
            onChange={(event) => setDraft(event.currentTarget.value)}
            miw={280}
          />
          <Button type="submit" loading={lookup.isFetching}>
            {t(($) => $.settings.privacy.lookup)}
          </Button>
        </Group>
      </form>
      <Stack mt="md">
        {lookup.isError ? (
          <Alert color="red">
            {hasErrorStatus(lookup.error, [422])
              ? t(($) => $.settings.privacy.invalidAddress)
              : t(($) => $.settings.privacy.lookupError)}
          </Alert>
        ) : null}
        {lookup.data ? (
          <LookupResult workspaceId={workspaceId} email={address} held={lookup.data} />
        ) : null}
      </Stack>
    </Box>
  )
}
