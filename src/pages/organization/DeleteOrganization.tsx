import { Alert, Anchor, Button, Stack, Text, Title } from '@mantine/core'
import { modals } from '@mantine/modals'
import { useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import type { SiteOrganizationDeletion } from '../../generated/site-orval/models.ts'
import {
  getSiteOrganizationsPreviewDeletionQueryOptions,
  useSiteOrganizationsDelete,
} from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as indexRoute } from '../../routes/index.tsx'

const names = (workspaces: { name: string }[]) => workspaces.map(({ name }) => name).join(', ')

// What refuses the deletion now: the live Workspaces first, and without one the deletion blocks.
function Refusal({ standing }: { standing: SiteOrganizationDeletion }) {
  const { t } = useTranslation()

  if (standing.liveWorkspaces.length > 0) {
    return (
      <Alert color="yellow" variant="light">
        {t(($) => $.organization.deletion.liveWorkspaces, {
          workspaces: names(standing.liveWorkspaces),
        })}
      </Alert>
    )
  }
  return (
    <Stack>
      {standing.blocks.map(({ message, actionUrl }) => (
        <Alert key={`${message} ${actionUrl}`} color="yellow" variant="light">
          <Stack gap="xs">
            <Text>{message}</Text>
            {actionUrl === null ? null : (
              <Anchor href={actionUrl} target="_blank" rel="noreferrer">
                {t(($) => $.organization.deletion.resolve)}
              </Anchor>
            )}
          </Stack>
        </Alert>
      ))}
    </Stack>
  )
}

// DeleteOrganization is the danger zone of General (ADR 0411): the Organization is deleted by
// typing its name, once nothing holds it back. What holds it back is read as the action is taken.
export function DeleteOrganization({
  organizationId,
  name,
}: {
  organizationId: string
  name: string
}) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const confirm = useConfirmation()
  const actionFeedback = useMutationFeedback()
  const deletion = useSiteOrganizationsDelete({
    mutation: {
      onSuccess: async () => {
        actionFeedback.success(t(($) => $.organization.deletion.deleted))
        await navigate({ to: indexRoute.to })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.deletion.errorTitle),
        ),
    },
  })

  const onDelete = async () => {
    let standing
    try {
      standing = await queryClient.query({
        ...getSiteOrganizationsPreviewDeletionQueryOptions(organizationId),
        staleTime: 0,
      })
    } catch (error) {
      actionFeedback.error(
        error,
        t(($) => $.organization.deletion.errorTitle),
      )
      return
    }
    const title = t(($) => $.organization.deletion.action)
    if (standing.liveWorkspaces.length > 0 || standing.blocks.length > 0) {
      modals.open({ title, children: <Refusal standing={standing} /> })
      return
    }
    confirm({
      title,
      typedName: name,
      description: (
        <>
          <Text span display="block">
            {t(($) => $.organization.deletion.warning)}
          </Text>
          {standing.deletedWorkspaces.length === 0 ? null : (
            <Text span display="block">
              {t(($) => $.organization.deletion.erasesWorkspaces, {
                workspaces: names(standing.deletedWorkspaces),
              })}
            </Text>
          )}
        </>
      ),
      confirmLabel: title,
      onConfirm: () => deletion.mutate({ organizationId }),
    })
  }

  return (
    <Stack gap="xs" align="flex-start">
      <Title order={2}>{t(($) => $.settings.danger.title)}</Title>
      <Text size="sm" c="dimmed" variant="description">
        {t(($) => $.organization.deletion.description)}
      </Text>
      <Button variant="default" loading={deletion.isPending} onClick={() => void onDelete()}>
        {t(($) => $.organization.deletion.action)}
      </Button>
    </Stack>
  )
}
