/* oxlint-disable react/forbid-component-props, react/jsx-no-literals, react/only-export-components, typescript/consistent-type-assertions, typescript/no-unsafe-type-assertion -- a throwaway prototype, never merged */
// PROTOTYPE — throwaway (getsphericon/sphericon#3047). What the three editors share: the drawn
// message, the page around it, the settings' inputs and the review. Layouts are each editor's own.
import {
  Alert,
  Anchor,
  Box,
  Button,
  CloseButton,
  Code,
  Group,
  Image,
  Mark,
  Menu,
  Modal,
  Overlay,
  NumberInput,
  Paper,
  Radio,
  Select,
  SimpleGrid,
  Stack,
  Table,
  Text,
  TextInput,
  Textarea,
} from '@mantine/core'
import { useElementSize } from '@mantine/hooks'
import type { CSSProperties, ReactNode } from 'react'

import { checksOf, endText, people, placesText, render, tags } from './model.ts'
import type { Check, Draft, EditorProps, Format, Person, Site } from './model.ts'

export function Rendered({ source, person }: { source: string; person: Person }) {
  return render(source, person).map((piece, i) =>
    piece.missing ? (
      // oxlint-disable-next-line react/no-array-index-key -- prototype
      <Mark key={i} color="orange" title="This Contact has no value: the text has a gap here">
        {`‹no ${piece.text}›`}
      </Mark>
    ) : (
      piece.text
    ),
  )
}

export interface Slots {
  title: ReactNode
  text: ReactNode
  button: ReactNode
}

export function slotsOf(draft: Draft, person: Person): Slots {
  return {
    title: draft.title ? (
      <Rendered source={draft.title} person={person} />
    ) : (
      <Text span inherit c="dimmed">
        Title
      </Text>
    ),
    text: <Rendered source={draft.text} person={person} />,
    button: draft.button ? <Button size="compact-sm">{draft.button}</Button> : null,
  }
}

const OptOut = () => (
  <Anchor size="xs" c="dimmed" component="span">
    Stop these messages
  </Anchor>
)

export function DisplayView({
  format,
  draft,
  slots,
}: {
  format: Format
  draft: Draft
  slots: Slots
}) {
  const close = (
    <CloseButton size="sm" aria-label="Close" style={{ position: 'absolute', top: 6, right: 6 }} />
  )
  if (format === 'bar') {
    return (
      <Paper radius={0} shadow="sm" p="xs" pr={40} pos="relative" bg="indigo.0" data-display>
        {close}
        <Group justify="center" gap="sm">
          <Text size="sm" fw="bold" component="div">
            {slots.title}
          </Text>
          <Text size="sm" component="div">
            {slots.text}
          </Text>
          {slots.button}
          <OptOut />
        </Group>
      </Paper>
    )
  }
  return (
    <Paper
      withBorder
      shadow={format === 'embedded' ? 'none' : 'lg'}
      p="md"
      pos="relative"
      bg="white"
      data-display
    >
      {close}
      <Stack gap="xs">
        {draft.image && <Image src={draft.image} alt={draft.imageAlt} radius="sm" mah={140} />}
        <Text fw="bold" pr={24} component="div">
          {slots.title}
        </Text>
        <Text size="sm" component="div">
          {slots.text}
        </Text>
        <Group justify="space-between">
          {slots.button ?? <span />}
          <OptOut />
        </Group>
      </Stack>
    </Paper>
  )
}

const where: Record<Exclude<Format, 'embedded'>, CSSProperties> = {
  popup: {
    inset: 0,
    display: 'grid',
    placeItems: 'center',
    padding: 16,
  },
  'slide-in': { right: 16, bottom: 16, width: 'min(340px, calc(100% - 32px))' },
  bar: { left: 0, right: 0, top: 48 },
}

// A page of the customer's site at its own width, scaled into the space the editor has for it.
export function SitePage({
  draft,
  slots,
  site,
  phone,
  height,
}: {
  draft: Draft
  slots: Slots
  site: Site
  phone: boolean
  height: number
}) {
  const { ref, width } = useElementSize()
  const page = phone ? 375 : 960
  const scale = width ? Math.min(1, width / page) : 1
  const missing = draft.format === 'embedded' && !site.placements.includes(draft.placement.trim())
  const view = <DisplayView format={draft.format} draft={draft} slots={slots} />
  return (
    <Box ref={ref} w="100%" h={height * scale}>
      <Box
        mx={phone && scale === 1 ? 'auto' : 0}
        style={{
          width: page,
          height,
          transform: `scale(${scale})`,
          transformOrigin: 'top left',
          position: 'relative',
          overflow: 'hidden',
          background: 'white',
          color: 'black',
          border: '1px solid var(--mantine-color-default-border)',
          borderRadius: 8,
        }}
      >
        <Group h={48} px="md" justify="space-between" bg="gray.1">
          <Text fw="bold">Brightpath</Text>
          <Text size="sm" c="dimmed">
            Courses · Cart
          </Text>
        </Group>
        <Stack p="md">
          {draft.display && draft.format === 'embedded' && !missing && view}
          {draft.display && draft.format === 'embedded' && missing && (
            <Alert color="orange" title="Nothing shows here">
              {draft.placement.trim() ? (
                <>
                  The site has no element with{' '}
                  <Code>data-sphericon-placement="{draft.placement.trim()}"</Code>.
                </>
              ) : (
                'The Display has no Placement to go into.'
              )}
            </Alert>
          )}
          <Text fw="bold" size="xl">
            Courses
          </Text>
          <SimpleGrid cols={phone ? 1 : 3}>
            {['SQL for analysts', 'Statistics', 'Python for everyone'].map((course) => (
              <Paper key={course} withBorder p="md" h={130} bg="white">
                <Box h={50} bg="gray.2" mb="xs" />
                <Text size="sm">{course}</Text>
              </Paper>
            ))}
          </SimpleGrid>
        </Stack>
        {draft.display && draft.format !== 'embedded' && (
          <Box pos="absolute" style={where[draft.format]}>
            {draft.format === 'popup' ? (
              <>
                <Overlay backgroundOpacity={0.45} zIndex={0} />
                <Box maw={420} w="100%" pos="relative">
                  {view}
                </Box>
              </>
            ) : (
              view
            )}
          </Box>
        )}
      </Box>
    </Box>
  )
}

// The site draws its own Inbox (ADR 0367): the console can show what the site receives, not its look.
export function InboxItemView({ draft, slots }: { draft: Draft; slots: Slots }) {
  return (
    <Paper withBorder p="md">
      <Stack gap="xs">
        <Text fw="bold" component="div">
          ● {slots.title}
        </Text>
        <Text size="sm" component="div">
          {slots.text}
        </Text>
        <Group justify="space-between">
          {draft.button ? (
            <Text size="sm" td="underline">
              {draft.button}
            </Text>
          ) : (
            <span />
          )}
          <OptOut />
        </Group>
      </Stack>
    </Paper>
  )
}

export function InboxNote() {
  return (
    <Text size="xs" c="dimmed">
      Your site draws its own Inbox. This is the content it receives, not how it looks there.
    </Text>
  )
}

export function Checks({
  draft,
  site,
  about,
}: {
  draft: Draft
  site: Site
  about?: Check['about'][]
}) {
  const checks = checksOf(draft, site).filter((check) => !about || about.includes(check.about))
  return checks.map((check) => (
    <Alert key={check.key} p="xs" color={check.level === 'error' ? 'red' : 'orange'}>
      {check.text}
    </Alert>
  ))
}

export function PersonSelect({
  value,
  onChange,
}: {
  value: string
  onChange: (key: string) => void
}) {
  return (
    <Select
      label="Preview as"
      size="xs"
      w={200}
      allowDeselect={false}
      data={people.map(({ key, label }) => ({ value: key, label }))}
      value={value}
      onChange={(key) => onChange(key ?? 'maya')}
    />
  )
}

export function TagMenu({ onInsert }: { onInsert: (tag: string) => void }) {
  return (
    <Menu>
      <Menu.Target>
        <Button size="compact-sm" variant="default">
          Merge tag
        </Button>
      </Menu.Target>
      <Menu.Dropdown>
        {tags.map((tag) => (
          <Menu.Item key={tag} onClick={() => onInsert(`{{ ${tag} }}`)}>
            {tag}
          </Menu.Item>
        ))}
        <Menu.Divider />
        <Menu.Item onClick={() => onInsert('{{ first_name | default: "there" }}')}>
          first_name, with a default
        </Menu.Item>
      </Menu.Dropdown>
    </Menu>
  )
}

export function ContentFields({ draft, set }: Pick<EditorProps, 'draft' | 'set'>) {
  return (
    <Stack gap="sm">
      <Group justify="flex-end">
        <TagMenu onInsert={(tag) => set({ text: draft.text + tag })} />
      </Group>
      <TextInput
        label="Title"
        withAsterisk
        value={draft.title}
        onChange={(e) => set({ title: e.currentTarget.value })}
      />
      <Textarea
        label="Text"
        autosize
        minRows={3}
        value={draft.text}
        onChange={(e) => set({ text: e.currentTarget.value })}
      />
      <TextInput
        label="Image"
        placeholder="https://"
        value={draft.image}
        onChange={(e) => set({ image: e.currentTarget.value })}
      />
      {draft.image && (
        <TextInput
          label="Alternative text"
          value={draft.imageAlt}
          onChange={(e) => set({ imageAlt: e.currentTarget.value })}
        />
      )}
      <Group grow align="start">
        <TextInput
          label="Button"
          value={draft.button}
          onChange={(e) => set({ button: e.currentTarget.value })}
        />
        <TextInput
          label="Link"
          placeholder="https://"
          value={draft.url}
          onChange={(e) => set({ url: e.currentTarget.value })}
        />
      </Group>
    </Stack>
  )
}

export function FormatFields({ draft, set }: Pick<EditorProps, 'draft' | 'set'>) {
  return (
    <>
      <Radio.Group label="Format" value={draft.format} onChange={(value) => set({ format: value })}>
        <Group mt={4}>
          <Radio value="popup" label="Popup" />
          <Radio value="slide-in" label="Slide-in" />
          <Radio value="bar" label="Bar" />
          <Radio value="embedded" label="Embedded" />
        </Group>
      </Radio.Group>
      {draft.format === 'embedded' && (
        <TextInput
          label="Placement"
          description="The name your developer gave to the element on the page."
          value={draft.placement}
          onChange={(e) => set({ placement: e.currentTarget.value })}
        />
      )}
    </>
  )
}

export function PageRuleFields({ draft, set }: Pick<EditorProps, 'draft' | 'set'>) {
  return (
    <>
      <TextInput
        label="Only on pages"
        placeholder="Any page"
        value={draft.include}
        onChange={(e) => set({ include: e.currentTarget.value })}
      />
      <TextInput
        label="Not on pages"
        placeholder="/checkout*"
        value={draft.exclude}
        onChange={(e) => set({ exclude: e.currentTarget.value })}
      />
      <Select
        label="Device"
        allowDeselect={false}
        data={[
          { value: 'all', label: 'Any' },
          { value: 'desktop', label: 'Desktop' },
          { value: 'phone', label: 'Phone' },
        ]}
        value={draft.device}
        onChange={(value) => set({ device: value as Draft['device'] })}
      />
      {(draft.format === 'popup' || draft.format === 'slide-in') && (
        <Select
          label="Open"
          allowDeselect={false}
          data={[
            { value: 'load', label: 'At once' },
            { value: 'delay', label: 'After 30 seconds' },
            { value: 'scroll', label: 'After half of the page' },
            { value: 'exit', label: 'When the person is about to leave' },
          ]}
          value={draft.trigger}
          onChange={(value) => set({ trigger: value as Draft['trigger'] })}
        />
      )}
      <Select
        label="On-site priority"
        description="Against your other messages and forms on the same page."
        allowDeselect={false}
        data={[
          { value: 'high', label: 'High' },
          { value: 'normal', label: 'Normal' },
          { value: 'low', label: 'Low' },
        ]}
        value={draft.priority}
        onChange={(value) => set({ priority: value as Draft['priority'] })}
      />
    </>
  )
}

export function EndFields({ draft, set }: Pick<EditorProps, 'draft' | 'set'>) {
  return (
    <>
      <Radio.Group label="Ends" value={draft.expiry} onChange={(value) => set({ expiry: value })}>
        <Group mt={4}>
          <Radio value="period" label="After a period" />
          <Radio value="date" label="On a date" />
        </Group>
      </Radio.Group>
      {draft.expiry === 'period' ? (
        <NumberInput
          label="Days after it is sent"
          min={1}
          max={365}
          value={draft.days}
          onChange={(value) => set({ days: Number(value) || 1 })}
        />
      ) : (
        <TextInput
          type="date"
          label="Date"
          value={draft.date}
          onChange={(e) => set({ date: e.currentTarget.value })}
        />
      )}
      <Select
        label="Or when the person does this"
        placeholder="Nothing"
        clearable
        data={['Order Completed', 'Course Started']}
        value={draft.endEvent || null}
        onChange={(value) => set({ endEvent: value ?? '' })}
      />
    </>
  )
}

export function ReviewModal({
  draft,
  site,
  opened,
  onClose,
}: {
  draft: Draft
  site: Site
  opened: boolean
  onClose: () => void
}) {
  const checks = checksOf(draft, site)
  const refused = checks.some((check) => check.level === 'error')
  return (
    <Modal opened={opened} onClose={onClose} title="Send this broadcast?" size="lg">
      <Stack>
        <Table>
          <Table.Tbody>
            {[
              ['To', '1,204 people in Active learners'],
              ['They get', '1 message each'],
              ['Seen in', placesText(draft)],
              ['Ends', endText(draft)],
            ].map(([label, value]) => (
              <Table.Tr key={label}>
                <Table.Th w={120}>{label}</Table.Th>
                <Table.Td>{value}</Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
        <Checks draft={draft} site={site} />
        <Text size="sm">
          After it is sent, the content cannot change. Cancel takes it off your site.
        </Text>
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            Back
          </Button>
          <Button disabled={refused} onClick={onClose}>
            Send to 1,204 people
          </Button>
        </Group>
      </Stack>
    </Modal>
  )
}
