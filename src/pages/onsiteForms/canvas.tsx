import { legacySideBarPlugin } from '@puckeditor/core'
import type { Config, Slot } from '@puckeditor/core'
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
export const canvasOverrides = {
  headerActions: () => <span hidden />,
  iframe: CanvasFrame,
  puck: CanvasChrome,
}

function blockField(label: string, multiline = false) {
  return {
    type: 'custom' as const,
    render: ({
      name,
      value,
      onChange,
      readOnly,
    }: {
      name: string
      value: string
      onChange: (value: string) => void
      readOnly?: boolean
    }) => <BlockInput {...{ label, name, value, onChange, readOnly, multiline }} />,
  }
}

export function canvasConfig(t: TFunction): FormConfig {
  const textLabel = t(($) => $.onsiteForms.blockText)
  const labelField = t(($) => $.onsiteForms.label)
  return {
    root: {
      label: t(($) => $.onsiteForms.resourceName),
      fields: {
        theme: { type: 'custom', render: () => <span hidden /> },
        capture: {
          type: 'slot',
          label: t(($) => $.onsiteForms.captureStep),
          allow: [...onsiteFormRules.slots[FormStep.CAPTURE]],
        },
        success: {
          type: 'slot',
          label: t(($) => $.onsiteForms.successStep),
          allow: [...onsiteFormRules.slots[FormStep.SUCCESS]],
        },
      },
      render: FormCanvas,
    },
    components: {
      Heading: {
        label: blockLabel(t, 'Heading'),
        fields: { text: blockField(textLabel) },
        defaultProps: { text: t(($) => $.onsiteForms.heading) },
        render: ({ id, text }) => <CanvasLeaf block={{ type: 'Heading', props: { id, text } }} />,
      },
      Text: {
        label: blockLabel(t, 'Text'),
        fields: { text: blockField(textLabel, true) },
        defaultProps: { text: t(($) => $.onsiteForms.defaultText) },
        render: ({ id, text }) => <CanvasLeaf block={{ type: 'Text', props: { id, text } }} />,
      },
      Image: {
        label: blockLabel(t, 'Image'),
        fields: {
          url: blockField(t(($) => $.onsiteForms.imageUrl)),
          alt: blockField(t(($) => $.onsiteForms.alternativeText)),
        },
        defaultProps: { url: '', alt: '' },
        render: ({ id, url, alt }) => (
          <CanvasLeaf block={{ type: 'Image', props: { id, url, alt } }} />
        ),
      },
      UrlButton: {
        label: blockLabel(t, 'UrlButton'),
        fields: {
          label: blockField(labelField),
          url: blockField(t(($) => $.onsiteForms.destinationUrl)),
        },
        defaultProps: { label: t(($) => $.onsiteForms.urlButtonBlock), url: '' },
        render: ({ id, label, url }) => (
          <CanvasLeaf block={{ type: 'UrlButton', props: { id, label, url } }} />
        ),
      },
      CloseButton: {
        label: blockLabel(t, 'CloseButton'),
        fields: { label: blockField(labelField) },
        defaultProps: { label: t(($) => $.actions.close) },
        render: ({ id, label }) => (
          <CanvasLeaf block={{ type: 'CloseButton', props: { id, label } }} />
        ),
      },
      Email: {
        label: blockLabel(t, 'Email'),
        fields: { label: blockField(labelField) },
        defaultProps: { label: t(($) => $.onsiteForms.emailBlock) },
        render: ({ id, label }) => <CanvasLeaf block={{ type: 'Email', props: { id, label } }} />,
      },
      FirstName: {
        label: blockLabel(t, 'FirstName'),
        fields: { label: blockField(labelField) },
        defaultProps: { label: t(($) => $.onsiteForms.firstNameBlock) },
        render: ({ id, label }) => (
          <CanvasLeaf block={{ type: 'FirstName', props: { id, label } }} />
        ),
      },
      Permission: {
        label: blockLabel(t, 'Permission'),
        fields: { label: blockField(labelField, true) },
        defaultProps: { label: t(($) => $.onsiteForms.permissionLabel) },
        render: ({ id, label }) => (
          <CanvasLeaf block={{ type: 'Permission', props: { id, label } }} />
        ),
      },
      Button: {
        label: blockLabel(t, 'Button'),
        fields: {
          label: blockField(labelField),
          action: { type: 'custom', render: () => <span hidden /> },
        },
        defaultProps: { label: t(($) => $.onsiteForms.submit), action: 'submit' },
        render: ({ id, label, action }) => (
          <CanvasLeaf block={{ type: 'Button', props: { id, label, action } }} />
        ),
      },
    },
  }
}
