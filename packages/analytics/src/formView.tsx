/* @jsxImportSource preact */
import type { TargetedSubmitEvent } from 'preact'
import { useRef, useState } from 'preact/hooks'

import { FormClosedError, submitForm } from './formSubmit.ts'
import type { FormSubmission } from './formSubmit.ts'
import type { FormContent } from './generated/forms/types.gen.ts'

export function FormView({
  content,
  submission,
  close,
}: {
  content: FormContent
  submission: FormSubmission
  close: () => void
}) {
  const fillingRef = useRef<string>(undefined)
  const [status, setStatus] = useState<'ready' | 'sending' | 'failed' | 'closed' | 'complete'>(
    'ready',
  )

  async function send(event: TargetedSubmitEvent<HTMLFormElement>): Promise<void> {
    event.preventDefault()
    if (status === 'sending') {
      return
    }
    setStatus('sending')
    try {
      fillingRef.current ??= crypto.randomUUID()
      await submitForm(submission, fillingRef.current, new FormData(event.currentTarget))
      setStatus('complete')
      if (!submission.preview) {
        submission.onComplete?.()
      }
    } catch (error) {
      setStatus(error instanceof FormClosedError ? 'closed' : 'failed')
    }
  }

  return (
    <>
      <h2>{content.title}</h2>
      {content.description && <p>{content.description}</p>}
      <form onSubmit={(event) => void send(event)}>
        {status === 'complete' ? (
          <output>Thank you.</output>
        ) : (
          <>
            {content.firstName && (
              <label>
                <input name="firstName" type="text" />
                First name
              </label>
            )}
            {content.email && (
              <label>
                <input name="email" type="email" required />
                Email
              </label>
            )}
            {content.permissionStatement && (
              <label>
                <input name="permission" type="checkbox" />
                {content.permissionStatement}
              </label>
            )}
            <button type="submit" disabled={status === 'sending' || status === 'closed'}>
              Submit
            </button>
            {status === 'closed' && (
              <p role="alert">This form is no longer accepting submissions.</p>
            )}
            {status === 'failed' && <p role="alert">The form could not be submitted. Try again.</p>}
          </>
        )}
      </form>
      <button type="button" onClick={close}>
        Close
      </button>
    </>
  )
}
