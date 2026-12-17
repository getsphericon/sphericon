import { Button, Collapse, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import type { AnyFormApi } from '@tanstack/react-form'
import { useEffect } from 'react'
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
  children,
}: {
  form: AnyFormApi
  fields: readonly string[]
  children: ReactNode
}) {
  const { t } = useTranslation()
  const [opened, { toggle, open }] = useDisclosure(false)
  const refused = useSelector(form.store, (state) =>
    fields.some((name) => (state.fieldMeta[name]?.errors.length ?? 0) > 0),
  )
  useEffect(() => {
    if (refused) {
      open()
    }
  }, [refused, open])
  return (
    <Stack gap="xs" align="start">
      <Button variant="subtle" aria-expanded={opened} onClick={toggle}>
        {t(($) => $.settings.integrations.advanced)}
      </Button>
      <Collapse expanded={opened} keepMountedMode="display-none" w="100%">
        <Stack>{children}</Stack>
      </Collapse>
    </Stack>
  )
}
