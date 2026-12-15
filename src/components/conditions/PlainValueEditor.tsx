import { MantineValueEditor } from '@react-querybuilder/mantine'
import type { MantineValueEditorProps } from '@react-querybuilder/mantine'

// PlainValueEditor is the library's Mantine editor of one value, with the form's error under it. The
// library hands `extraProps` to the input it draws, but a select it draws through its own value
// selector, which takes the props of the editor itself.
export function PlainValueEditor({
  error,
  ...props
}: MantineValueEditorProps & { error: string | undefined }) {
  const picks = props.type === 'select' || props.type === 'multiselect'
  const shown = picks ? { error } : { extraProps: { error } }
  return <MantineValueEditor {...props} {...shown} />
}
