import { Button, Collapse, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import type { AnyFormApi } from '@tanstack/react-form'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

// The fields a setup form keeps out of sight (ADR 0299): they open by themselves when one of them,
// named in `fields`, is refused, so the person sees the error. Collapse keeps them mounted, which
// is how a refusal finds its field: the default mode of Collapse, `activity`, unmounts their effects
// while they are hidden (and Mantine's test mode unmounts them), and a field that is not mounted
// takes no refusal.
export function AdvancedSettings({
  form,
  fields,
  refused: alsoRefused = false,
  children,
}: {
  form: AnyFormApi
  fields: readonly string[]
  // A refusal the named fields do not carry: one of a part of an object field's value (an account
  // field drawn by the schema's form), which the form places on the object's field.
  refused?: boolean
  children: ReactNode
}) {
  const { t } = useTranslation()
  const [opened, setOpened] = useState(false)
  const fieldRefused = useSelector(form.store, (state) =>
    fields.some((name) => (state.fieldMeta[name]?.errors.length ?? 0) > 0),
  )
  const refused = fieldRefused || alsoRefused
  // Opened by a refusal during the render that sees it, not by an effect (React's way to derive
  // state from what a render reads). It is state, not `opened || refused`, so the section stays
  // open under the person who is correcting the refused field once its error clears.
  if (refused && !opened) {
    setOpened(true)
  }
  return (
    <Stack gap="xs" align="start">
      <Button variant="subtle" aria-expanded={opened} onClick={() => setOpened(!opened)}>
        {t(($) => $.settings.integrations.advanced)}
      </Button>
      <Collapse expanded={opened} keepMountedMode="display-none" w="100%">
        <Stack>{children}</Stack>
      </Collapse>
    </Stack>
  )
}
