import { Button, Group, Loader, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { CenteredLayout } from '../../components/CenteredLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { UserMenu } from '../../components/UserMenu.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteNameOrganizationInput as zSiteNameOrganizationInput } from '../../generated/site-orval/forms.ts'
import type { SiteNameOrganizationInput } from '../../generated/site-orval/models.ts'
import {
  getSiteFirstOrganizationGetSuspenseQueryOptions,
  useSiteFirstOrganizationCreate,
} from '../../generated/site-orval/site-user/site-user.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { hasErrorStatus } from '../../utils/apiErrors.ts'

function NameForm() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const suggestion = useSuspenseQuery(getSiteFirstOrganizationGetSuspenseQueryOptions()).data.name
  const form = useAppForm({
    defaultValues: { name: suggestion },
    validators: {
      onDynamic: zSiteNameOrganizationInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const createMutation = useSiteFirstOrganizationCreate({
    mutation: {
      onSuccess: async (created) =>
        navigate({
          to: overviewRoute.to,
          params: { workspaceId: created.workspaceId },
          replace: true,
        }),
      onError: async (error) => {
        // The Organization has a name by now: the root's guard says where the User goes.
        if (hasErrorStatus(error, [409])) {
          await navigate({ to: indexRoute.to, replace: true })
          return
        }
        actionFeedback.error(
          error,
          t(($) => $.nameOrganization.errorTitle),
          form,
        )
      },
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SiteNameOrganizationInput) {
    await createMutation.mutateAsync({ data: body })
  }

  return (
    <SaveForm form={form} pending={createMutation.isPending}>
      <Stack>
        <form.AppField name="name">
          {(field) => (
            <field.TextField
              label={t(($) => $.nameOrganization.nameLabel)}
              description={t(($) => $.nameOrganization.nameDescription)}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button type="submit" loading={createMutation.isPending}>
            {t(($) => $.nameOrganization.submit)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}

// The one screen after the address is verified (ADR 0411): it asks for the Organization's name,
// and the server makes the first Workspace with it. The name goes as typed (ADR 0206).
export function NameOrganizationPage() {
  const { t } = useTranslation()

  return (
    <CenteredLayout maw={420}>
      <UserMenu />
      <PageHeader title={t(($) => $.nameOrganization.title)} />
      <Text c="dimmed">{t(($) => $.nameOrganization.body)}</Text>
      <QueryBoundary fallback={<Loader />} errorTitle={t(($) => $.nameOrganization.errorTitle)}>
        <NameForm />
      </QueryBoundary>
    </CenteredLayout>
  )
}
