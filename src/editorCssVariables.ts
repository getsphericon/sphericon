// The message editor (@react-email/editor) styles its menus and its Inspector from its own `--re-*`
// variables, and on its own follows the OS scheme. The editor is a preview of the email, which the
// recipient sees on white, so its whole frame (the sheet, the menus over it and the Inspector beside
// it) stays light in both app schemes: the variables point at Mantine's fixed palette, not at its
// scheme-aware `--mantine-color-body`/`-text`. The resolver sets them for both schemes, under
// `:root[data-mantine-color-scheme=...]`, which outranks the library's `:root`, `.dark` and
// `prefers-color-scheme` rules, so this takes no CSS of ours.
export const editorVariables = {
  '--re-bg': 'var(--mantine-color-white)',
  '--re-bg-active': 'var(--mantine-color-gray-1)',
  '--re-bg-hover': 'var(--mantine-color-gray-0)',
  '--re-border': 'var(--mantine-color-gray-3)',
  '--re-separator': 'var(--mantine-color-gray-3)',
  '--re-text': 'var(--mantine-color-black)',
  '--re-text-muted': 'var(--mantine-color-gray-7)',
  '--re-hover': 'var(--mantine-color-gray-0)',
  '--re-active': 'var(--mantine-color-gray-1)',
  '--re-pressed': 'var(--mantine-color-gray-1)',
  '--re-danger': 'var(--mantine-color-red-8)',
  '--re-danger-hover': 'var(--mantine-color-red-0)',
  '--re-tooltip-bg': 'var(--mantine-color-dark-7)',
  '--re-tooltip-text': 'var(--mantine-color-white)',
  '--re-radius': 'var(--mantine-radius-md)',
  '--re-radius-sm': 'var(--mantine-radius-sm)',
  '--re-shadow': 'var(--mantine-shadow-md)',
}
