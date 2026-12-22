/* @jsxImportSource preact */
import type { TargetedSubmitEvent } from 'preact'
import { useRef, useState } from 'preact/hooks'

import { FormBlockView } from './formBlocks.tsx'
import type { FormDocument } from './formBlocks.tsx'
import { FormClosedError, FormEmailRefusedError, submitForm } from './formSubmit.ts'
import type { Filling, FormSubmission } from './formSubmit.ts'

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
  const reviewedEmailRef = useRef<string>(undefined)
  const [warning, setWarning] = useState<{ email: string; suggestion: string }>()
  const [refusal, setRefusal] = useState<{ email: string; detail: string }>()
  const [status, setStatus] = useState<'ready' | 'sending' | 'failed' | 'closed' | 'complete'>(
    'ready',
  )

  function emailEdited(form: HTMLFormElement) {
    const email = form.querySelector<HTMLInputElement>('input[name="email"]')?.value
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
    const field = form?.querySelector<HTMLInputElement>('input[name="email"]')
    if (!form || !field || field.value !== warning?.email) {
      return
    }
    field.value = email
    reviewedEmailRef.current = email
    setWarning(undefined)
    form.requestSubmit()
  }

  async function send(event: TargetedSubmitEvent<HTMLFormElement>): Promise<void> {
    event.preventDefault()
    if (submission.preview || !filling) {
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
      const result = await submitForm(submission, filling, {
        answers,
        reviewedEmail: reviewedEmailRef.current,
      })
      if (result && typeof email === 'string') {
        if (form.querySelector<HTMLInputElement>('input[name="email"]')?.value === email) {
          setWarning({ email, suggestion: result.suggestedEmail })
        }
        setStatus('ready')
        return
      }
      setStatus('complete')
      submission.onComplete?.()
    } catch (error) {
      if (error instanceof FormEmailRefusedError && typeof email === 'string') {
        setRefusal({ email, detail: error.message })
        setStatus('ready')
        return
      }
      setStatus(error instanceof FormClosedError ? 'closed' : 'failed')
    }
  }

  const observeClick = submission.preview ? undefined : submission.onClick
  const emailWarning = warning && (
    <div>
      <output>Did you mean {warning.suggestion}?</output>
      <button
        type="button"
        onClick={(event) => chooseEmail(event.currentTarget, warning.suggestion)}
      >
        Use suggested email
      </button>
      <button type="button" onClick={(event) => chooseEmail(event.currentTarget, warning.email)}>
        Keep email as typed
      </button>
    </div>
  )

  return (
    <>
      <div aria-live="polite">
        {status === 'complete' &&
          content.root.props.success.map((block) => (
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
          {status === 'closed' && <p role="alert">This form is no longer accepting submissions.</p>}
          {status === 'failed' && <p role="alert">The form could not be submitted. Try again.</p>}
          {/* The honeypot (ADR 0315): a person never meets it, so a filled one marks a bot. It stays
              last, so the dialog never gives it the focus. */}
          <input
            class="form-honeypot"
            name="honeypot"
            type="text"
            aria-hidden="true"
            tabIndex={-1}
            autocomplete="off"
          />
        </form>
      )}
      <button type="button" onClick={close}>
        Close
      </button>
    </>
  )
}
