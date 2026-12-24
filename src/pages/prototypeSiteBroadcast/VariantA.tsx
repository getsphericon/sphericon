/* oxlint-disable max-params, no-nested-ternary, react/jsx-no-literals, typescript/no-non-null-assertion -- a throwaway prototype, never merged */
// PROTOTYPE — throwaway (getsphericon/sphericon#3047). A: the editor SMS and Telegram have today, a
// checklist over the fields, with the Preview and the Test send behind buttons.
import {
  Accordion,
  Button,
  Checkbox,
  Group,
  Modal,
  Popover,
  SegmentedControl,
  Stack,
  Tabs,
  Text,
  TextInput,
  ThemeIcon,
} from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconAlertTriangle, IconCheck } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useState } from 'react'

import { Icon } from '../../components/Icon.tsx'
import { checksOf, endText, people, placesText } from './model.ts'
import type { Check, EditorProps } from './model.ts'
import {
  Checks,
  ContentFields,
  EndFields,
  FormatFields,
  InboxItemView,
  InboxNote,
  PageRuleFields,
  PersonSelect,
  ReviewModal,
  SitePage,
  slotsOf,
} from './parts.tsx'

export function VariantA({ draft, set, site }: EditorProps) {
  const [review, reviewing] = useDisclosure()
  const checks = checksOf(draft, site)
  const row = (
    value: string,
    label: string,
    summary: string,
    done: boolean,
    panel: ReactNode,
    about: Check['about'][] = [],
  ) => {
    const warn = checks.some((check) => about.includes(check.about))
    return (
      <Accordion.Item key={value} value={value}>
        <Accordion.Control px="sm">
          <Group wrap="nowrap" gap="xs">
            <ThemeIcon
              size="sm"
              radius="xl"
              variant="light"
              color={warn ? 'orange' : done ? 'teal' : 'gray'}
            >
              {warn ? (
                <Icon icon={IconAlertTriangle} size={12} />
              ) : done ? (
                <Icon icon={IconCheck} size={12} />
              ) : null}
            </ThemeIcon>
            <Text size="sm" fw="bold" w={70}>
              {label}
            </Text>
            <Text size="sm" truncate {...(!done && { c: 'dimmed' })}>
              {summary}
            </Text>
          </Group>
        </Accordion.Control>
        <Accordion.Panel>
          <Stack gap="sm">{panel}</Stack>
        </Accordion.Panel>
      </Accordion.Item>
    )
  }
  return (
    <Stack>
      <Accordion variant="contained">
        {row(
          'name',
          'Name',
          draft.name || 'Only you see it',
          draft.name !== '',
          <TextInput
            label="Name"
            value={draft.name}
            onChange={(e) => set({ name: e.currentTarget.value })}
          />,
        )}
        {row(
          'to',
          'To',
          'Active learners',
          true,
          <Text size="sm">The audience, as on every Channel.</Text>,
        )}
        {row(
          'where',
          'Where',
          placesText(draft),
          draft.display || draft.inbox,
          <>
            <Checkbox
              label="On a page of the site"
              checked={draft.display}
              onChange={(e) => set({ display: e.currentTarget.checked })}
            />
            {draft.display && (
              <Stack gap="sm" pl="xl">
                <FormatFields draft={draft} set={set} />
                <PageRuleFields draft={draft} set={set} />
              </Stack>
            )}
            <Checkbox
              label="In the Inbox on the site"
              checked={draft.inbox}
              onChange={(e) => set({ inbox: e.currentTarget.checked })}
            />
            <Checks draft={draft} site={site} about={['display', 'inbox']} />
          </>,
          ['display', 'inbox'],
        )}
        {row(
          'end',
          'Ends',
          endText(draft),
          true,
          <>
            <EndFields draft={draft} set={set} />
            <Text size="xs" c="dimmed">
              People do not see when it ends. If the offer has a deadline, write it in the text.
            </Text>
          </>,
        )}
        {row(
          'send',
          'Send',
          'Now',
          true,
          <Text size="sm">Now or at a time, as on every Channel.</Text>,
        )}
      </Accordion>
      <ContentFields draft={draft} set={set} />
      <Checks draft={draft} site={site} about={['content']} />
      <Group justify="space-between">
        <Button variant="default">Save</Button>
        <Group>
          <PreviewButton draft={draft} site={site} />
          <Popover width={360} position="top-end">
            <Popover.Target>
              <Button variant="default">Test send</Button>
            </Popover.Target>
            <Popover.Dropdown>
              <Stack gap="xs">
                <TextInput
                  label="Contact"
                  description="It appears on your site for this person only. Sign in there as them."
                  defaultValue="maya@brightpath.example"
                />
                <Button size="compact-sm">Send test</Button>
              </Stack>
            </Popover.Dropdown>
          </Popover>
          <Button onClick={reviewing.open}>Send</Button>
        </Group>
      </Group>
      <ReviewModal draft={draft} site={site} opened={review} onClose={reviewing.close} />
    </Stack>
  )
}

function PreviewButton({ draft, site }: Pick<EditorProps, 'draft' | 'site'>) {
  const [opened, { open, close }] = useDisclosure()
  const [who, setWho] = useState('maya')
  const [device, setDevice] = useState('desktop')
  const person = people.find(({ key }) => key === who) ?? people[0]!
  const slots = slotsOf(draft, person)
  return (
    <>
      <Button variant="default" onClick={open}>
        Preview
      </Button>
      <Modal opened={opened} onClose={close} title="Preview" size="xl">
        <Tabs defaultValue="page">
          <Tabs.List mb="sm">
            <Tabs.Tab value="page">On a page</Tabs.Tab>
            <Tabs.Tab value="inbox">In the Inbox</Tabs.Tab>
          </Tabs.List>
          <Group mb="sm" align="end">
            <PersonSelect value={who} onChange={setWho} />
            <SegmentedControl
              size="xs"
              value={device}
              onChange={setDevice}
              data={[
                { value: 'desktop', label: 'Desktop' },
                { value: 'phone', label: 'Phone' },
              ]}
            />
          </Group>
          <Tabs.Panel value="page">
            <SitePage
              draft={draft}
              slots={slots}
              site={site}
              phone={device === 'phone'}
              height={560}
            />
          </Tabs.Panel>
          <Tabs.Panel value="inbox">
            <Stack>
              <InboxItemView draft={draft} slots={slots} />
              <InboxNote />
            </Stack>
          </Tabs.Panel>
        </Tabs>
      </Modal>
    </>
  )
}
