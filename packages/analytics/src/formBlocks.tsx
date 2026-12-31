/* @jsxImportSource preact */

import type { ComponentChildren } from 'preact'
import { useId } from 'preact/hooks'

import { formBlockURL } from './formDocument.ts'
import type { FormBlock } from './formDocument.ts'

export type { FormBlock, FormDocument } from './formDocument.ts'

// Puck's canvas uses the same leaf renderer as the published SDK.
export function FormBlockView({
  block,
  disabled,
  emailError,
  emailWarning,
  onClose,
  onClick,
}: {
  block: FormBlock
  disabled?: boolean
  emailError?: string | undefined
  emailWarning?: ComponentChildren
  onClose?: () => void
  onClick?: () => void
}) {
  const emailErrorId = useId()
  switch (block.type) {
    case 'Heading':
      return <h2>{block.props.text}</h2>
    case 'Text':
    case 'CheckInbox':
      return <p>{block.props.text}</p>
    case 'Image': {
      const url = formBlockURL(block.props.url)
      if (!url) {
        return <span>{block.props.alt}</span>
      }
      // oxlint-disable-next-line next/no-img-element -- This Preact component runs on customer pages without Next.js.
      return <img src={url.href} alt={block.props.alt} referrerPolicy="no-referrer" />
    }
    case 'UrlButton': {
      const url = formBlockURL(block.props.url)
      return url ? (
        <a class="form-url-button" href={url.href} rel="noreferrer" onClick={onClick}>
          {block.props.label}
        </a>
      ) : (
        <span>{block.props.label}</span>
      )
    }
    case 'CloseButton':
      return (
        <button type="button" onClick={onClose}>
          {block.props.label}
        </button>
      )
    case 'Email':
      return (
        <>
          <label>
            {block.props.label}
            <input
              name="email"
              type="email"
              autocomplete="email"
              required
              aria-invalid={emailError ? true : undefined}
              aria-describedby={emailError ? emailErrorId : undefined}
            />
          </label>
          {emailError && <p id={emailErrorId}>{emailError}</p>}
          {emailWarning}
        </>
      )
    case 'FirstName':
      return (
        <label>
          {block.props.label}
          <input name="firstName" type="text" />
        </label>
      )
    case 'Permission':
      return (
        <label>
          <input name="permission" type="checkbox" />
          {block.props.label}
        </label>
      )
    case 'Button':
      return (
        <button type="submit" disabled={disabled}>
          {block.props.label}
        </button>
      )
    default:
      return null
  }
}
