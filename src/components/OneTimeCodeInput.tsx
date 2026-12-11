import { Anchor, Input, PinInput, TextInput } from '@mantine/core'
import type { PinInputProps } from '@mantine/core'
import type { FocusEventHandler, ReactNode, Ref } from 'react'
import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'

// CODE_LENGTH is the length of an authenticator app's code (internal/kernel/totp).
const CODE_LENGTH = 6

// The link sits under the field, below its error.
const order: ('label' | 'input' | 'error' | 'description')[] = [
  'label',
  'input',
  'error',
  'description',
]

interface Props {
  label: string
  hideLabel?: boolean
  // description is a hint under the field, above the recovery link when there is one.
  description?: ReactNode
  value?: string
  onChange: (value: string) => void
  onComplete?: (value: string) => void
  inputRef?: Ref<HTMLInputElement>
  onBlur?: FocusEventHandler
  error?: ReactNode
  gap?: PinInputProps['gap']
  // focusOnMount puts the focus on the first box when the field mounts.
  focusOnMount?: boolean
  // data-autofocus marks the first box for the focus of the page or modal, as on any field.
  'data-autofocus'?: boolean
  // recovery lets the field take a Recovery code instead: a link swaps the boxes for a text field.
  recovery?: boolean
}

// OneTimeCodeInput is the code of an authenticator app, one box per digit. The label names the
// first box, which also takes a pasted or autofilled code whole.
export function OneTimeCodeInput({
  label,
  hideLabel,
  description,
  value = '',
  onChange,
  onComplete,
  inputRef,
  onBlur,
  error,
  gap,
  focusOnMount,
  'data-autofocus': dataAutofocus,
  recovery,
}: Props) {
  const { t } = useTranslation()
  const id = useId()
  const [byRecoveryCode, setByRecoveryCode] = useState(false)

  const toggle = recovery ? (
    <Anchor
      component="button"
      type="button"
      size="sm"
      onClick={() => {
        setByRecoveryCode(!byRecoveryCode)
        onChange('')
      }}
    >
      {byRecoveryCode
        ? t(($) => $.oneTimeCode.useAppCode)
        : t(($) => $.oneTimeCode.useRecoveryCode)}
    </Anchor>
  ) : null

  const hint =
    description || toggle ? (
      <>
        {description}
        {toggle}
      </>
    ) : null

  if (byRecoveryCode) {
    return (
      <TextInput
        onBlur={onBlur}
        label={t(($) => $.oneTimeCode.recoveryLabel)}
        description={toggle}
        inputWrapperOrder={order}
        value={value}
        onChange={(e) => onChange(e.currentTarget.value)}
        error={error}
        autoComplete="off"
        required
        data-autofocus
      />
    )
  }

  return (
    <Input.Wrapper
      onBlur={onBlur}
      label={hideLabel ? null : label}
      id={`${id}-1`}
      description={hint}
      inputWrapperOrder={order}
      error={error}
      required
    >
      <PinInput
        id={id}
        length={CODE_LENGTH}
        {...(gap !== undefined && { gap })}
        type="number"
        oneTimeCode
        {...(focusOnMount && { autoFocus: true })}
        value={value}
        onChange={onChange}
        {...(onComplete && { onComplete })}
        ref={inputRef ?? null}
        error={Boolean(error)}
        getInputProps={(index) =>
          index === 0
            ? { 'aria-label': hideLabel ? label : undefined, 'data-autofocus': dataAutofocus }
            : { 'aria-label': t(($) => $.oneTimeCode.digit, { n: index + 1 }) }
        }
      />
    </Input.Wrapper>
  )
}
