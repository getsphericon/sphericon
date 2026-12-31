import { Button, Group, Loader, Stack } from '@mantine/core'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate, useSearch } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { CenteredLayout } from '../../components/CenteredLayout.tsx'
import { DeletedWorkspacesMenuSection } from '../../components/DeletedWorkspacesMenuSection.tsx'
import { OrganizationMenuItems } from '../../components/OrganizationMenuItems.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { UserMenu } from '../../components/UserMenu.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteCreateWorkspaceInput as zSiteCreateWorkspaceInput } from '../../generated/site-orval/forms.ts'
import type { SiteCreateWorkspaceInput } from '../../generated/site-orval/models.ts'
import { getSiteNewWorkspaceGetSuspenseQueryOptions } from '../../generated/site-orval/site-user/site-user.ts'
import {
  getSiteWorkspacesListQueryOptions,
  useSiteWorkspacesCreate,
} from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useStillHere } from '../../hooks/useStillHere.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { Route as newWorkspaceRoute } from '../../routes/workspaces/new.tsx'

// The form, once what it asks is known. A name is all it asks (ADR 0043), besides the
// Organization where the User has a say (ADR 0411): a choice among several they own, or the name of
// one of their own. Names go as typed: the server trims them (ADR 0206).
function CreateWorkspaceForm() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const stillHere = useStillHere()
  const workspaces = useQuery(getSiteWorkspacesListQueryOptions())
  const hasWorkspaces = (workspaces.data?.length ?? 0) > 0
  const offer = useSuspenseQuery(getSiteNewWorkspaceGetSuspenseQueryOptions()).data
  const { organization } = useSearch({ from: newWorkspaceRoute.id })
  const chosen = offer.organizations.find(({ id }) => id === organization)?.id
  const defaultValues: SiteCreateWorkspaceInput = {
    name: '',
    ...(chosen === undefined ? {} : { organizationId: chosen }),
    ...(offer.organizationNameRequired ? { organizationName: offer.organizationName } : {}),
  }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zSiteCreateWorkspaceInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const createMutation = useSiteWorkspacesCreate({
    mutation: {
      onSuccess: async (created) => {
        if (stillHere()) {
          await navigate({ to: overviewRoute.to, params: { workspaceId: created.id } })
        }
      },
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
    <SaveForm form={form} pending={createMutation.isPending}>
      <Stack>
        {offer.organizationNameRequired ? (
          <form.AppField name="organizationName">
            {(field) => (
              <field.TextField
                label={t(($) => $.createWorkspace.organizationNameLabel)}
                description={t(($) => $.createWorkspace.organizationNameDescription)}
                withAsterisk
              />
            )}
          </form.AppField>
        ) : null}
        {offer.organizations.length > 1 ? (
          <form.AppField name="organizationId">
            {(field) => (
              <field.SelectField
                label={t(($) => $.createWorkspace.organizationLabel)}
                data={offer.organizations.map(({ id, name }) => ({ value: id, label: name }))}
                allowDeselect={false}
                withAsterisk
              />
            )}
          </form.AppField>
        ) : null}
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
  )
}

// CreateWorkspacePage is the one create flow: reached from the workspace switcher and the page of
// an Organization's Workspaces, and the page a User with no Workspace lands on.
export function CreateWorkspacePage() {
  const { t } = useTranslation()

  return (
    <CenteredLayout maw={420}>
      <UserMenu>
        <DeletedWorkspacesMenuSection />
        <OrganizationMenuItems />
      </UserMenu>
      <PageHeader title={t(($) => $.createWorkspace.title)} />
      <QueryBoundary fallback={<Loader />} errorTitle={t(($) => $.createWorkspace.errorTitle)}>
        <CreateWorkspaceForm />
      </QueryBoundary>
    </CenteredLayout>
  )
}
