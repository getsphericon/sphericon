import { Stack } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { EditorSenderSetup } from '../../components/sending-setup/EditorSenderSetup.tsx'
import { editorSendersOptions } from '../../components/sending-setup/senderSetup.ts'
import { SelectOfField } from '../../forms/fields.tsx'
import { useBoundField } from '../../forms/useBoundField.ts'
import type { IntegrationChannel } from '../../generated/site-orval/models.ts'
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
  const { field } = useBoundField<string | null>()
  const { workspaceId } = workspaceRoute.useParams()
  const integrations = useQuery(editorSendersOptions(workspaceId))
  const senders = (integrations.data ?? []).filter((integration) => integration.channel === channel)
  const integrationId = field.state.value
  const sender = senders.find((integration) =>
    integrationId === null ? integration.isDefault : integration.id === integrationId,
  )

  return (
    <Stack gap="xs">
      <SelectOfField<string | null>
        label={t(($) => $.automations.integrationLabel)}
        data={[
          { value: DEFAULT_INTEGRATION, label: t(($) => $.automations.integrationDefault) },
          ...senders.map((integration) => ({ value: integration.id, label: integration.name })),
        ]}
        allowDeselect={false}
        toOption={(value) => value ?? DEFAULT_INTEGRATION}
        fromOption={(picked) => (picked === DEFAULT_INTEGRATION ? null : picked)}
      />
      <EditorSenderSetup channel={channel} sender={sender} />
    </Stack>
  )
}
