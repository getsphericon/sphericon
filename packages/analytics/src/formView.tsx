/* @jsxImportSource preact */
import type { TargetedSubmitEvent } from 'preact'
import { useRef, useState } from 'preact/hooks'

import { FormBlockView } from './formBlocks.tsx'
import type { FormDocument } from './formBlocks.tsx'
import { browserPhrases } from './formPhrases.ts'
import { FormClosedError, FormEmailRefusedError, honeypotInput } from './formSubmit.ts'
import type { Filling, FormSubmission } from './formSubmit.ts'

function emailField(form: HTMLFormElement | null) {
  return form?.querySelector<HTMLInputElement>('input[name="email"]')
}

export function FormView({
  content,
  submission,
  filling,
  close,
}: {
  content: FormDocument
  submission: FormSubmission
  // Absent in a preview, which sends nothing.
  filling: Filling | undefined
  close: () => void
}) {
  const phrases = browserPhrases()
  const reviewedEmailRef = useRef<string>(undefined)
  const [warning, setWarning] = useState<{ email: string; suggestion: string }>()
  const [refusal, setRefusal] = useState<{ email: string; detail: string }>()
  const [status, setStatus] = useState<'ready' | 'sending' | 'failed' | 'closed' | 'complete'>(
    'ready',
  )

  function emailEdited(form: HTMLFormElement) {
    const email = emailField(form)?.value
    if (warning && email !== warning.email) {
      setWarning(undefined)
    }
    if (refusal && email !== refusal.email) {
      setRefusal(undefined)
    }
    if (email !== reviewedEmailRef.current) {
      reviewedEmailRef.current = undefined
    }
  }

  function chooseEmail(button: HTMLButtonElement, email: string) {
    const form = button.form
    const field = emailField(form)
    if (!form || !field || field.value !== warning?.email) {
      return
    }
    field.value = email
    reviewedEmailRef.current = email
    setWarning(undefined)
    form.requestSubmit()
  }

  const live = submission.preview ? undefined : submission

  async function send(event: TargetedSubmitEvent<HTMLFormElement>): Promise<void> {
    event.preventDefault()
    if (!filling) {
      setStatus('complete')
      return
    }
    const form = event.currentTarget
    const answers = new FormData(form)
    const email = answers.get('email')
    if (
      status === 'sending' ||
      status === 'closed' ||
      (warning?.email === email && reviewedEmailRef.current !== email)
    ) {
      return
    }
    setStatus('sending')
    try {
      const result = await filling.submit({ answers, reviewedEmail: reviewedEmailRef.current })
      if (result && typeof email === 'string') {
        if (emailField(form)?.value === email) {
          setWarning({ email, suggestion: result.suggestedEmail })
        }
        setStatus('ready')
        return
      }
      setStatus('complete')
      live?.onComplete?.()
    } catch (error) {
      if (error instanceof FormEmailRefusedError && typeof email === 'string') {
        setRefusal({ email, detail: error.message })
        setStatus('ready')
        return
      }
      setStatus(error instanceof FormClosedError ? 'closed' : 'failed')
    }
  }

  const observeClick = live?.onClick
  const emailWarning = warning && (
    <div>
      <output>{phrases.didYouMean.replace('{{email}}', () => warning.suggestion)}</output>
      <button
        type="button"
        onClick={(event) => chooseEmail(event.currentTarget, warning.suggestion)}
      >
        {phrases.useSuggested}
      </button>
      <button type="button" onClick={(event) => chooseEmail(event.currentTarget, warning.email)}>
        {phrases.keepTyped}
      </button>
    </div>
  )

  return (
    <>
      <div aria-live="polite">
        {status === 'complete' &&
          content.root.props.success
            .filter((block) => block.type !== 'CheckInbox' || submission.requireVerifiedAddress())
            .map((block) => (
              <FormBlockView
                key={block.props.id}
                block={block}
                onClose={close}
                onClick={() => observeClick?.('success')}
              />
            ))}
      </div>
      {status !== 'complete' && (
        <form
          onSubmit={(event) => void send(event)}
          onInput={(event) => emailEdited(event.currentTarget)}
        >
          {content.root.props.capture.map((block) => (
            <FormBlockView
              key={block.props.id}
              block={block}
              disabled={status === 'sending' || status === 'closed' || warning !== undefined}
              emailError={refusal?.detail}
              emailWarning={emailWarning}
              onClose={close}
              onClick={() => observeClick?.('capture')}
            />
          ))}
          {status === 'closed' && <p role="alert">{phrases.closed}</p>}
          {status === 'failed' && <p role="alert">{phrases.failed}</p>}
          {/* The honeypot (ADR 0315): a person never meets it, so a filled one marks a bot. It stays
              last, so the dialog never gives it the focus. */}
          <input
            class="form-extra"
            name={honeypotInput}
            type="text"
            aria-hidden="true"
            tabIndex={-1}
            autocomplete="off"
          />
        </form>
      )}
      <button type="button" onClick={close}>
        {phrases.close}
      </button>
    </>
  )
}
