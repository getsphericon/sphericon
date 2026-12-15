import type { AnyFormApi, StandardSchemaV1 } from '@tanstack/react-form'
import { createContext, createRef, useContext, useEffect } from 'react'
import type { RefObject } from 'react'
import { useTranslation } from 'react-i18next'

import { placeFieldErrors } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { useNotify } from '../../hooks/useNotify.ts'

// The node whose panel is open, as its form sees it (AutomationBuilder.tsx provides it): whether
// the node shows its error, what marks the node touched, and the slot of the panel form's submit. A
// node shows its error once its form changed or a Save was tried, so only a change of the form
// touches it: switching what the node is (a Trigger's kind, a Wait until's form) is no change of a
// field. The editor's Save submits the open form through `validatorRef`, as TanStack Form submits
// (every field touched and checked, ADR 0205): the form lives in the panel and the Save button in
// the editor's bar. `refusals` are the messages the last refused Save gave about the fields of the
// node's form, by the form's field names, which the form takes as the errors of its submit. The Save itself decides on every node's draft (nodeErrors.ts), the open one's
// among them.
export const PanelNode = createContext<{
  shown: boolean
  refusals: Record<string, string[]>
  touch: () => void
  validatorRef: RefObject<(() => void) | null>
}>({
  shown: false,
  refusals: {},
  touch: () => undefined,
  validatorRef: createRef(),
})

// useRefusedFields is the submit validator of a node's form: it answers the node's refusal as the
// form's errors, each under the field it names or the nearest one above it, and says what no field
// holds in a toast, as any refused write does (placeRefusals). The library holds them until the
// field changes or the form is submitted again, and nothing is refused then (the node's refusal is
// dropped once the node is edited, AutomationBuilder.tsx). It also says whether a node's form is
// opened as submitted: the node shows its error, or holds a refusal.
function useRefusedFields() {
  const { t } = useTranslation()
  const notify = useNotify()
  const { shown, refusals } = useContext(PanelNode)
  const refused = Object.keys(refusals).length > 0
  return {
    submitted: shown || refused,
    onSubmitAsync: async ({ formApi }: { formApi: AnyFormApi }): Promise<Refused> => {
      if (!refused) {
        return undefined
      }
      const { fields, unplaced } = placeFieldErrors(formApi, refusals)
      const left: Record<string, string[]> = unplaced ?? {}
      for (const [message] of Object.values(left)) {
        notify({
          outcome: 'error',
          title: t(($) => $.alerts.automationSaveErrorTitle),
          message: message ?? '',
        })
      }
      return await Promise.resolve({ form: 'refused', fields })
    },
  }
}

// usePanelForm is the form of a node's panel (ADR 0205), with the console's one validation timing
// (useAppForm): its schema runs on submit and then on each change. Each change
// (TanStack Form's own listener) touches the node and goes back to the flow as the form's values,
// the draft the canvas draws and a Save sends. The editor's Save submits it through PanelNode's
// `validatorRef` while it is open.
//
// A node that already shows its error, or holds a refusal, opens its panel as a submitted form, so
// each field says what the node does. This is ours, because the form unmounts with its panel and the library keeps no
// state of a closed one.
export function usePanelForm<TDraft>({
  draft,
  schema,
  onEdit,
}: {
  draft: TDraft
  schema: StandardSchemaV1<TDraft, unknown>
  onEdit: (draft: TDraft) => void
}) {
  const { touch, validatorRef } = useContext(PanelNode)
  const { submitted, onSubmitAsync } = useRefusedFields()
  const form = useAppForm({
    defaultValues: draft,
    validators: { onDynamic: schema, onSubmitAsync },
    listeners: {
      onMount: ({ formApi }) => {
        if (submitted) {
          void submitForm(formApi)
        }
      },
      onChange: ({ formApi }) => {
        touch()
        onEdit(formApi.state.values)
      },
    },
  })
  useEffect(() => {
    validatorRef.current = () => {
      void submitForm(form)
    }
    return () => {
      validatorRef.current = null
    }
  }, [form, validatorRef])
  return form
}

// useSendStepForm is the form of a send Step's panel (email, Telegram, SMS): its message is the
// content fields a Broadcast's form shows too, and its Integration the picker's. It has no rule of
// its own to check, since the server checks the message, so it validates nothing itself; a refusal
// of its fields shows at their inputs (ADR 0203). Each change goes back to the flow as the step's
// draft (TanStack Form's own listener), the draft the canvas draws and a Save sends.
export function useSendStepForm<TDraft>(draft: TDraft, onEdit: (draft: TDraft) => void) {
  const { submitted, onSubmitAsync } = useRefusedFields()
  return useAppForm({
    defaultValues: draft,
    validators: { onSubmitAsync },
    listeners: {
      onMount: ({ formApi }) => {
        if (submitted) {
          void submitForm(formApi)
        }
      },
      onChange: ({ formApi }) => onEdit(formApi.state.values),
    },
  })
}
