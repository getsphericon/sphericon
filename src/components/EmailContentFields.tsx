import { Button, Drawer, Group, SimpleGrid, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconPalette } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { withFieldGroup } from '../forms/useAppForm.ts'
import type { EmailDocument, SitePreviewEmailInput } from '../generated/site/types.gen.ts'
import { zSiteSaveBrandKitInput } from '../generated/site/zod.gen.ts'
import { boundsOf } from '../utils/bounds.ts'
import { NOTHING_BOUND } from '../utils/mergeTags.ts'
import type { BoundTags } from '../utils/mergeTags.ts'
import { EmailMessageEditor } from './EmailMessageEditor.tsx'
import { EmailPreview } from './EmailPreview.tsx'

// A message's style takes the Brand kit's rules (internal/kernel/emailblocks).
const RADIUS = boundsOf(zSiteSaveBrandKitInput.shape.buttonRadius)

// A message's content on email as a form holds it (ADR 0218): what its Preview renders, every field
// held and the document of Email blocks null while nothing is written.
type EmailContentValues = Omit<Required<SitePreviewEmailInput>, 'doc'> & {
  doc: EmailDocument | null
}

const noContent: EmailContentValues = {
  previewText: '',
  style: {
    backgroundColor: '',
    textColor: '',
    accentColor: '',
    buttonTextColor: '',
    headingFont: '',
    bodyFont: '',
    buttonRadius: 0,
  },
  doc: null,
}

// What a surface gives the fields: the tags it binds and, optionally, its own controls.
interface EmailContentProps {
  bound: BoundTags
  actions?: ReactNode
}

const noProps: EmailContentProps = { bound: NOTHING_BOUND }

// The preview text of a message on email, which a form renders beside its subject (ADR 0218) with
// `fields={{ previewText: 'previewText' }}`.
export const PreviewTextField = withFieldGroup({
  defaultValues: { previewText: '' },
  render: function Render({ group }) {
    const { t } = useTranslation()
    return (
      <group.AppField name="previewText">
        {(field) => (
          <field.TextField
            label={t(($) => $.emailEditor.previewTextLabel)}
            description={t(($) => $.emailEditor.previewTextDescription)}
          />
        )}
      </group.AppField>
    )
  },
})

// The fields of a message's content on email, for every place that holds one; a form renders them
// with `fields={{ previewText: 'previewText', style: 'style', doc: 'doc' }}`. The preview text is
// rendered beside the subject (PreviewTextField); the Preview here reads it. The style is the
// message's own: it starts as the Brand kit's and is changed in its panel for this message alone,
// and the editor draws the message in it. `actions` are the surface's own controls, put beside the
// Style button.
export const EmailContentFields = withFieldGroup({
  defaultValues: noContent,
  props: noProps,
  render: function Render({ group, bound, actions }) {
    const { t } = useTranslation()
    const [opened, { open, close }] = useDisclosure(false)
    const previewText = useSelector(group.store, (state) => state.values.previewText)
    return (
      <Stack>
        <Drawer
          opened={opened}
          onClose={close}
          position="right"
          title={t(($) => $.emailEditor.styleTitle)}
        >
          <SimpleGrid cols={1}>
            <group.AppField name="style.backgroundColor">
              {(field) => (
                <field.ColorField label={t(($) => $.brandKit.backgroundColorLabel)} format="hex" />
              )}
            </group.AppField>
            <group.AppField name="style.textColor">
              {(field) => (
                <field.ColorField label={t(($) => $.brandKit.textColorLabel)} format="hex" />
              )}
            </group.AppField>
            <group.AppField name="style.accentColor">
              {(field) => (
                <field.ColorField label={t(($) => $.brandKit.accentColorLabel)} format="hex" />
              )}
            </group.AppField>
            <group.AppField name="style.buttonTextColor">
              {(field) => (
                <field.ColorField label={t(($) => $.brandKit.buttonTextColorLabel)} format="hex" />
              )}
            </group.AppField>
            <group.AppField name="style.headingFont">
              {(field) => (
                <field.TextField
                  label={t(($) => $.brandKit.headingFontLabel)}
                  description={t(($) => $.brandKit.fontDescription)}
                />
              )}
            </group.AppField>
            <group.AppField name="style.bodyFont">
              {(field) => (
                <field.TextField
                  label={t(($) => $.brandKit.bodyFontLabel)}
                  description={t(($) => $.brandKit.fontDescription)}
                />
              )}
            </group.AppField>
            <group.AppField name="style.buttonRadius">
              {(field) => (
                <field.NumberField
                  label={t(($) => $.brandKit.buttonRadiusLabel)}
                  min={RADIUS.min}
                  max={RADIUS.max}
                  allowDecimal={false}
                />
              )}
            </group.AppField>
          </SimpleGrid>
        </Drawer>
        <group.AppField name="style">
          {(style) => (
            <group.AppField name="doc">
              {(doc) => (
                <>
                  <EmailMessageEditor
                    doc={doc.state.value}
                    onChange={doc.handleChange}
                    messageStyle={style.state.value}
                    bound={bound}
                    actions={
                      <Group justify="flex-end" mb="xs">
                        {actions}
                        <Button
                          variant="default"
                          size="xs"
                          leftSection={<IconPalette size={14} />}
                          onClick={open}
                        >
                          {t(($) => $.emailEditor.styleButton)}
                        </Button>
                        <EmailPreview
                          content={() => ({
                            previewText,
                            style: style.state.value,
                            doc: doc.state.value ?? [],
                          })}
                        />
                      </Group>
                    }
                  />
                  <doc.ErrorText />
                </>
              )}
            </group.AppField>
          )}
        </group.AppField>
      </Stack>
    )
  },
})
