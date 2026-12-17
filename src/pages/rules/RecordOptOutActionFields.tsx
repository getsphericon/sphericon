import { SimpleGrid, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import {
  siteAutomationsListOptions,
  siteTopicsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteTopicResource } from '../../generated/site/types.gen.ts'
import { ChannelStateChannel, SendingSourceKind } from '../../generated/site/types.gen.ts'
import {
  zSiteAutomationsListQuery,
  zSiteTopicsListQuery,
  zSiteUpdateRuleInput,
} from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { maxPageSize } from '../../utils/bounds.ts'
import { takesNarrowSource } from '../../utils/optOutChannels.ts'
import { blankRule } from './ruleValues.ts'

// The Action of the form these fields are for, by its place in the form's Actions.
const firstAction: { index: number } = { index: 0 }

type Named = Pick<SiteTopicResource, 'id' | 'name'>

// The fields of a record_opt_out Action: the Channel whose Destination opts out and what the
// Contact leaves. SMS and Telegram take `everything` alone, as the API's unsubscribe does, so only
// that is offered there; on email an Automation of the Workspace may be named, archived or not. A
// write reads the Automation only for the `automation` kind (ADR 0206). The list of each source
// hides the archived rows, so the archived ones are read too, marked, while its kind is selected: a
// saved Action may name one.
export const RecordOptOutActionFields = withForm({
  defaultValues: blankRule,
  validators: { onDynamic: zSiteUpdateRuleInput, onSubmitAsync: submitRefusals },
  props: firstAction,
  render: function Render({ form, index }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const channel = useSelector(form.store, (state) => state.values.actions[index]?.optOutChannel)
    const kind = useSelector(form.store, (state) => state.values.actions[index]?.optOutSourceKind)
    const automationQuery = (archived: boolean) => ({
      ...siteAutomationsListOptions({
        path: { workspaceId },
        query: { pageSize: maxPageSize(zSiteAutomationsListQuery), archived },
      }),
      enabled: kind === SendingSourceKind.AUTOMATION,
    })
    const topicQuery = (archived: boolean) => ({
      ...siteTopicsListOptions({
        path: { workspaceId },
        query: { pageSize: maxPageSize(zSiteTopicsListQuery), archived },
      }),
      enabled: kind === SendingSourceKind.TOPIC,
    })
    const automations = useQuery(automationQuery(false))
    const oldAutomations = useQuery(automationQuery(true))
    const topics = useQuery(topicQuery(false))
    const oldTopics = useQuery(topicQuery(true))
    // The kept rows, then the archived ones marked, which a saved Action may still name.
    const named = (kept: Named[] = [], old: Named[] = []) => [
      ...kept.map(({ id, name }) => ({ value: id, label: name })),
      ...old.map(({ id, name }) => ({
        value: id,
        label: t(($) => $.conditions.archivedSender, { name }),
      })),
    ]
    const narrowSource = channel !== undefined && takesNarrowSource[channel]
    // One name per value of the contract, so that a value it gains fails the type until it is named.
    const channelNames: Record<ChannelStateChannel, string> = {
      email: t(($) => $.rules.recordOptOut.channels.email),
      sms: t(($) => $.rules.recordOptOut.channels.sms),
      telegram: t(($) => $.rules.recordOptOut.channels.telegram),
    }
    const sourceNames: Record<SendingSourceKind, string> = {
      everything: t(($) => $.rules.recordOptOut.sources.everything),
      broadcasts: t(($) => $.rules.recordOptOut.sources.broadcasts),
      automation: t(($) => $.rules.recordOptOut.sources.automation),
      topic: t(($) => $.rules.recordOptOut.sources.topic),
    }

    return (
      <Stack gap="xs">
        <SimpleGrid cols={{ base: 1, sm: 2 }}>
          <form.AppField
            name={`actions[${index}].optOutChannel`}
            listeners={{
              // Only email takes a source narrower than everything.
              onChange: ({ value }) => {
                if (!takesNarrowSource[value]) {
                  form.setFieldValue(
                    `actions[${index}].optOutSourceKind`,
                    SendingSourceKind.EVERYTHING,
                  )
                  form.setFieldValue(`actions[${index}].optOutAutomationId`, null)
                  form.setFieldValue(`actions[${index}].optOutTopicId`, null)
                }
              },
            }}
          >
            {(field) => (
              <field.SelectField
                label={t(($) => $.rules.recordOptOut.channelLabel)}
                allowDeselect={false}
                data={Object.values(ChannelStateChannel).map((value) => ({
                  value,
                  label: channelNames[value],
                }))}
              />
            )}
          </form.AppField>
          <form.AppField name={`actions[${index}].optOutSourceKind`}>
            {(field) => (
              <field.SelectField
                label={t(($) => $.rules.recordOptOut.sourceLabel)}
                description={t(($) => $.rules.recordOptOut.sourceHint)}
                allowDeselect={false}
                data={Object.values(SendingSourceKind)
                  .filter((value) => narrowSource || value === SendingSourceKind.EVERYTHING)
                  .map((value) => ({ value, label: sourceNames[value] }))}
              />
            )}
          </form.AppField>
        </SimpleGrid>
        {kind === SendingSourceKind.AUTOMATION ? (
          <form.AppField name={`actions[${index}].optOutAutomationId`}>
            {(field) => (
              <field.SelectField
                label={t(($) => $.rules.recordOptOut.automationLabel)}
                searchable
                allowDeselect={false}
                data={named(automations.data?.items, oldAutomations.data?.items)}
              />
            )}
          </form.AppField>
        ) : null}
        {kind === SendingSourceKind.TOPIC ? (
          <form.AppField name={`actions[${index}].optOutTopicId`}>
            {(field) => (
              <field.SelectField
                label={t(($) => $.rules.recordOptOut.topicLabel)}
                searchable
                allowDeselect={false}
                data={named(topics.data?.items, oldTopics.data?.items)}
              />
            )}
          </form.AppField>
        ) : null}
      </Stack>
    )
  },
})
