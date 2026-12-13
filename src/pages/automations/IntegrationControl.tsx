import { Select } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { useBoundField } from '../../forms/useBoundField.ts'
import { siteIntegrationsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { IntegrationChannel } from '../../generated/site/types.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'

// The picker's value for "no Integration named", which sends through the Channel's default. The
// Step's draft holds null for it.
const DEFAULT_INTEGRATION = 'default'

// IntegrationControl is the picker of the Integration a send step on the Channel sends through:
// the Channel's kept Integrations, or its default (ADR 0081). It is bound to the step's
// `integrationId`, the field of the `AppField` it is rendered in, as the inputs of
// src/forms/fields.tsx are: null picks the Channel's default, and the picker shows the field's
// error (ADR 0203).
export function IntegrationControl({ channel }: { channel: IntegrationChannel }) {
  const { t } = useTranslation()
  const { field, error } = useBoundField<string | null>()
  const { workspaceId } = workspaceRoute.useParams()
  const integrations = useQuery(siteIntegrationsListOptions({ path: { workspaceId } }))

  return (
    <Select
      label={t(($) => $.automations.integrationLabel)}
      data={[
        { value: DEFAULT_INTEGRATION, label: t(($) => $.automations.integrationDefault) },
        ...(integrations.data ?? [])
          .filter((integration) => integration.channel === channel)
          .map((integration) => ({ value: integration.id, label: integration.name })),
      ]}
      allowDeselect={false}
      name={field.name}
      value={field.state.value ?? DEFAULT_INTEGRATION}
      onChange={(picked) => field.handleChange(picked === DEFAULT_INTEGRATION ? null : picked)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}
