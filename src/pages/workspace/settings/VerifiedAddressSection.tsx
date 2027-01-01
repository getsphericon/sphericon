import { Alert, Button, Group, Stack, Switch, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesGetVerifiedAddressRuleSuspenseQueryOptions,
  useSiteWorkspacesSetVerifiedAddressRule,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useConfirmationEmailRefusal } from '../../../hooks/useConfirmationEmailRefusal.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as privacyRoute } from '../../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { can } from '../../../utils/permissions.ts'
import { confirmationEmailAnchor, verifiedAddressAnchor } from '../../../utils/settingAnchors.ts'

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
  const set = (requireVerifiedAddress: boolean) =>
    mutation.mutate({ workspaceId: workspace.id, data: { requireVerifiedAddress } })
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
      onConfirm: () => set(!on),
    })
  return (
    <Stack gap="xs">
      {/* An upgrade left the rule off here; saving it either way ends the notice. */}
      {!on && data.heldBackAt !== null && (
        <Alert color="yellow" variant="light" title={t(($) => $.settings.verifiedAddress.heldBack)}>
          <Stack gap="xs" align="flex-start">
            <Text variant="description" size="sm">
              {t(($) => $.settings.verifiedAddress.heldBackDetail)}
            </Text>
            <Group gap="md">
              <AnchorLink
                to={privacyRoute.to}
                params={{ workspaceId: workspace.id }}
                hash={confirmationEmailAnchor}
                size="sm"
              >
                {t(($) => $.settings.confirmationEmail.setUpLink)}
              </AnchorLink>
              <Button
                variant="default"
                size="compact-sm"
                loading={mutation.isPending}
                onClick={() => set(false)}
              >
                {t(($) => $.settings.verifiedAddress.keepOff)}
              </Button>
            </Group>
          </Stack>
        </Alert>
      )}
      <Switch
        label={t(($) => $.settings.verifiedAddress.switchLabel)}
        checked={on}
        disabled={mutation.isPending}
        onChange={change}
      />
    </Stack>
  )
}
