/* oxlint-disable react/forbid-component-props, react/jsx-no-literals -- a throwaway prototype, never merged */
// PROTOTYPE — throwaway (getsphericon/sphericon#3047). B: the On-site form's way (Puck): the page in the
// middle, the text typed in the message itself, the settings of what is selected on the right, and
// a link that opens the draft on the real site.
import {
  Alert,
  Button,
  Grid,
  Group,
  Modal,
  Paper,
  SegmentedControl,
  Stack,
  Switch,
  Tabs,
  Text,
  TextInput,
  Textarea,
  Title,
  Select,
} from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useState } from 'react'

import { people } from './model.ts'
import type { EditorProps } from './model.ts'
import {
  Checks,
  EndFields,
  FormatFields,
  InboxItemView,
  InboxNote,
  PageRuleFields,
  PersonSelect,
  ReviewModal,
  SitePage,
  slotsOf,
  TagMenu,
} from './parts.tsx'
import type { Slots } from './parts.tsx'

export function VariantB({ draft, set, site }: EditorProps) {
  const [tab, setTab] = useState<string | null>('page')
  const [phone, setPhone] = useState(false)
  const [who, setWho] = useState('tags')
  const [review, reviewing] = useDisclosure()
  const [link, linking] = useDisclosure()
  const person = people.find(({ key }) => key === who)
  const typed: Slots = {
    title: (
      <TextInput
        variant="unstyled"
        size="sm"
        aria-label="Title"
        placeholder="Type a title"
        value={draft.title}
        styles={{
          input: {
            fontWeight: 700,
            outline: '1px dashed var(--mantine-color-blue-4)',
            paddingInline: 4,
          },
        }}
        onChange={(e) => set({ title: e.currentTarget.value })}
      />
    ),
    text: (
      <Textarea
        variant="unstyled"
        autosize
        aria-label="Text"
        placeholder="Type the text"
        value={draft.text}
        styles={{ input: { outline: '1px dashed var(--mantine-color-blue-4)', paddingInline: 4 } }}
        onChange={(e) => set({ text: e.currentTarget.value })}
      />
    ),
    button: (
      <TextInput
        size="xs"
        aria-label="Button"
        placeholder="Button"
        value={draft.button}
        styles={{
          input: {
            background: 'var(--mantine-primary-color-filled)',
            color: 'white',
            textAlign: 'center',
          },
        }}
        onChange={(e) => set({ button: e.currentTarget.value })}
      />
    ),
  }
  const slots = person ? slotsOf(draft, person) : typed
  return (
    <Stack>
      <Group justify="space-between" align="end">
        <Group align="end">
          <TextInput
            label="Name"
            w={280}
            value={draft.name}
            onChange={(e) => set({ name: e.currentTarget.value })}
          />
          <Select
            label="To"
            w={220}
            defaultValue="Active learners"
            data={['Active learners', 'All contacts']}
          />
        </Group>
        <Group>
          <Button variant="default">Save</Button>
          <Button variant="default" onClick={linking.open}>
            Preview on your site
          </Button>
          <Button onClick={reviewing.open}>Review and send</Button>
        </Group>
      </Group>
      <Grid>
        <Grid.Col span={8}>
          <Tabs value={tab} onChange={setTab}>
            <Group justify="space-between" mb="sm" align="end">
              <Tabs.List>
                <Tabs.Tab value="page" {...(!draft.display && { c: 'dimmed' })}>
                  On a page{draft.display ? '' : ' (off)'}
                </Tabs.Tab>
                <Tabs.Tab value="inbox" {...(!draft.inbox && { c: 'dimmed' })}>
                  In the Inbox{draft.inbox ? '' : ' (off)'}
                </Tabs.Tab>
              </Tabs.List>
              <SegmentedControl
                size="xs"
                value={who}
                onChange={setWho}
                data={[
                  { value: 'tags', label: 'Edit' },
                  ...people.map(({ key, label }) => ({ value: key, label })),
                ]}
              />
            </Group>
            <Tabs.Panel value="page">
              <Stack>
                <SegmentedControl
                  size="xs"
                  value={phone ? 'phone' : 'desktop'}
                  onChange={(value) => setPhone(value === 'phone')}
                  data={[
                    { value: 'desktop', label: 'Desktop' },
                    { value: 'phone', label: 'Phone' },
                  ]}
                />
                {draft.display ? (
                  <SitePage draft={draft} slots={slots} site={site} phone={phone} height={560} />
                ) : (
                  <Alert>This message does not show on a page. Turn it on at the right.</Alert>
                )}
              </Stack>
            </Tabs.Panel>
            <Tabs.Panel value="inbox">
              {draft.inbox ? (
                <Stack>
                  <InboxItemView draft={draft} slots={slots} />
                  <InboxNote />
                  <Alert p="xs">
                    The text is the same as on the page. A change here changes both.
                  </Alert>
                </Stack>
              ) : (
                <Alert>This message is not kept in the Inbox. Turn it on at the right.</Alert>
              )}
            </Tabs.Panel>
          </Tabs>
        </Grid.Col>
        <Grid.Col span={4}>
          <Paper withBorder p="md">
            <Stack gap="sm">
              {tab === 'page' ? (
                <>
                  <Title order={4}>On a page</Title>
                  <Switch
                    label="Show on a page"
                    checked={draft.display}
                    onChange={(e) => set({ display: e.currentTarget.checked })}
                  />
                  {draft.display && (
                    <>
                      <FormatFields draft={draft} set={set} />
                      <PageRuleFields draft={draft} set={set} />
                    </>
                  )}
                  <Checks draft={draft} site={site} about={['display']} />
                </>
              ) : (
                <>
                  <Title order={4}>In the Inbox</Title>
                  <Switch
                    label="Keep in the Inbox"
                    checked={draft.inbox}
                    onChange={(e) => set({ inbox: e.currentTarget.checked })}
                  />
                  <Checks draft={draft} site={site} about={['inbox']} />
                </>
              )}
              <Title order={4} mt="md">
                Message
              </Title>
              <TagMenu onInsert={(tag) => set({ text: draft.text + tag })} />
              <TextInput
                label="Button link"
                placeholder="https://"
                value={draft.url}
                onChange={(e) => set({ url: e.currentTarget.value })}
              />
              <TextInput
                label="Image"
                placeholder="https://"
                value={draft.image}
                onChange={(e) => set({ image: e.currentTarget.value })}
              />
              <EndFields draft={draft} set={set} />
              <Checks draft={draft} site={site} about={['content']} />
            </Stack>
          </Paper>
        </Grid.Col>
      </Grid>
      <Modal opened={link} onClose={linking.close} title="Preview on your site">
        <Stack>
          <Text size="sm">
            Opens the saved draft on a page of your site, for you only. It sends nothing and records
            nothing.
          </Text>
          <TextInput label="Page" defaultValue="https://brightpath.example/courses" />
          <PersonSelect value={person?.key ?? 'maya'} onChange={setWho} />
          <Text size="xs" c="dimmed">
            It shows the Display. Your site's Inbox does not show a draft.
          </Text>
          <Button onClick={linking.close}>Open the page</Button>
        </Stack>
      </Modal>
      <ReviewModal draft={draft} site={site} opened={review} onClose={reviewing.close} />
    </Stack>
  )
}
