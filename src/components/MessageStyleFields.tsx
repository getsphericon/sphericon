import { useTranslation } from 'react-i18next'

import { withFieldGroup } from '../forms/useAppForm.ts'
import { MessageStyleInput as zMessageStyleInput } from '../generated/site-orval/forms.ts'
import { boundsOf } from '../utils/bounds.ts'
import { BLANK_STYLE } from '../utils/messageStyle.ts'

const RADIUS = boundsOf(zMessageStyleInput.shape.buttonRadius)

// The seven fields of a message's style (ADR 0218), for the Brand kit, which sets the style a
// message starts with, and for a message's Style panel, which changes it for that message alone.
// They come in the order of what they style: the sheet, its fonts, the button. A form renders them
// inside a layout of its own, with `fields="style"` for a style held as one value, or a map of the
// seven names for one held beside other fields.
export const MessageStyleFields = withFieldGroup({
  defaultValues: BLANK_STYLE,
  render: function Render({ group }) {
    const { t } = useTranslation()
    return (
      <>
        <group.AppField name="backgroundColor">
          {(field) => (
            <field.ColorField label={t(($) => $.brandKit.backgroundColorLabel)} format="hex" />
          )}
        </group.AppField>
        <group.AppField name="textColor">
          {(field) => <field.ColorField label={t(($) => $.brandKit.textColorLabel)} format="hex" />}
        </group.AppField>
        <group.AppField name="headingFont">
          {(field) => (
            <field.TextField
              label={t(($) => $.brandKit.headingFontLabel)}
              description={t(($) => $.brandKit.fontDescription)}
            />
          )}
        </group.AppField>
        <group.AppField name="bodyFont">
          {(field) => (
            <field.TextField
              label={t(($) => $.brandKit.bodyFontLabel)}
              description={t(($) => $.brandKit.fontDescription)}
            />
          )}
        </group.AppField>
        <group.AppField name="accentColor">
          {(field) => (
            <field.ColorField label={t(($) => $.brandKit.accentColorLabel)} format="hex" />
          )}
        </group.AppField>
        <group.AppField name="buttonTextColor">
          {(field) => (
            <field.ColorField label={t(($) => $.brandKit.buttonTextColorLabel)} format="hex" />
          )}
        </group.AppField>
        <group.AppField name="buttonRadius">
          {(field) => (
            <field.NumberField
              label={t(($) => $.brandKit.buttonRadiusLabel)}
              min={RADIUS.min}
              max={RADIUS.max}
              allowDecimal={false}
            />
          )}
        </group.AppField>
      </>
    )
  },
})
