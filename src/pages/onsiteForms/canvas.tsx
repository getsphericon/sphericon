import { legacySideBarPlugin } from '@puckeditor/core'
import type { Config, Overrides, Slot } from '@puckeditor/core'
import type { FormBlock, FormDocument } from '@sphericon/analytics/form-blocks'
import { FormStep } from '@sphericon/analytics/form-document'
import type { TFunction } from 'i18next'

import { onsiteFormRules } from '../../generated/onsiteFormRules.gen.ts'
import { BlockInput, CanvasChrome, CanvasFrame, CanvasLeaf, FormCanvas } from './CanvasParts.tsx'
import { blockLabel } from './document.ts'

type LeafProps = {
  [Name in FormBlock['type']]: Omit<Extract<FormBlock, { type: Name }>['props'], 'id'>
}
interface RootProps {
  capture: Slot
  success: Slot
  theme: FormDocument['root']['props']['theme']
}
type FormConfig = Config<LeafProps, RootProps>

export const canvasPlugins = [legacySideBarPlugin()]
// Every text and textarea field of the canvas is a block's property, drawn by BlockInput (its
// error comes from the selected block), so the override replaces Puck's own input once.
export const canvasOverrides: Partial<Overrides> = {
  fieldTypes: {
    text: ({ field, name, value, onChange, readOnly }) => (
      <BlockInput
        {...{ label: field.label ?? name, name, value, onChange, readOnly }}
        multiline={false}
      />
    ),
    textarea: ({ field, name, value, onChange, readOnly }) => (
      <BlockInput {...{ label: field.label ?? name, name, value, onChange, readOnly }} multiline />
    ),
  },
  headerActions: () => <span hidden />,
  iframe: CanvasFrame,
  puck: CanvasChrome,
}

export function canvasConfig(t: TFunction): FormConfig {
  const textLabel = t(($) => $.onsiteForms.blockText)
  const labelField = t(($) => $.onsiteForms.label)
  return {
    root: {
      label: t(($) => $.onsiteForms.resourceName),
      fields: {
        theme: { type: 'custom', visible: false, render: () => <span hidden /> },
        capture: {
          type: 'slot',
          label: t(($) => $.onsiteForms.captureStep),
          allow: [...onsiteFormRules.slots[FormStep.capture]],
        },
        success: {
          type: 'slot',
          label: t(($) => $.onsiteForms.successStep),
          allow: [...onsiteFormRules.slots[FormStep.success]],
        },
      },
      render: FormCanvas,
    },
    components: {
      Heading: {
        label: blockLabel(t, 'Heading'),
        fields: { text: { type: 'text', label: textLabel } },
        defaultProps: { text: t(($) => $.onsiteForms.heading) },
        render: ({ id, text }) => <CanvasLeaf block={{ type: 'Heading', props: { id, text } }} />,
      },
      Text: {
        label: blockLabel(t, 'Text'),
        fields: { text: { type: 'textarea', label: textLabel } },
        defaultProps: { text: t(($) => $.onsiteForms.defaultText, { lng: 'en' }) },
        render: ({ id, text }) => <CanvasLeaf block={{ type: 'Text', props: { id, text } }} />,
      },
      Image: {
        label: blockLabel(t, 'Image'),
        fields: {
          url: { type: 'text', label: t(($) => $.onsiteForms.imageUrl) },
          alt: { type: 'text', label: t(($) => $.onsiteForms.alternativeText) },
        },
        defaultProps: { url: '', alt: '' },
        render: ({ id, url, alt }) => (
          <CanvasLeaf block={{ type: 'Image', props: { id, url, alt } }} />
        ),
      },
      UrlButton: {
        label: blockLabel(t, 'UrlButton'),
        fields: {
          label: { type: 'text', label: labelField },
          url: { type: 'text', label: t(($) => $.onsiteForms.destinationUrl) },
        },
        defaultProps: { label: t(($) => $.onsiteForms.urlButtonBlock), url: '' },
        render: ({ id, label, url }) => (
          <CanvasLeaf block={{ type: 'UrlButton', props: { id, label, url } }} />
        ),
      },
      CloseButton: {
        label: blockLabel(t, 'CloseButton'),
        fields: { label: { type: 'text', label: labelField } },
        defaultProps: { label: t(($) => $.actions.close) },
        render: ({ id, label }) => (
          <CanvasLeaf block={{ type: 'CloseButton', props: { id, label } }} />
        ),
      },
      CheckInbox: {
        label: blockLabel(t, 'CheckInbox'),
        fields: { text: { type: 'textarea', label: textLabel } },
        defaultProps: { text: t(($) => $.onsiteForms.checkInboxText) },
        render: ({ id, text }) => (
          <CanvasLeaf block={{ type: 'CheckInbox', props: { id, text } }} />
        ),
      },
      Email: {
        label: blockLabel(t, 'Email'),
        fields: { label: { type: 'text', label: labelField } },
        defaultProps: { label: t(($) => $.onsiteForms.emailBlock) },
        render: ({ id, label }) => <CanvasLeaf block={{ type: 'Email', props: { id, label } }} />,
      },
      FirstName: {
        label: blockLabel(t, 'FirstName'),
        fields: { label: { type: 'text', label: labelField } },
        defaultProps: { label: t(($) => $.onsiteForms.firstNameBlock) },
        render: ({ id, label }) => (
          <CanvasLeaf block={{ type: 'FirstName', props: { id, label } }} />
        ),
      },
      Permission: {
        label: blockLabel(t, 'Permission'),
        fields: { label: { type: 'textarea', label: labelField } },
        defaultProps: { label: t(($) => $.onsiteForms.permissionLabel) },
        render: ({ id, label }) => (
          <CanvasLeaf block={{ type: 'Permission', props: { id, label } }} />
        ),
      },
      Button: {
        label: blockLabel(t, 'Button'),
        fields: {
          label: { type: 'text', label: labelField },
          action: { type: 'custom', visible: false, render: () => <span hidden /> },
        },
        defaultProps: { label: t(($) => $.onsiteForms.submit), action: 'submit' },
        render: ({ id, label, action }) => (
          <CanvasLeaf block={{ type: 'Button', props: { id, label, action } }} />
        ),
      },
    },
  }
}
