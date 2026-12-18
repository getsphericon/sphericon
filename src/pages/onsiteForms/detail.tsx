import { Button, Group, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { siteOnsiteFormsGetOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/onsite-forms/$onsiteFormId/edit.tsx'
import { Route } from '../../routes/workspaces/$workspaceId/onsite-forms/$onsiteFormId/index.tsx'
import { FormLifecycleActions } from './actions.tsx'
import { FormPublication } from './publication.tsx'
import { OnsiteFormReport } from './report.tsx'
import { FormFormat, FormStatus } from './state.tsx'

export function OnsiteFormDetailPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<PageSkeleton />} errorTitle={t(($) => $.onsiteForms.loadError)}>
      <OnsiteFormDetail />
    </QueryBoundary>
  )
}

function OnsiteFormDetail() {
  const { t } = useTranslation()
  const { workspaceId, onsiteFormId } = Route.useParams()
  const { data: form } = useSuspenseQuery(
    siteOnsiteFormsGetOptions({ path: { workspaceId, id: onsiteFormId } }),
  )
  return (
    <Stack>
      <PageHeader title={form.name}>
        <Group justify="flex-end" gap="xs">
          {form.format === 'popup' && !form.archivedAt && form.definition && (
            <Button
              renderRoot={(props) => (
                <Link {...props} to={editRoute.to} params={{ workspaceId, onsiteFormId }} />
              )}
            >
              {t(($) => $.onsiteForms.editDesign)}
            </Button>
          )}
          <FormPublication form={form} workspaceId={workspaceId} />
          <RowActionsMenu>
            <FormLifecycleActions form={form} workspaceId={workspaceId} />
          </RowActionsMenu>
        </Group>
      </PageHeader>
      <Group>
        <Text>
          <FormFormat format={form.format} />
        </Text>
        <FormStatus form={form} />
      </Group>
      <Text>
        {form.liveVersion === null
          ? t(($) => $.onsiteForms.noLiveVersion)
          : t(($) => $.onsiteForms.liveVersion, { version: form.liveVersion })}
      </Text>
      <Text>
        {form.draftVersion === null
          ? t(($) => $.onsiteForms.noDraftVersion)
          : t(($) => $.onsiteForms.draftVersion, { version: form.draftVersion })}
      </Text>
      <Stack component="section" aria-labelledby="onsite-form-report">
        <Title id="onsite-form-report" order={2}>
          {t(($) => $.onsiteForms.reportTitle, { name: form.name })}
        </Title>
        <OnsiteFormReport workspaceId={workspaceId} id={onsiteFormId} />
      </Stack>
    </Stack>
  )
}
