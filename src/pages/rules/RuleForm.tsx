import { ActionIcon, Button, Fieldset, Group, Input, SimpleGrid, Stack } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ConditionField } from '../../components/conditions/ConditionField.tsx'
import { EventActionOption } from '../../components/EventActionName.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import {
  siteAutomationsListOptions,
  siteEventsActionsOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { RuleActionType } from '../../generated/site/types.gen.ts'
import { zSiteAutomationsListQuery, zSiteUpdateRuleInput } from '../../generated/site/zod.gen.ts'
import {
  codeGroups,
  useEventActionFilter,
  useEventActionGroups,
} from '../../hooks/useEventActionLabel.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { maxPageSize } from '../../utils/bounds.ts'
import { ruleActionKinds, takesAutomation } from './actions.ts'
import { HttpActionFields } from './HttpActionFields.tsx'
import { NotifyActionFields } from './NotifyActionFields.tsx'
import { RecordOptOutActionFields } from './RecordOptOutActionFields.tsx'
import { blankRule, newAction } from './ruleValues.ts'
import { SetFieldActionFields } from './SetFieldActionFields.tsx'

// The fields of one Action: those beside its type picker and those under it.
interface ActionFields {
  beside: ReactNode
  below: ReactNode
}

// The fields of a Rule, which its create page and its edit page both render in a form of their
// own: its name, its Trigger events, its Condition and its Actions. Each Action holds the fields of
// every kind and shows those of its own; Save sends them all, and the server reads its kind's
// (ADR 0206).
export const RuleFields = withForm({
  defaultValues: blankRule,
  validators: { onDynamic: zSiteUpdateRuleInput, onSubmitAsync: submitRefusals },
  render: function Render({ form }) {
    const { t } = useTranslation()
    const actionFilter = useEventActionFilter()
    const eventGroups = useEventActionGroups()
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
    // An Automation whose live version a date starts cannot be enrolled into (ADR 0126). One an
    // Action already names stays, so that the field shows what the server refuses.
    const automationOptions = (picked: string | null | undefined) =>
      (automationsQuery.data?.items ?? [])
        .filter(({ id, live }) => id === picked || live?.trigger.kind !== 'date')
        .map(({ id, name }) => ({ value: id, label: name }))

    // The fields each kind of Action shows, beside its type or under it: an exhaustive table, so a
    // new kind of the contract's enum is refused here until it has its fields.
    const tagField = (index: number) => (
      <form.AppField name={`actions[${index}].tag`}>
        {(field) => <field.TextField label={t(($) => $.rules.actionTagLabel)} />}
      </form.AppField>
    )
    const actionFields: Record<RuleActionType, (index: number) => ActionFields> = {
      [RuleActionType.APPLY_TAG]: (index) => ({ beside: tagField(index), below: null }),
      [RuleActionType.REMOVE_TAG]: (index) => ({ beside: tagField(index), below: null }),
      [RuleActionType.ENROLL]: (index) => ({
        beside: (
          <form.AppField name={`actions[${index}].automationId`}>
            {(field) => (
              <field.SelectField
                label={t(($) => $.rules.actionAutomationLabel)}
                searchable
                allowDeselect={false}
                data={automationOptions(field.state.value)}
              />
            )}
          </form.AppField>
        ),
        below: null,
      }),
      [RuleActionType.HTTP]: (index) => ({
        beside: null,
        below: <HttpActionFields form={form} index={index} />,
      }),
      [RuleActionType.NOTIFY]: (index) => ({
        beside: null,
        below: <NotifyActionFields form={form} index={index} />,
      }),
      [RuleActionType.RECORD_OPT_OUT]: (index) => ({
        beside: null,
        below: <RecordOptOutActionFields form={form} index={index} />,
      }),
      [RuleActionType.SET_FIELD]: (index) => ({
        beside: null,
        below: <SetFieldActionFields form={form} index={index} />,
      }),
    }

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
              data={codeGroups(eventGroups(knownEvents.data?.actions ?? []))}
              renderOption={({ option }) => <EventActionOption action={option.value} />}
              filter={actionFilter}
            />
          )}
        </form.AppField>
        <Input.Wrapper
          withBlockChildren
          label={t(($) => $.rules.conditionLabel)}
          description={t(($) => $.rules.conditionHint)}
        >
          <form.AppField name="condition">
            {() => (
              <ConditionField
                workspaceId={workspaceId}
                label={t(($) => $.rules.conditionLabel)}
                place="rule"
              />
            )}
          </form.AppField>
        </Input.Wrapper>
        <Input.Wrapper
          withBlockChildren
          label={t(($) => $.rules.actionsLabel)}
          description={t(($) => $.rules.actionsHint)}
          // The hint is about the whole list, so it stands under the label, over the Actions and
          // their Add, as Mantine places a description by default; the theme's order puts it under
          // an input, which here is the end of the list.
          inputWrapperOrder={['label', 'description', 'input', 'error']}
        >
          <form.AppField name="actions" mode="array">
            {(actions) => (
              <Stack gap="xs">
                {actions.state.value.map(({ type }, index) => (
                  // Each Action is a fieldset named by its place, the number a refusal of it
                  // speaks of; its Remove is in that name, since it removes the whole Action.
                  // The key has to be the index: a shared field group (HttpHeaderFields and its kin)
                  // takes the names of its fields once, when it mounts.
                  <Fieldset
                    // oxlint-disable-next-line react/no-array-index-key -- an Action's fields are named by its place in the form (`actions[0].tag`), as the library's array fields are
                    key={index}
                    m={0}
                    legend={
                      <Group gap="xs" wrap="nowrap">
                        {t(($) => $.rules.actionNumbered, { number: index + 1 })}
                        <ActionIcon
                          variant="subtle"
                          size="sm"
                          aria-label={t(($) => $.rules.actionRemove)}
                          onClick={() => actions.removeValue(index)}
                        >
                          <IconTrash size={16} />
                        </ActionIcon>
                      </Group>
                    }
                  >
                    <Stack gap="xs">
                      <SimpleGrid cols={{ base: 1, sm: 2 }}>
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
                        {actionFields[type](index).beside}
                      </SimpleGrid>
                      {actionFields[type](index).below}
                    </Stack>
                  </Fieldset>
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
                <actions.ErrorText />
              </Stack>
            )}
          </form.AppField>
        </Input.Wrapper>
      </Stack>
    )
  },
})
