import type { TurnstileInstance, TurnstileProps } from '@marsidev/react-turnstile'
import { useImperativeHandle } from 'react'
import type { Ref } from 'react'

import { widget } from './turnstileState.ts'

const SOLVE = 'Solve check'

// A button stands for the person (or the invisible check) getting a token. A reset
// invalidates the last token, so the next solve returns a new one.
export function Turnstile(props: TurnstileProps & { ref?: Ref<Pick<TurnstileInstance, 'reset'>> }) {
  useImperativeHandle(props.ref, () => ({
    reset: () => {
      widget.resets += 1
    },
  }))
  widget.renders.push({ siteKey: props.siteKey, action: props.options?.action ?? '' })
  return (
    <button type="button" onClick={() => props.onSuccess?.(`token-${widget.resets}`)}>
      {SOLVE}
    </button>
  )
}
