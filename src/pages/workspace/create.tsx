import { Button, Group, Stack } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { CenteredLayout } from '../../components/CenteredLayout.tsx'
import { DeletedWorkspacesMenuSection } from '../../components/DeletedWorkspacesMenuSection.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { UserMenu } from '../../components/UserMenu.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteCreateWorkspaceInput as zSiteCreateWorkspaceInput } from '../../generated/site-orval/forms.ts'
import type { SiteCreateWorkspaceInput } from '../../generated/site-orval/models.ts'
import {
  getSiteWorkspacesListQueryOptions,
  useSiteWorkspacesCreate,
} from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'

// CreateWorkspacePage is the one create flow: reached from the workspace switcher, and the
// page a User with no Workspace lands on. A name is all it asks (ADR 0043), sent as typed: the
// server trims it (ADR 0206).
export function CreateWorkspacePage() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const workspaces = useQuery(getSiteWorkspacesListQueryOptions())
  const hasWorkspaces = (workspaces.data?.length ?? 0) > 0
  const form = useAppForm({
    defaultValues: { name: '' },
    validators: {
      onDynamic: zSiteCreateWorkspaceInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const createMutation = useSiteWorkspacesCreate({
    mutation: {
      onSuccess: async (created) =>
        navigate({ to: overviewRoute.to, params: { workspaceId: created.id } }),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.createWorkspace.errorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SiteCreateWorkspaceInput) {
    await createMutation.mutateAsync({ data: body })
  }

  return (
    <CenteredLayout maw={420}>
      <UserMenu>
        <DeletedWorkspacesMenuSection />
      </UserMenu>
      <PageHeader title={t(($) => $.createWorkspace.title)} />
      <SaveForm form={form} pending={createMutation.isPending}>
        <Stack>
          <form.AppField name="name">
            {(field) => (
              <field.TextField
                label={t(($) => $.createWorkspace.nameLabel)}
                description={t(($) => $.createWorkspace.nameDescription)}
                withAsterisk
                data-autofocus
              />
            )}
          </form.AppField>
          <Group justify="flex-end">
            {hasWorkspaces ? (
              <ButtonLink variant="default" to={indexRoute.to}>
                {t(($) => $.actions.cancel)}
              </ButtonLink>
            ) : null}
            <Button type="submit" loading={createMutation.isPending}>
              {t(($) => $.createWorkspace.submit)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
    </CenteredLayout>
  )
}
