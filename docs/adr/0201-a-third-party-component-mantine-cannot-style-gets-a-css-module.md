---
status: accepted
build: done
---

# A third-party component Mantine cannot style gets a CSS module

> **Amended by [[0218-an-email-is-written-in-blocknote-and-rendered-to-html-in-go]]:** the Inspector goes with `@react-email/editor`; BlockNote's
> editor takes one rule of a CSS module for the app's font, under the same rule.

> Amends `CODING_STANDARDS.md` ("No custom CSS") and [[0040-email-content-is-html-authored-in-an-embedded-editor]]:
> the message editor shows its Inspector.

The frontend has no CSS of its own: it is styled through Mantine's props and theme, and `check:css`
refused any tracked stylesheet. The message editor (`@react-email/editor`, ADR 0040) ships an
Inspector, a panel with the styles of the email and of the block or text selected, and its
documentation places it as a child of `EmailEditor` laid out with classes: the editable area grows,
the Inspector keeps its width. Neither component takes Mantine props, so without a class the layout
took Mantine props bent to the purpose (`Group grow` with `preventGrowOverflow={false}`, a `Box`
wrapper through `asChild`) and the Inspector's native inputs drew dark in the app's dark scheme,
which a theme override of `Paper` had to correct.

## Decisions

1. **A third-party component that takes no Mantine props, and whose documentation styles it with a
   class, gets a CSS module** next to the one component that renders it
   (`src/components/<Component>.module.css`), the way Mantine documents CSS modules. Its classes are imported by name, as Vite exports them, and
   typed by a sibling `<Component>.module.d.css.ts` (`allowArbitraryExtensions`): Vite's own type is
   an index signature, which `noUncheckedIndexedAccess` turns into `string | undefined`. The module holds
   only what no Mantine prop and no variable of the library can set, with Mantine's CSS variables
   for colors and spacing.
2. **What a component expects from its host app, its module supplies for that component only.**
   A component can leave styles to the app it runs in: a CSS framework's utility classes in its
   markup, or that framework's reset of native inputs. The framework does not come into the app.
   The module defines each class the markup uses, scoped under the component's own class
   (`.root :global(.<class>)`) and with the values the component was designed with rather than
   Mantine's, and the reset through the component's documented styling hooks; it says what it
   supplies and why, and the list is checked against the markup when the component is upgraded.
   The editor's Inspector is the first: its pickers carry Tailwind classes (`flex`, `gap-1`) and
   its number and color controls expect Preflight to strip the inputs inside their frame.
3. **The exception is listed, not open.** The component goes into `allowedFor` of
   `react/forbid-component-props` (`oxlint.config.ts`); `className` stays refused on every other
   component and on DOM elements, the import of a module is allowed only from its own directory
   (`no-restricted-imports`), and `check:css` refuses a stylesheet outside
   `src/components/*.module.css`. The first entries are `EmailEditor` and `Inspector.Root`
   (`VisualEditor.module.css`).
4. **The editor's preview stays light in both app schemes.** The email is seen on white, so the
   editor's `--re-*` variables, which its menus and Inspector read, point at Mantine's fixed light
   colors (`src/editorCssVariables.ts`) instead of the scheme's body and text colors. They stay on
   the root through the theme's resolver: the slash command menu renders into `document.body`,
   outside any class on the editor.
5. **The Inspector's inputs are named by a patch until the editor names them.** Its controls carry no
   accessible name: a row's label is a `<label>` tied to nothing, and a side's or corner's input
   shows only an icon, which fails the accessibility check of every page with the editor (rule 17).
   `patches/@react-email__editor@1.8.14.patch` names each control by its row's label
   (`aria-labelledby`) and each side's and corner's input by its side ("Padding top", "Border left
   width"). It is dropped once the editor ships the fix.
