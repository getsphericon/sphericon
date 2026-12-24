/* oxlint-disable react/forbid-component-props, react/jsx-no-literals, typescript/consistent-type-assertions, typescript/no-unsafe-type-assertion -- a throwaway prototype, never merged */
// PROTOTYPE — throwaway (getsphericon/sphericon#3047). Three editors of one Site message, switched with
// ?variant=A|B|C on this route, over one draft in memory: nothing is saved or sent.
import {
  ActionIcon,
  Box,
  Checkbox,
  Divider,
  Group,
  Paper,
  Select,
  Text,
  Title,
} from '@mantine/core'
import { useHotkeys } from '@mantine/hooks'
import { IconArrowLeft, IconArrowRight } from '@tabler/icons-react'
import { useState } from 'react'

import { CodeBlock } from '../../components/CodeBlock.tsx'
import { Icon } from '../../components/Icon.tsx'
import { Route } from '../../routes/workspaces/$workspaceId/prototype/site-broadcast.tsx'
import { scenarios } from './model.ts'
import type { Draft, EditorProps, Scenario } from './model.ts'
import { VariantA } from './VariantA.tsx'
import { VariantB } from './VariantB.tsx'
import { VariantC } from './VariantC.tsx'

const variants = [
  { key: 'A', name: 'Checklist, as SMS and Telegram', Editor: VariantA },
  { key: 'B', name: 'Canvas, as an On-site form', Editor: VariantB },
  { key: 'C', name: 'Both places side by side', Editor: VariantC },
] as const

export function PrototypeSiteBroadcast() {
  const { variant = 'A', scenario = 'offer' } = Route.useSearch()
  const navigate = Route.useNavigate()
  const [draft, setDraft] = useState<Draft>(scenarios[scenario])
  const [inboxSeen, setInboxSeen] = useState(false)
  const [placement, setPlacement] = useState(true)
  const at = variants.findIndex(({ key }) => key === variant)
  const current = variants[at] ?? variants[0]
  const go = (step: number) => {
    const next = variants[(at + step + variants.length) % variants.length] ?? variants[0]
    void navigate({ search: { variant: next.key, scenario }, replace: true })
  }
  // Skips inputs, textareas and selects by default.
  useHotkeys([
    ['ArrowLeft', () => go(-1)],
    ['ArrowRight', () => go(1)],
  ])
  const props: EditorProps = {
    draft,
    set: (change) => setDraft((value) => ({ ...value, ...change })),
    site: { inboxSeen, placements: placement ? ['courses-top'] : [] },
  }
  return (
    <Box pb={140}>
      <Title mb="md">Site broadcast</Title>
      <current.Editor key={`${current.key}-${scenario}`} {...props} />
      <Divider my="xl" label="Prototype: the draft both places read" />
      <CodeBlock>{JSON.stringify(draft, null, 2)}</CodeBlock>
      {import.meta.env.DEV && (
        <Paper
          shadow="xl"
          radius="xl"
          px="lg"
          py="xs"
          bg="dark.8"
          c="white"
          style={{
            position: 'fixed',
            bottom: 16,
            left: '50%',
            transform: 'translateX(-50%)',
            zIndex: 150,
          }}
        >
          <Group gap="md" wrap="nowrap">
            <ActionIcon
              variant="white"
              color="dark"
              aria-label="Previous variant"
              onClick={() => go(-1)}
            >
              <Icon icon={IconArrowLeft} />
            </ActionIcon>
            <Text size="sm" fw="bold" miw={270} ta="center">
              {current.key} ({current.name})
            </Text>
            <ActionIcon
              variant="white"
              color="dark"
              aria-label="Next variant"
              onClick={() => go(1)}
            >
              <Icon icon={IconArrowRight} />
            </ActionIcon>
            <Select
              size="xs"
              w={190}
              aria-label="Scenario"
              allowDeselect={false}
              value={scenario}
              data={[
                { value: 'blank', label: 'Start from nothing' },
                { value: 'offer', label: 'Offer with a deadline' },
                { value: 'announcement', label: 'Announcement' },
                { value: 'long', label: 'Long text in a bar' },
              ]}
              onChange={(value) => {
                const next = value as Scenario
                void navigate({ search: { variant: current.key, scenario: next }, replace: true })
                setDraft(scenarios[next])
              }}
            />
            <Checkbox
              size="xs"
              label="Site shows an Inbox"
              checked={inboxSeen}
              onChange={(e) => setInboxSeen(e.currentTarget.checked)}
            />
            <Checkbox
              size="xs"
              label="Page has courses-top"
              checked={placement}
              onChange={(e) => setPlacement(e.currentTarget.checked)}
            />
          </Group>
        </Paper>
      )}
    </Box>
  )
}
