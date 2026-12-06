// The Condition builder (react-querybuilder) frames a group and draws the branch lines between its
// rules from its own `--rqb-*` variables, set on `:root` in its stylesheet with fixed colors made for
// a light page. They point at Mantine's scheme-aware variables instead, so a group reads as a panel
// of the app in both schemes. The theme's resolver sets them under
// `:root[data-mantine-color-scheme=...]`, which outranks the library's `:root`, so this takes no CSS
// of ours.
export const queryBuilderVariables = {
  '--rqb-spacing': 'var(--mantine-spacing-xs)',
  '--rqb-branch-indent': 'var(--mantine-spacing-sm)',
  '--rqb-border-color': 'var(--mantine-color-default-border)',
  '--rqb-border-radius': 'var(--mantine-radius-md)',
  '--rqb-background-color': 'var(--mantine-color-default-hover)',
  '--rqb-branch-color': 'var(--mantine-color-dimmed)',
}
