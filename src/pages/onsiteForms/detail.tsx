import { DataList, Stack, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { ResourceActionsMenu } from '../../components/ResourceActionsMenu.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { getSiteOnsiteFormsGetSuspenseQueryOptions } from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { Route as formsRoute } from '../../routes/workspaces/$workspaceId/onsite-forms.tsx'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/edit.tsx'
import { Route } from '../../routes/workspaces/$workspaceId/onsite-forms_/$onsiteFormId/index.tsx'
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
    getSiteOnsiteFormsGetSuspenseQueryOptions(workspaceId, onsiteFormId),
  )
  return (
    <Stack>
      <PageHeader
        title={form.name}
        rightSection={<FormStatus form={form} />}
        description="onsiteForms"
        trail={
          <AnchorLink to={formsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.onsiteForms)}
          </AnchorLink>
        }
      >
        <FormPublication form={form} workspaceId={workspaceId}>
          {form.archivedAt ? (
            <ResourceActionsMenu label={t(($) => $.onsiteForms.actions)}>
              <FormLifecycleActions form={form} workspaceId={workspaceId} />
            </ResourceActionsMenu>
          ) : (
            <>
              {form.format === 'popup' && form.definition && (
                <EditLink target={{ to: editRoute.to, params: { workspaceId, onsiteFormId } }} />
              )}
              <ResourceActionsChevron label={t(($) => $.onsiteForms.actions)}>
                <FormLifecycleActions form={form} workspaceId={workspaceId} />
              </ResourceActionsChevron>
            </>
          )}
        </FormPublication>
      </PageHeader>
      <DataList>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.onsiteForms.format)}</DataList.ItemLabel>
          <DataList.ItemValue>
            <FormFormat format={form.format} />
          </DataList.ItemValue>
        </DataList.Item>
      </DataList>
      <Stack component="section" aria-labelledby="onsite-form-report">
        <Title id="onsite-form-report" order={2}>
          {t(($) => $.onsiteForms.reportTitle, { name: form.name })}
        </Title>
        <OnsiteFormReport workspaceId={workspaceId} id={onsiteFormId} />
      </Stack>
    </Stack>
  )
}
