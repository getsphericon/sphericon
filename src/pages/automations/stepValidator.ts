import type { AnyFormApi, StandardSchemaV1 } from '@tanstack/react-form'
import { createContext, createRef, useContext, useEffect, useEffectEvent } from 'react'
import type { RefObject } from 'react'

import { placeFieldErrors } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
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
//
// `refusals` are the messages the last refused Save gave about the fields of the node, by the
// panel's field names, and `refusedBy` is that Save's refusal: the form takes the messages as the
// errors of its submit, and runs one again for a Save refused while it is open. A message no field
// of the form shows goes back through `unplaced`, to be the node's own. An edit of a field says so
// through `edited` (null for the node as a whole), so that the node keeps the refusals the edit
// does not make stale.
export interface PanelNodeValue {
  shown: boolean
  refusals: Record<string, string[]>
  refusedBy: unknown
  touch: () => void
  edited: (field: string | null) => void
  unplaced: (messages: Record<string, string[]>) => void
  validatorRef: RefObject<(() => void) | null>
}

export const PanelNode = createContext<PanelNodeValue>({
  shown: false,
  refusals: {},
  refusedBy: undefined,
  touch: () => undefined,
  edited: () => undefined,
  unplaced: () => undefined,
  validatorRef: createRef(),
})

// usePanelForm is the form of a node's panel (ADR 0205), with the console's one validation timing
// (useAppForm): its schema, when it has one, runs on submit and then on each change. Each change
// (TanStack Form's own listener) touches the node, says which field changed, and goes back to the
// flow as the form's values, the draft the canvas draws and a Save sends. The editor's Save submits
// it through PanelNode's `validatorRef` while it is open.
//
// A node that already shows its error, or holds a refusal, opens its panel as a submitted form, so
// each field says what the node does; this is ours, because the form unmounts with its panel and
// the library keeps no state of a closed one. A Save refused while the panel is open submits it
// again, to show what it says. The submit answers the node's refusal as the form's errors, each
// under the field it names or the nearest one above it; the library holds them until the field
// changes or the form is submitted again, and nothing is refused then (the node's refusal is
// dropped once the node is edited, AutomationBuilder.tsx). What no field of the form shows is the
// node's own message, as the canvas shows it, never a toast: the panel is reopened with it.
export function usePanelForm<TDraft>({
  draft,
  schema,
  onEdit,
}: {
  draft: TDraft
  schema?: StandardSchemaV1<TDraft, unknown>
  onEdit: (draft: TDraft) => void
}) {
  const { shown, refusals, refusedBy, touch, edited, unplaced, validatorRef } =
    useContext(PanelNode)
  const refused = Object.keys(refusals).length > 0
  const form = useAppForm({
    defaultValues: draft,
    validators: {
      ...(schema && { onDynamic: schema }),
      onSubmitAsync: async ({ formApi }: { formApi: AnyFormApi }): Promise<Refused> => {
        if (!refused) {
          return undefined
        }
        const placed = placeFieldErrors(formApi, refusals)
        if (placed.unplaced !== undefined) {
          unplaced(placed.unplaced)
        }
        return await Promise.resolve({ form: 'refused', fields: placed.fields })
      },
    },
    listeners: {
      onChange: ({ formApi, fieldApi }) => {
        touch()
        edited(fieldApi.name)
        onEdit(formApi.state.values)
      },
    },
  })
  const submitOpened = useEffectEvent(() => {
    if (shown) {
      void submitForm(form)
    }
  })
  const submitRefused = useEffectEvent(() => {
    if (refused) {
      void submitForm(form)
    }
  })
  // As the panel opens a form of a node that shows its error is submitted, and one with a refusal
  // is, as is each Save refused while it is open: not for the edits that drop a refusal or touch
  // the node.
  useEffect(() => {
    if (refusedBy === undefined) {
      submitOpened()
    } else {
      submitRefused()
    }
  }, [refusedBy])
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
