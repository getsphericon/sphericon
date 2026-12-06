import { ActionIcon, Affix, Group, Paper, Stack, Text } from '@mantine/core'
import { useHotkeys } from '@mantine/hooks'
import { IconChevronLeft, IconChevronRight } from '@tabler/icons-react'

// PROTOTYPE: the floating bar that flips between the variants of a throwaway design. Mount it only
// under `import.meta.env.DEV`. The arrow keys cycle too; useHotkeys ignores them in inputs.
export function PrototypeSwitcher<K extends string>({
  variants,
  current,
  onChange,
  note,
}: {
  variants: readonly { key: K; name: string }[]
  current: K
  onChange: (key: K) => void
  note?: string | undefined
}) {
  const index = Math.max(
    0,
    variants.findIndex((v) => v.key === current),
  )
  const go = (step: number) => {
    const next = variants[(index + step + variants.length) % variants.length]
    if (next) {
      onChange(next.key)
    }
  }
  useHotkeys([
    ['ArrowLeft', () => go(-1)],
    ['ArrowRight', () => go(1)],
  ])
  const shown = variants[index]
  return (
    <Affix position={{ bottom: 16, left: '50%' }} zIndex={1000}>
      <Paper
        shadow="xl"
        radius="xl"
        px="sm"
        py={6}
        bg="dark.8"
        c="white"
        style={{ transform: 'translateX(-50%)' }}
      >
        <Group gap="xs" wrap="nowrap">
          <ActionIcon
            variant="subtle"
            color="gray.0"
            radius="xl"
            onClick={() => go(-1)}
            aria-label="Previous variant"
          >
            <IconChevronLeft size={16} />
          </ActionIcon>
          <Stack gap={0} align="center" miw={220}>
            <Text size="sm" fw={600}>
              {shown?.key} ({shown?.name}) · {index + 1}/{variants.length}
            </Text>
            {note ? (
              <Text size="xs" c="gray.5">
                {note}
              </Text>
            ) : null}
          </Stack>
          <ActionIcon
            variant="subtle"
            color="gray.0"
            radius="xl"
            onClick={() => go(1)}
            aria-label="Next variant"
          >
            <IconChevronRight size={16} />
          </ActionIcon>
        </Group>
      </Paper>
    </Affix>
  )
}
