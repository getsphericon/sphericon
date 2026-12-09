import { revalidateLogic } from '@tanstack/react-form'
import type { StandardSchemaV1 } from '@tanstack/react-form'
import { createContext, createRef, useContext, useEffect } from 'react'
import type { RefObject } from 'react'

import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'

// The node whose panel is open, as its form sees it (AutomationBuilder.tsx provides it): whether
// the node shows its error, what marks the node touched, and the slot of the panel form's submit. A
// node shows its error once its form changed or a Save was tried, so only a change of the form
// touches it: switching what the node is (a Trigger's kind, a Wait until's form) is no change of a
// field. The editor's Save submits the open form through `validatorRef`, as TanStack Form submits
// (every field touched and checked, ADR 0205): the form lives in the panel and the Save button in
// the editor's bar. The Save itself decides on every node's draft (nodeErrors.ts), the open one's
// among them.
export const PanelNode = createContext<{
  shown: boolean
  touch: () => void
  validatorRef: RefObject<(() => void) | null>
}>({
  shown: false,
  touch: () => undefined,
  validatorRef: createRef(),
})

// usePanelForm is the form of a node's panel (ADR 0205), with the library's validation timing: its
// schema runs on blur and submit. Each change
// (TanStack Form's own listener) touches the node and goes back to the flow as the form's values,
// the draft the canvas draws and a Save sends. The editor's Save submits it through PanelNode's
// `validatorRef` while it is open.
//
// A node that already shows its error opens its panel as a submitted form, so each field says what
// the node does. This is ours, because the form unmounts with its panel and the library keeps no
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
  const { shown, touch, validatorRef } = useContext(PanelNode)
  const form = useAppForm({
    defaultValues: draft,
    // After Save, revalidate corrections on change so a disappearing message
    // cannot move a canvas control during the click that leaves the field.
    validationLogic: revalidateLogic({ mode: 'blur' }),
    validators: { onDynamic: schema },
    listeners: {
      onMount: ({ formApi }) => {
        if (shown) {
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
