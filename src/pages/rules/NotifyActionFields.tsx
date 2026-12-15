import { Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { MergeTagMenu } from '../../components/MergeTagMenu.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import { siteMembershipsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteUpdateRuleInput } from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { automationTags, CONTACT_TAGS, insertTag } from '../../utils/mergeTags.ts'
import { blankRule } from './ruleValues.ts'

// What a Rule's text binds beyond the Contact's fields: the Event it fired on.
const eventBound = automationTags([], [])

// The Action of the form these fields are for, by its place in the form's Actions.
const firstAction: { index: number } = { index: 0 }

// The fields of a notify Action: the Members it tells and the text it adds to the Notice. The
// text binds the Contact's fields and the Event (`event`), so the merge tags of both are offered.
// A Member who left the Workspace is no longer in the list; the Action still names them, and shows
// them as such until it is saved without them.
export const NotifyActionFields = withForm({
  defaultValues: blankRule,
  validators: { onDynamic: zSiteUpdateRuleInput, onSubmitAsync: submitRefusals },
  props: firstAction,
  render: function Render({ form, index }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const members = useQuery(siteMembershipsListOptions({ path: { workspaceId } }))
    const chosen = useSelector(form.store, (state) => state.values.actions[index]?.membershipIds)
    const text = useSelector(form.store, (state) => state.values.actions[index]?.text)

    const current = (members.data ?? []).map((member) => ({
      value: member.id,
      label: `${member.name} (${member.email})`,
    }))
    // Left only once the list is read: until then every Member would read as departed.
    const departed = members.isSuccess
      ? (chosen ?? [])
          .filter((id) => !current.some((option) => option.value === id))
          .map((id) => ({ value: id, label: t(($) => $.rules.notify.departed) }))
      : []

    return (
      <Stack gap="xs">
        <form.AppField name={`actions[${index}].membershipIds`}>
          {(field) => (
            <field.MultiSelectField
              label={t(($) => $.rules.notify.membersLabel)}
              description={t(($) => $.rules.notify.membersHint)}
              searchable
              data={[...current, ...departed]}
            />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <MergeTagMenu
            tags={[...CONTACT_TAGS, ...eventBound.tags]}
            sources={eventBound.sources}
            size="compact-sm"
            onInsert={(tag) =>
              form.setFieldValue(`actions[${index}].text`, insertTag(text ?? '', null, tag))
            }
          />
        </Group>
        <form.AppField name={`actions[${index}].text`}>
          {(field) => (
            <field.TextareaField
              label={t(($) => $.rules.notify.textLabel)}
              description={t(($) => $.rules.notify.textHint)}
              autosize
              minRows={3}
            />
          )}
        </form.AppField>
      </Stack>
    )
  },
})
