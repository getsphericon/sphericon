import { Stack, Switch, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetVerifiedAddressRuleSuspenseQueryOptions,
  useSiteWorkspacesSetVerifiedAddressRule,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useConfirmationEmailRefusal } from '../../../hooks/useConfirmationEmailRefusal.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { can } from '../../../utils/permissions.ts'
import { verifiedAddressAnchor } from '../../../utils/settingAnchors.ts'

// VerifiedAddressSection is whether the Workspace sends marketing email only to a Verified address
// (ADR 0428). Every member sees it; an Owner or Admin changes it, after a confirmation that says who
// stops or starts getting email.
export function VerifiedAddressSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs" id={verifiedAddressAnchor}>
      <Title order={2}>{t(($) => $.settings.verifiedAddress.title)}</Title>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.verifiedAddress.description)}
      </Text>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.verifiedAddress.loadError)}
      >
        <VerifiedAddressRule workspace={workspace} />
      </QueryBoundary>
    </Stack>
  )
}

function VerifiedAddressRule({ workspace }: { workspace: SiteWorkspaceResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetVerifiedAddressRuleSuspenseQueryOptions(workspace.id),
  )
  const errorTitle = t(($) => $.settings.verifiedAddress.errorTitle)
  const refuseWithoutConfirmationEmail = useConfirmationEmailRefusal(workspace, errorTitle)
  const mutation = useSiteWorkspacesSetVerifiedAddressRule({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.verifiedAddress.saved)),
      onError: (error) => {
        if (!refuseWithoutConfirmationEmail(error)) {
          actionFeedback.error(error, errorTitle)
        }
      },
    },
  })
  const on = data.requireVerifiedAddress
  if (!can(workspace, 'workspace:update')) {
    return (
      <Text size="sm">
        {on ? t(($) => $.settings.verifiedAddress.on) : t(($) => $.settings.verifiedAddress.off)}
      </Text>
    )
  }
  const change = () =>
    confirm({
      title: on
        ? t(($) => $.settings.verifiedAddress.offTitle)
        : t(($) => $.settings.verifiedAddress.onTitle),
      description: on
        ? t(($) => $.settings.verifiedAddress.offDescription)
        : t(($) => $.settings.verifiedAddress.onDescription),
      confirmLabel: on
        ? t(($) => $.settings.verifiedAddress.offConfirm)
        : t(($) => $.settings.verifiedAddress.onConfirm),
      onConfirm: () =>
        mutation.mutate({ workspaceId: workspace.id, data: { requireVerifiedAddress: !on } }),
    })
  return (
    <Switch
      label={t(($) => $.settings.verifiedAddress.switchLabel)}
      checked={on}
      disabled={mutation.isPending}
      onChange={change}
    />
  )
}
