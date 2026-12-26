import { Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { FormActions } from '../../forms/FormActions.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteTurnOnAdAudienceInput } from '../../generated/site-orval/forms.ts'
import type {
  SiteAdAudienceConnection,
  SiteAdAudienceResource,
} from '../../generated/site-orval/models.ts'
import {
  useSiteAdAudiencesTakeVersion,
  useSiteAdAudiencesTurnOn,
} from '../../generated/site-orval/site-ad-audiences/site-ad-audiences.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

interface Segment {
  workspaceId: string
  segmentId: string
  // The number of the Segment's latest version, whose people the statement is about.
  version: number
}

// What happens to the people of the Segment, and the statement a Member makes for them (ADR 0402).
// It turns an Ad audience on in one of `connections`, or, with `audience`, moves that one to the
// latest version.
export function AdAudienceStatementForm({
  segment,
  connections,
  audience,
  onDone,
}: {
  segment: Segment
  connections: SiteAdAudienceConnection[]
  audience?: SiteAdAudienceResource | undefined
  onDone: () => void
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const feedback = useMutationFeedback()
  const { workspaceId, segmentId, version } = segment
  const [only] = connections.length === 1 ? connections : []
  const form = useAppForm({
    defaultValues: {
      connectionId: audience?.connectionId ?? only?.connectionId ?? '',
      segmentVersion: version,
      statementAccepted: false,
    },
    validators: {
      onDynamic: SiteTurnOnAdAudienceInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const failed = (error: unknown) =>
    feedback.error(
      error,
      t(($) => $.adAudiences.saveError),
      form,
    )
  const turnOn = useSiteAdAudiencesTurnOn({ mutation: { onError: failed } })
  const takeVersion = useSiteAdAudiencesTakeVersion({ mutation: { onError: failed } })
  async function save(value: {
    connectionId: string
    segmentVersion: number
    statementAccepted: boolean
  }) {
    const { connectionId, ...statement } = value
    const done = { onSuccess: onDone }
    await (audience
      ? takeVersion.mutateAsync(
          { workspaceId, segmentId, adAudienceId: audience.id, data: statement },
          done,
        )
      : turnOn.mutateAsync({ workspaceId, segmentId, data: { connectionId, ...statement } }, done))
  }
  const connectionId = useSelector(form.store, (state) => state.values.connectionId)
  const chosen = connections.find((connection) => connection.connectionId === connectionId)
  // Before one is chosen the statement names no platform.
  const provider = audience?.providerName ?? chosen?.providerName
  const minimum = audience?.minimumMembers ?? chosen?.minimumMembers ?? 0
  const pending = turnOn.isPending || takeVersion.isPending
  return (
    <>
      <SaveForm form={form} pending={pending}>
        <Stack>
          {!audience && (
            <form.AppField
              name="connectionId"
              // The statement names the platform: another Connection asks for it again.
              listeners={{ onChange: () => form.setFieldValue('statementAccepted', false) }}
            >
              {(field) => (
                <field.SelectField
                  required
                  data-autofocus
                  allowDeselect={false}
                  label={t(($) => $.adAudiences.connection)}
                  data={connections.map((connection) => ({
                    value: connection.connectionId,
                    label: `${connection.providerName}: ${connection.name}`,
                  }))}
                />
              )}
            </form.AppField>
          )}
          <Text>
            {provider
              ? t(($) => $.adAudiences.whatIsSent, { provider })
              : t(($) => $.adAudiences.whatIsSentUnchosen)}
          </Text>
          {provider && minimum > 0 && (
            <Text>
              {t(($) => $.adAudiences.minimum, {
                provider,
                count: minimum,
                formatted: formatNumber(minimum),
              })}
            </Text>
          )}
          <form.AppField name="statementAccepted">
            {(field) => (
              <field.CheckboxField
                required
                label={
                  provider
                    ? t(($) => $.adAudiences.statement, { provider })
                    : t(($) => $.adAudiences.statementUnchosen)
                }
              />
            )}
          </form.AppField>
          <FormActions
            onCancel={onDone}
            loading={pending}
            submitLabel={
              audience
                ? t(($) => $.adAudiences.takeVersion, { version })
                : t(($) => $.adAudiences.turnOn)
            }
          />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </>
  )
}
