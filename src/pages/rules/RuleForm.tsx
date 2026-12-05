import { ActionIcon, Button, Group, Input, Stack } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { emptyGroup } from '../../components/conditions/condition.ts'
import type { AnyCondition } from '../../components/conditions/condition.ts'
import { ConditionBuilder } from '../../components/conditions/ConditionBuilder.tsx'
import { EventActionOption } from '../../components/EventActionName.tsx'
import { withForm } from '../../forms/useAppForm.ts'
import {
  siteAutomationsListOptions,
  siteEventsActionsOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteAutomationsListQuery } from '../../generated/site/zod.gen.ts'
import { useEventActionFilter } from '../../hooks/useEventActionLabel.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { maxPageSize } from '../../utils/bounds.ts'
import { ruleActionKinds, takesAutomation, takesCall, takesTag } from './actions.ts'
import { HttpActionFields } from './HttpActionFields.tsx'
import { blankRule, newAction, ruleUpdate } from './ruleValues.ts'

// The Condition the builder starts from: the read Rule's, or a new Rule's empty group. The builder
// keeps its own state from then on (ConditionBuilder), so a page that replaces the form's Condition
// (a Revert) mounts these fields again.
const startsEmpty: { startCondition: AnyCondition } = { startCondition: emptyGroup }

// The fields of a Rule, which its create page and its edit page both render in a form of their
// own: its name, its Trigger events, its Condition and its Actions. Each Action holds the fields of
// every kind and shows those of its own; Save sends them all, and the server reads its kind's
// (ADR 0206).
export const RuleFields = withForm({
  defaultValues: blankRule,
  validators: { onChange: ruleUpdate },
  props: startsEmpty,
  render: function Render({ form, startCondition }) {
    const { t } = useTranslation()
    const actionFilter = useEventActionFilter()
    const { workspaceId } = workspaceRoute.useParams()
    const types = useSelector(form.store, (state) => state.values.actions.map(({ type }) => type))

    const knownEvents = useQuery(siteEventsActionsOptions({ path: { workspaceId } }))
    // The automations an enroll action can pick from; read only once an action needs them.
    const automationsQuery = useQuery({
      ...siteAutomationsListOptions({
        path: { workspaceId },
        query: { pageSize: maxPageSize(zSiteAutomationsListQuery) },
      }),
      enabled: types.some(takesAutomation),
    })
    const automationOptions = (automationsQuery.data?.items ?? []).map((automation) => ({
      value: automation.id,
      label: automation.name,
    }))

    return (
      <Stack>
        <form.AppField name="name">
          {(field) => <field.TextField label={t(($) => $.rules.nameLabel)} withAsterisk />}
        </form.AppField>
        <form.AppField name="triggerEvents">
          {(field) => (
            <field.TagsField
              label={t(($) => $.rules.triggerEventsLabel)}
              description={t(($) => $.rules.triggerEventsHint)}
              placeholder={t(($) => $.rules.triggerEventsPlaceholder)}
              withAsterisk
              data={knownEvents.data?.actions ?? []}
              renderOption={({ option }) => <EventActionOption action={option.value} />}
              filter={actionFilter}
            />
          )}
        </form.AppField>
        <Input.Wrapper
          label={t(($) => $.rules.conditionLabel)}
          description={t(($) => $.rules.conditionHint)}
        >
          <form.Field name="condition">
            {(field) => (
              <ConditionBuilder
                workspaceId={workspaceId}
                label={t(($) => $.rules.conditionLabel)}
                place="rule"
                initialValue={startCondition}
                onChange={(next) => field.handleChange(next)}
              />
            )}
          </form.Field>
        </Input.Wrapper>
        <Input.Wrapper
          label={t(($) => $.rules.actionsLabel)}
          description={t(($) => $.rules.actionsHint)}
        >
          <form.Field name="actions" mode="array">
            {(actions) => (
              <Stack gap="xs" mt="xs">
                {actions.state.value.map(({ type }, index) => (
                  // oxlint-disable-next-line react/no-array-index-key -- an Action's fields are named by its place in the form (`actions[0].tag`), as the library's array fields are
                  <Stack key={index} gap="xs">
                    <Group align="flex-end" wrap="nowrap">
                      <form.AppField name={`actions[${index}].type`}>
                        {(field) => (
                          <field.SelectField
                            label={t(($) => $.rules.actionTypeLabel)}
                            allowDeselect={false}
                            data={ruleActionKinds.map((kind) => ({
                              value: kind,
                              label: t(($) => $.rules.actionType[kind]),
                            }))}
                          />
                        )}
                      </form.AppField>
                      {takesTag(type) ? (
                        <form.AppField name={`actions[${index}].tag`}>
                          {(field) => <field.TextField label={t(($) => $.rules.actionTagLabel)} />}
                        </form.AppField>
                      ) : null}
                      {takesAutomation(type) ? (
                        <form.AppField name={`actions[${index}].automationId`}>
                          {(field) => (
                            <field.SelectField
                              label={t(($) => $.rules.actionAutomationLabel)}
                              searchable
                              allowDeselect={false}
                              data={automationOptions}
                            />
                          )}
                        </form.AppField>
                      ) : null}
                      <ActionIcon
                        variant="subtle"
                        color="red"
                        aria-label={t(($) => $.rules.actionRemove)}
                        onClick={() => actions.removeValue(index)}
                      >
                        <IconTrash size={16} />
                      </ActionIcon>
                    </Group>
                    {takesCall(type) ? <HttpActionFields form={form} index={index} /> : null}
                  </Stack>
                ))}
                <Group>
                  <Button
                    variant="light"
                    size="compact-sm"
                    onClick={() => actions.pushValue(newAction())}
                  >
                    {t(($) => $.rules.addAction)}
                  </Button>
                </Group>
              </Stack>
            )}
          </form.Field>
        </Input.Wrapper>
      </Stack>
    )
  },
})
