import { Button, Paper, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type {
  SitePreviewWhatsAppResult,
  WhatsAppTemplate,
} from '../../generated/site-orval/models.ts'
import { filledText, isLink } from './whatsappTemplate.ts'

// No value written into the text shows the template as Meta keeps it.
const NO_VALUES: SitePreviewWhatsAppResult = {
  body: [],
  headerText: '',
  buttons: [],
  headerMediaUrl: '',
}

const lines = (text: string) =>
  text.split('\n').flatMap((line, i) =>
    // oxlint-disable-next-line react/no-array-index-key -- the lines are only read, in their order, and two may be alike
    i === 0 ? [line] : [<br key={i} />, line],
  )

// A template message as a bubble: its header, body, footer and buttons. A media header's file is
// named by its address and never loaded: the address is untrusted (ADR 0132).
export function WhatsAppMessage({
  template,
  values = NO_VALUES,
}: {
  template: WhatsAppTemplate
  values?: SitePreviewWhatsAppResult
}) {
  const { t } = useTranslation()
  const { header, body, footer, buttons } = template
  // The suffixes are in the order of the buttons that have a variable.
  const suffixed = buttons.filter((button) => button.variables.length > 0)
  return (
    <Paper withBorder radius="md" p="sm" maw={360}>
      <Stack gap="xs">
        {header && !header.mediaKind ? (
          <Text size="sm" variant="strong">
            {filledText(header.text, header.variables, [values.headerText])}
          </Text>
        ) : null}
        {values.headerMediaUrl ? (
          <Text size="xs" c="dimmed">
            {values.headerMediaUrl}
          </Text>
        ) : null}
        <Text size="sm">{lines(filledText(body.text, body.variables, values.body))}</Text>
        {footer ? (
          <Text size="xs" c="dimmed">
            {footer}
          </Text>
        ) : null}
        {buttons.map((button) => {
          const suffix = values.buttons[suffixed.indexOf(button)] ?? ''
          // A tracked suffix that is a link opens that link: the template's URL only carries it.
          const url =
            button.tracksSuffix && isLink(suffix)
              ? suffix
              : filledText(button.url, button.variables, [suffix])
          return (
            <Stack key={button.index} gap={0}>
              <Button variant="default" size="compact-sm" component="div">
                {button.text}
              </Button>
              {button.optOut ? (
                <Text size="xs" c="dimmed" ta="center">
                  {t(($) => $.whatsappEditor.optOutButton)}
                </Text>
              ) : null}
              {url ? (
                <Text size="xs" c="dimmed" ta="center">
                  {url}
                </Text>
              ) : null}
            </Stack>
          )
        })}
      </Stack>
    </Paper>
  )
}
