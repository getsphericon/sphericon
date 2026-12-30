import { Box, Button, Checkbox, Group, Stack, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CopyField } from '../../components/CopyField.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import {
  getSiteJoinLinkGetQueryOptions,
  useSiteJoinLinkCreate,
  useSiteJoinLinkRevoke,
} from '../../generated/site-orval/site-join-link/site-join-link.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

// useJoinLinkCreate makes (or replaces) the Join link with the creator's answer to "Tell me when
// someone joins", asked wherever a link is made and ticked by default (ADR 0317).
function useJoinLinkCreate(workspaceId: string, onCreated?: () => void) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const [notifyMe, setNotifyMe] = useState(true)
  const mutation = useSiteJoinLinkCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.joinLink.created)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.joinLink.createError),
        ),
    },
  })
  return {
    pending: mutation.isPending,
    notifyMe,
    setNotifyMe,
    create: () =>
      mutation.mutate({ workspaceId, data: { notifyMe } }, { onSuccess: () => onCreated?.() }),
  }
}

function NotifyMeCheckbox({
  checked,
  onChange,
}: {
  checked: boolean
  onChange: (checked: boolean) => void
}) {
  const { t } = useTranslation()
  return (
    <Checkbox
      label={t(($) => $.joinLink.notifyMe)}
      description={t(($) => $.joinLink.notifyMeDescription)}
      checked={checked}
      onChange={(event) => onChange(event.currentTarget.checked)}
    />
  )
}

// JoinLinkField is the Join link to copy, or Create link while the Workspace has none, which the
// invite dialog shows below the addresses (ADR 0317). It needs members:manage, as the dialog does.
export function JoinLinkField({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const link = useQuery(getSiteJoinLinkGetQueryOptions(workspaceId))
  const { notifyMe, setNotifyMe, create, pending } = useJoinLinkCreate(workspaceId)

  if (!link.isSuccess) {
    return null
  }
  return link.data.url ? (
    <CopyField
      label={t(($) => $.joinLink.title)}
      description={t(($) => $.joinLink.dialogHint)}
      value={link.data.url}
    />
  ) : (
    <Stack gap="xs">
      <Text size="sm">{t(($) => $.joinLink.dialogNone)}</Text>
      <NotifyMeCheckbox checked={notifyMe} onChange={setNotifyMe} />
      <Button type="button" variant="default" loading={pending} onClick={create} w="fit-content">
        {t(($) => $.joinLink.create)}
      </Button>
    </Stack>
  )
}

// JoinLinkCreateForm is the body of the dialog that makes the link: what making it does, then the
// question asked at each creation. The page itself shows neither, as both matter only then.
function JoinLinkCreateForm({
  workspaceId,
  description,
  confirmLabel,
  onClose,
}: {
  workspaceId: string
  description: string
  confirmLabel: string
  onClose: () => void
}) {
  const { t } = useTranslation()
  const { notifyMe, setNotifyMe, create, pending } = useJoinLinkCreate(workspaceId, onClose)
  return (
    <Stack>
      <Text size="sm">{description}</Text>
      <NotifyMeCheckbox checked={notifyMe} onChange={setNotifyMe} />
      <Group justify="flex-end">
        <Button variant="default" onClick={onClose}>
          {t(($) => $.actions.cancel)}
        </Button>
        <Button loading={pending} onClick={create}>
          {confirmLabel}
        </Button>
      </Group>
    </Stack>
  )
}

// JoinLinkSection is the "Join link" panel of the Access tab: the link with its expiry to copy,
// Create new link (the old one ends at once) and Revoke, or Create link while there is none. Each
// creation asks "Tell me when someone joins" in its dialog, ticked by default; the Workspace keeps
// it with the link. It needs members:manage: the page does not render it for anyone else, and the
// API refuses them.
export function JoinLinkSection({ workspaceId }: { workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { formatDate } = useFormat()
  const confirm = useConfirmation()
  const link = useQuery(getSiteJoinLinkGetQueryOptions(workspaceId))
  const creation = useActionModal(
    t(($) => $.joinLink.createTitle),
    (close) => (
      <JoinLinkCreateForm
        workspaceId={workspaceId}
        description={t(($) => $.joinLink.createDescription)}
        confirmLabel={t(($) => $.joinLink.create)}
        onClose={close}
      />
    ),
  )
  const replacement = useActionModal(
    t(($) => $.joinLink.replaceConfirmTitle),
    (close) => (
      <JoinLinkCreateForm
        workspaceId={workspaceId}
        description={t(($) => $.joinLink.replaceConfirmDescription)}
        confirmLabel={t(($) => $.joinLink.replace)}
        onClose={close}
      />
    ),
  )
  const revoke = useSiteJoinLinkRevoke({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.joinLink.revoked)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.joinLink.revokeError),
        ),
    },
  })

  return (
    <Box>
      <PageHeader order={2} title={t(($) => $.joinLink.title)}>
        {link.data?.url ? (
          <Group gap="xs" wrap="nowrap">
            <Button
              variant="default"
              loading={revoke.isPending}
              onClick={() =>
                confirm({
                  title: t(($) => $.joinLink.revokeConfirmTitle),
                  description: t(($) => $.joinLink.revokeConfirmDescription),
                  confirmLabel: t(($) => $.joinLink.revoke),
                  onConfirm: () => revoke.mutate({ workspaceId }),
                })
              }
            >
              {t(($) => $.joinLink.revoke)}
            </Button>
            <Button variant="default" onClick={replacement.open}>
              {t(($) => $.joinLink.replace)}
            </Button>
          </Group>
        ) : (
          <Button variant="default" disabled={!link.isSuccess} onClick={creation.open}>
            {t(($) => $.joinLink.create)}
          </Button>
        )}
      </PageHeader>
      {creation.modal}
      {replacement.modal}
      <Stack gap="sm">
        <Text size="sm" c="dimmed" variant="description">
          {t(($) => $.joinLink.description)}
        </Text>
        {link.isError ? (
          <ApiErrorAlert error={link.error} title={t(($) => $.joinLink.loadError)} />
        ) : null}
        {link.data?.url ? (
          <CopyField
            maw={480}
            aria-label={t(($) => $.joinLink.title)}
            description={
              link.data.expiresAt
                ? t(($) => $.joinLink.expires, { date: formatDate(link.data.expiresAt) })
                : undefined
            }
            value={link.data.url}
          />
        ) : null}
      </Stack>
    </Box>
  )
}
