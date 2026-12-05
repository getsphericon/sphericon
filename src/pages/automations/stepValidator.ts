import type { StandardSchemaV1 } from '@tanstack/react-form'
import { createContext, useContext, useEffect } from 'react'
import type { RefObject } from 'react'

import { useAppForm } from '../../forms/useAppForm.ts'

// The open panel's form as the editor's Save shows its errors: submitted, as TanStack Form submits
// (every field touched and checked, ADR 0205). The Save itself decides on every node's draft
// (nodeErrors.ts), the open one's among them. The form lives in the panel and the Save button in
// the editor's bar, so a ref joins the two.
export type StepValidator = RefObject<(() => void) | null>

// The node whose panel is open, as its form sees it (StepPanel.tsx provides it): whether the node
// shows its error, and what marks the node touched. A node shows its error once its form changed
// or a Save was tried (AutomationBuilder.tsx), so only a change of the form touches it: switching
// what the node is (a Trigger's kind, a Wait until's form) is no change of a field.
export const PanelNode = createContext<{ shown: boolean; touch: () => void }>({
  shown: false,
  touch: () => undefined,
})

// usePanelForm is the form of a node's panel (ADR 0205), with the library's validation timing: its
// schema runs on every change, and a field shows its error once touched or submitted. Each change
// (TanStack Form's own listener) touches the node and goes back to the flow as the form's values,
// the draft the canvas draws and a Save sends. The editor's Save submits it through validatorRef
// while it is open.
//
// A node that already shows its error opens its panel as a submitted form, so each field says what
// the node does. This is ours, because the form unmounts with its panel and the library keeps no
// state of a closed one.
export function usePanelForm<TDraft>({
  draft,
  schema,
  onEdit,
  validatorRef,
}: {
  draft: TDraft
  schema: StandardSchemaV1<TDraft, unknown>
  onEdit: (draft: TDraft) => void
  validatorRef: StepValidator
}) {
  const node = useContext(PanelNode)
  const form = useAppForm({
    defaultValues: draft,
    validators: { onChange: schema },
    listeners: {
      onMount: ({ formApi }) => {
        if (node.shown) {
          void formApi.handleSubmit()
        }
      },
      onChange: ({ formApi }) => {
        node.touch()
        onEdit(formApi.state.values)
      },
    },
  })
  useEffect(() => {
    validatorRef.current = () => {
      void form.handleSubmit()
    }
    return () => {
      validatorRef.current = null
    }
  }, [form, validatorRef])
  return form
}
