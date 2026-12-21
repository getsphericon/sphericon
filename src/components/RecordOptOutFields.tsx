import { SimpleGrid } from '@mantine/core'
import type { StyleProp } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { withFieldGroup } from '../forms/useAppForm.ts'
import { siteTopicsListQueryPageSizeMax } from '../generated/site-orval/forms.ts'
import type { SiteTopicResource } from '../generated/site-orval/models.ts'
import { useSiteTopicsList } from '../generated/site-orval/site-topics/site-topics.ts'
import { siteAutomationsListOptions } from '../generated/site/@tanstack/react-query.gen.ts'
import type { SiteRuleAction } from '../generated/site/types.gen.ts'
import { ChannelStateChannel, SendingSourceKind } from '../generated/site/types.gen.ts'
import { zSiteAutomationsListQuery } from '../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { maxPageSize } from '../utils/bounds.ts'
import { takesNarrowSource } from '../utils/optOutChannels.ts'

type Named = Pick<SiteTopicResource, 'id' | 'name'>

const everythingOnEmail: Pick<
  SiteRuleAction,
  'optOutChannel' | 'optOutSourceKind' | 'optOutAutomationId' | 'optOutTopicId'
> = {
  optOutChannel: ChannelStateChannel.EMAIL,
  optOutSourceKind: SendingSourceKind.EVERYTHING,
  optOutAutomationId: null,
  optOutTopicId: null,
}

const noProps: {
  // What the form says under the source, in the words of its own page.
  sourceHint: string
  // The columns of the Channel and the source, by the width the form has.
  cols: StyleProp<number>
  // What the form holds for an Automation or a Topic that is not picked.
  blankId: string | null
} = { sourceHint: '', cols: 1, blankId: null }

// The fields of a Record opt-out (ADR 0277), a Rule's Action and an Automation's Step: the Channel
// whose Destination opts out and what the Contact leaves. SMS and Telegram take `everything` alone,
// as the API's unsubscribe does, so only that is offered there; on email an Automation or a Topic
// of the Workspace may be named, archived or not. The list of each source hides the archived rows,
// so the archived ones are read too, marked, while its kind is selected: a saved Action or Step may
// name one.
export const RecordOptOutFields = withFieldGroup({
  defaultValues: everythingOnEmail,
  props: noProps,
  render: function Render({ group, sourceHint, cols, blankId }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const channel = useSelector(group.store, (state) => state.values.optOutChannel)
    const kind = useSelector(group.store, (state) => state.values.optOutSourceKind)
    const automationQuery = (archived: boolean) => ({
      ...siteAutomationsListOptions({
        path: { workspaceId },
        query: { pageSize: maxPageSize(zSiteAutomationsListQuery), archived },
      }),
      enabled: kind === SendingSourceKind.AUTOMATION,
    })
    const automations = useQuery(automationQuery(false))
    const oldAutomations = useQuery(automationQuery(true))
    const topicOptions = { query: { enabled: kind === SendingSourceKind.TOPIC } }
    const topics = useSiteTopicsList(
      workspaceId,
      { pageSize: siteTopicsListQueryPageSizeMax },
      topicOptions,
    )
    const oldTopics = useSiteTopicsList(
      workspaceId,
      { pageSize: siteTopicsListQueryPageSizeMax, archived: true },
      topicOptions,
    )
    // The kept rows, then the archived ones marked.
    const named = (kept: Named[] = [], old: Named[] = []) => [
      ...kept.map(({ id, name }) => ({ value: id, label: name })),
      ...old.map(({ id, name }) => ({
        value: id,
        label: t(($) => $.conditions.archivedSender, { name }),
      })),
    ]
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
      <>
        <SimpleGrid cols={cols}>
          <group.AppField
            name="optOutChannel"
            listeners={{
              // Only email takes a source narrower than everything.
              onChange: ({ value }) => {
                if (!takesNarrowSource[value]) {
                  group.setFieldValue('optOutSourceKind', SendingSourceKind.EVERYTHING)
                  group.setFieldValue('optOutAutomationId', blankId)
                  group.setFieldValue('optOutTopicId', blankId)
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
          </group.AppField>
          <group.AppField name="optOutSourceKind">
            {(field) => (
              <field.SelectField
                label={t(($) => $.rules.recordOptOut.sourceLabel)}
                description={sourceHint}
                allowDeselect={false}
                data={Object.values(SendingSourceKind)
                  .filter(
                    (value) => takesNarrowSource[channel] || value === SendingSourceKind.EVERYTHING,
                  )
                  .map((value) => ({ value, label: sourceNames[value] }))}
              />
            )}
          </group.AppField>
        </SimpleGrid>
        {kind === SendingSourceKind.AUTOMATION ? (
          <group.AppField name="optOutAutomationId">
            {(field) => (
              <field.SelectField
                label={t(($) => $.rules.recordOptOut.automationLabel)}
                searchable
                allowDeselect={false}
                data={named(automations.data?.items, oldAutomations.data?.items)}
              />
            )}
          </group.AppField>
        ) : null}
        {kind === SendingSourceKind.TOPIC ? (
          <group.AppField name="optOutTopicId">
            {(field) => (
              <field.SelectField
                label={t(($) => $.rules.recordOptOut.topicLabel)}
                searchable
                allowDeselect={false}
                data={named(topics.data?.items, oldTopics.data?.items)}
              />
            )}
          </group.AppField>
        ) : null}
      </>
    )
  },
})
