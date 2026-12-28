import { DataList, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { Setting } from '../../components/Setting.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { getSiteOrganizationsGetSuspenseQueryOptions } from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { Route as organizationRoute } from '../../routes/organizations/$organizationId/route.tsx'
import { DeleteOrganization } from './DeleteOrganization.tsx'
import { OrganizationNameForm } from './OrganizationNameForm.tsx'

// The Organization's name, shown as read and edited in a modal.
function GeneralSettings({
  organizationId,
  deletionAvailable,
}: {
  organizationId: string
  deletionAvailable: boolean
}) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(getSiteOrganizationsGetSuspenseQueryOptions(organizationId))

  return (
    <Stack>
      <DataList>
        <Setting
          label={t(($) => $.organization.nameLabel)}
          value={data.name}
          editLabel={t(($) => $.organization.editName)}
          errorTitle={t(($) => $.organization.loadErrorTitle)}
          renderForm={(close) => (
            <OrganizationNameForm organizationId={organizationId} onClose={close} />
          )}
        />
      </DataList>
      {deletionAvailable ? (
        <DeleteOrganization organizationId={organizationId} name={data.name} />
      ) : null}
    </Stack>
  )
}

export function OrganizationGeneralPage() {
  const { t } = useTranslation()
  const { organizationId } = organizationRoute.useParams()
  const { organization } = organizationRoute.useRouteContext()

  return (
    <Stack>
      <PageHeader title={t(($) => $.settings.nav.general)} />
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.organization.loadErrorTitle)}
      >
        <GeneralSettings
          organizationId={organizationId}
          deletionAvailable={organization.deletionAvailable}
        />
      </QueryBoundary>
    </Stack>
  )
}
