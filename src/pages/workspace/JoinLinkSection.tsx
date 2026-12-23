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
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

// useJoinLinkCreate makes (or replaces) the Join link with the creator's answer to "Tell me when
// someone joins", asked wherever a link is made (ADR 0317).
function useJoinLinkCreate(workspaceId: string) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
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
    create: (notifyMe: boolean) => mutation.mutate({ workspaceId, data: { notifyMe } }),
  }
}

// JoinLinkField is the Join link to copy, or Create link while the Workspace has none, which the
// invite dialog shows below the addresses (ADR 0317). It needs members:manage, as the dialog does.
export function JoinLinkField({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const link = useQuery(getSiteJoinLinkGetQueryOptions(workspaceId))
  const { create, pending } = useJoinLinkCreate(workspaceId)
  const [notifyMe, setNotifyMe] = useState(true)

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
      <Checkbox
        label={t(($) => $.joinLink.notifyMe)}
        description={t(($) => $.joinLink.notifyMeDescription)}
        checked={notifyMe}
        onChange={(event) => setNotifyMe(event.currentTarget.checked)}
      />
      <Button
        type="button"
        variant="default"
        loading={pending}
        onClick={() => create(notifyMe)}
        w="fit-content"
      >
        {t(($) => $.joinLink.create)}
      </Button>
    </Stack>
  )
}

// JoinLinkSection is the "Join link" panel of the Access tab: the link with its expiry to copy,
// Create new link (the old one ends at once) and Revoke, or Create link while there is none. Each
// creation asks "Tell me when someone joins", ticked by default; the Workspace keeps it with the
// link. It needs members:manage: the page does not render it for anyone else, and the API refuses
// them.
export function JoinLinkSection({ workspaceId }: { workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { formatDate } = useFormat()
  const confirm = useConfirmation()
  const link = useQuery(getSiteJoinLinkGetQueryOptions(workspaceId))
  const { create, pending } = useJoinLinkCreate(workspaceId)
  const [notifyMe, setNotifyMe] = useState(true)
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
      <PageHeader order={4} title={t(($) => $.joinLink.title)} />
      <Stack gap="sm">
        <Text size="sm" variant="description">
          {t(($) => $.joinLink.description)}
        </Text>
        {link.isError ? (
          <ApiErrorAlert error={link.error} title={t(($) => $.joinLink.loadError)} />
        ) : null}
        {link.data?.url ? (
          <>
            <CopyField label={t(($) => $.joinLink.title)} value={link.data.url} />
            {link.data.expiresAt ? (
              <Text size="sm" c="dimmed">
                {t(($) => $.joinLink.expires, { date: formatDate(link.data.expiresAt) })}
              </Text>
            ) : null}
          </>
        ) : null}
        <Checkbox
          label={t(($) => $.joinLink.notifyMe)}
          description={t(($) => $.joinLink.notifyMeDescription)}
          checked={notifyMe}
          onChange={(event) => setNotifyMe(event.currentTarget.checked)}
        />
        <Group>
          {link.isSuccess && link.data.url ? (
            <>
              <Button
                variant="default"
                loading={pending}
                onClick={() =>
                  confirm({
                    title: t(($) => $.joinLink.replaceConfirmTitle),
                    description: t(($) => $.joinLink.replaceConfirmDescription),
                    confirmLabel: t(($) => $.joinLink.replace),
                    onConfirm: () => create(notifyMe),
                  })
                }
              >
                {t(($) => $.joinLink.replace)}
              </Button>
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
            </>
          ) : (
            <Button
              variant="default"
              loading={pending}
              disabled={!link.isSuccess}
              onClick={() => create(notifyMe)}
            >
              {t(($) => $.joinLink.create)}
            </Button>
          )}
        </Group>
      </Stack>
    </Box>
  )
}
