import type { BrandKitResource, MessageStyle } from '../generated/site/types.gen.ts'

// The style of a form's shape before it holds a message (a `withForm` part's default values): no
// message is ever saved in it, since every form starts from a read message or the Brand kit's.
export const BLANK_STYLE: MessageStyle = {
  backgroundColor: '',
  textColor: '',
  accentColor: '',
  buttonTextColor: '',
  headingFont: '',
  bodyFont: '',
  buttonRadius: 0,
}

// The style a new message starts with: the Brand kit's, copied into it (ADR 0218).
export function brandStyle(kit: BrandKitResource): MessageStyle {
  const { backgroundColor, textColor, accentColor, buttonTextColor, headingFont, bodyFont } = kit
  return {
    backgroundColor,
    textColor,
    accentColor,
    buttonTextColor,
    headingFont,
    bodyFont,
    buttonRadius: kit.buttonRadius,
  }
}
