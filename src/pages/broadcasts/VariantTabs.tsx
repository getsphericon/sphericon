import { Button, Group, Indicator, Stack, Tabs } from '@mantine/core'
import { IconPlus, IconTrash } from '@tabler/icons-react'
import { range } from 'es-toolkit'
import { useRef, useState } from 'react'
import type { ReactNode } from 'react'
import { flushSync } from 'react-dom'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { AddRowButton } from '../../forms/AddRowButton.tsx'
import { variantLetter } from '../../utils/broadcastVariant.ts'

// The message of a Broadcast of any Channel, by its Variants (ADR 0152). One Variant is the message
// alone with a way to add a second, which makes a Split test; a Split test has its settings, then a
// tab per Variant. Every tab stays mounted, so a refusal the server names a field of lands on it,
// and the tab of a Variant with an error is marked.
export function VariantTabs({
  count,
  max,
  refused,
  settings,
  render,
  onAdd,
  onRemove,
}: {
  count: number
  /** The most Variants the Channel's contract takes. */
  max: number
  /** The places of the Variants that hold an error. */
  refused: readonly number[]
  settings: ReactNode
  render: (index: number) => ReactNode
  onAdd: () => void
  onRemove: (index: number) => void
}) {
  const { t } = useTranslation()
  const [active, setActive] = useState(0)
  const shown = Math.min(active, count - 1)
  const addRef = useRef<HTMLButtonElement>(null)
  const removeRef = useRef<HTMLButtonElement>(null)
  // Add and Remove stay in the focus they were pressed with (docs/standards/ui.md, "Forms and
  // validation"): Add is mounted anew as the tabs come and go, and Remove leaves with them, when
  // Add takes the focus.
  const add = (
    <AddRowButton
      ref={addRef}
      size="compact-sm"
      leftSection={<Icon icon={IconPlus} />}
      limitReason={
        count >= max ? t(($) => $.broadcasts.splitTest.limitReached, { limit: max }) : undefined
      }
      onAdd={() => {
        flushSync(() => {
          onAdd()
          setActive(count)
        })
        addRef.current?.focus()
      }}
    >
      {t(($) => $.broadcasts.splitTest.addVariant)}
    </AddRowButton>
  )
  if (count === 1) {
    return (
      <Stack>
        {render(0)}
        <Group>{add}</Group>
      </Stack>
    )
  }
  return (
    <Stack>
      {settings}
      <Tabs value={String(shown)} onChange={(value) => setActive(Number(value))}>
        <Group justify="space-between" align="center">
          <Tabs.List>
            {range(count).map((index) => (
              <Tabs.Tab key={index} value={String(index)}>
                <Indicator color="red" disabled={!refused.includes(index)} offset={-4}>
                  {t(($) => $.broadcasts.splitTest.variant, { letter: variantLetter(index) })}
                </Indicator>
              </Tabs.Tab>
            ))}
          </Tabs.List>
          <Group gap="xs">
            <Button
              ref={removeRef}
              variant="default"
              size="compact-sm"
              leftSection={<Icon icon={IconTrash} />}
              onClick={() => {
                flushSync(() => {
                  onRemove(shown)
                  setActive(Math.max(shown - 1, 0))
                })
                const next = removeRef.current ?? addRef.current
                next?.focus()
              }}
            >
              {t(($) => $.broadcasts.splitTest.removeVariant, { letter: variantLetter(shown) })}
            </Button>
            {add}
          </Group>
        </Group>
        {range(count).map((index) => (
          <Tabs.Panel key={index} value={String(index)} pt="md">
            {render(index)}
          </Tabs.Panel>
        ))}
      </Tabs>
    </Stack>
  )
}
