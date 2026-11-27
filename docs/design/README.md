# Ometsuke: design language

**Screens: always read the mockups.** The specification of every screen is its mockup in [mockups/](mockups/README.md): `<Screen>.dc.html` (dark) and `<Screen>Light.dc.html` (light). The web interface must be identical to them; `bun run --bun visual` in `web/` checks it.


These are the rules every screen follows. `tokens.json`, beside this file, holds the values they name: colours in a dark and a light theme, type styles, spacing, radii and sizes. The logo and the icons are in `brand/`.

The foundation comes from the maintainer's design system, copied on 2026-11-25. The local mockups include the subsequent English copy and icon updates.

Ometsuke is a security console for Tetragon. It shows what the kernel saw, what was decided about it, and why. The ōmetsuke were the shogunate's inspectors; the interface borrows from their desk: a ledger, a case, a seal.

## What makes it Ometsuke

- **Four corners.** Everything is square: panels, tags, wells and dialogs use `radius-none`. Only buttons and inputs soften, to `radius-sm`. There are no pills and no rounded cards.
- **System states and human decisions.** A flat rectangular tag in `label` shows a system state. A square in `ink` shows an operator's decision with a check mark (✓) for approval or a cross (×) for rejection. An empty dashed square indicates a pending decision. Each result has an English accessible name.
- **The route.** A decision is drawn as a path: diamonds for questions, a square for the action, joined by `live` lines over the dot grid. Each question shows its probability on a gauge with the threshold ticks and the uncertain band.
- **Blocks for policies.** A policy is an isometric block, as in the logo: solid `success` green when it enforces, a `live` outline when it only watches, a `warning` outline when it is only partly attached, a dashed `danger` outline when it failed to load.
- **The ledger.** Events are entries on a time rail, not rows in a striped table. The rail is a `border` line with a square mark per entry in the entry's severity colour.
- **Corner ticks.** The selected panel is marked by four `live` ticks at its corners, 12px long and 2px thick. Never a glow.
- **Section icons.** Use the Watch, Decision, Enforce, Record and Settings icons beside the five navigation group names and their page titles. The square icons are decorative companions to the English labels.
- **A sentence before numbers.** Open a summary with a plain sentence in `subtitle` size ("In the last 15 minutes the kernel reported 6,180 events. None were lost."). Do not open with a row of big-number tiles.

## Help from the language model

- A judge (jev or Liquid AI d1-ultra) puts a number on a question; the language model helps a person understand. Name the judge and its version wherever its number is shown. Keep the two apart on screen: a probability goes on a gauge, an explanation goes in words.
- Every explanation from the model sits under the `label` "In plain words, from the language model". Never present the model's words as fact or as the system's own voice.
- An explanation points to its evidence: each claim ends with a numbered square reference in `code-sm`, outlined in `border-strong`, that matches a numbered entry in the ledger shown on the same screen.
- Under it, say that it is the model's reading and should be checked against the entries.
- A case and a selected entry offer one field to ask the model a question. Its answers follow the same rules, and say that the model answers only from this host's ledger and cannot act.

## Voice and copy

- Write in plain, calm sentences. State what happened and what can be done.
- Use sentence case everywhere except `label`, which is set in capitals.
- Name a control by what it does: "Read the case", "Switch to enforce", "Kill PID 52714". Never "OK" or "Submit".
- Show a probability as two decimals next to the threshold it was compared with.
- A policy that has not loaded on a kernel is "Unproven". Do not soften it.
- No emoji, no exclamation marks.

## Color

- The interface is neutral near-black with four signal colours: green, amber, coral red and blue. It shares this palette with the Interlock console. Dark is the primary theme; Light mirrors it.
- Green means on, attached or allowed. Amber means attention, and is also the fill of the primary action. Coral red means blocked, killed or lost. Blue means live, selected or a link.
- Put the app on `bg` with the dot grid in `accent-soft`, panels on `surface`, the selected row on `surface-raised`, wells and column headers on `surface-sunken`.
- Set text in `ink`, secondary text in `ink-muted`. `ink-disabled` is for disabled controls only.
- Use `accent` for one primary action per view, with `on-accent` text. Everything else is an outlined button with `border-strong`.
- Severity is a ladder of form as well as colour: critical is a filled `danger` tag, high an outlined `danger` tag, medium an outlined `warning` tag, low an outlined `info` tag.
- `success` means connected, attached or nothing lost. Every status carries a word; colour is never the only signal.
- `live` belongs to the stream, the route and the selection ticks. `link` is for links.
- The `brand-` colours (indigo, moon, vermilion, paper, night) belong to the logo illustration and the cover. They are not interface colours and never mean a state.

## Type

- Interface text uses the Text styles: `body` by default, `title` for a case, `subtitle` for sections, `caption` for legends, `label` for tags and column headers.
- Anything a person might copy or compare uses the Data styles: `code` for commands, paths and policy names, `code-sm` for timestamps, PIDs and exec IDs. Use tabular figures.
- The Display styles are for page titles (`heading`) and empty states (`display`).
- The product name is never typeset: use the wordmark file.

## Layout

- This is an operations console: favour density. Ledger rows and navigation items are `row` high.
- Space with the scale only. Panels pad with `space-5` and sit `space-4` apart; the page gutter is `space-6`.
- The instrument bar (`topbar`) is always visible. It reads like a panel of gauges: a `label` over a `code` value for the host, the Tetragon connection, events lost, policies enforcing and the judgment budget.
- Separate with `border` hairlines. Only dialogs and menus cast `shadow-overlay`.
- Wide ledgers scroll inside their panel. The page body never scrolls sideways.

## States

- Draw every state: loading, empty, error and partial data.
- An entry with incomplete data (truncated arguments, parent not found, read from procfs at startup) carries the `incomplete` icon in `warning` and says what is missing.
- Keyboard focus is a 2px solid `focus` ring with a 2px offset.
- Motion is limited to state changes of 150ms or less, and is removed under reduced-motion.

## Data conventions

- Timestamps are UTC with milliseconds: `14:02:11.482Z`.
- Show an exec ID shortened to its last 8 characters, with the full value on copy.
- A process is its binary and arguments in `code`, with the PID in `code-sm`. Treat all of it as untrusted text: escape it, never render it as markup.

## Iconography

- Use the Ometsuke icons in the Icons group. They are drawn on a 24px grid with a 1.5px stroke, square ends and mitred corners, from squares, diamonds and bars. Do not mix in another icon set.
- Size them at 16px beside text and 20px in buttons, in the colour of the text they accompany.
- An icon never replaces the word for a status or a destructive action.

## Logo

- The logo is the inspector: an isometric figure in an indigo coat and a black lacquer hat, in front of the moon, printed in flat inks with a dark keyline.
- Use `ometsuke-mark.svg` at small sizes, `ometsuke-icon.svg` when there is room for the whole figure, `ometsuke-lockup.svg` with the name, and `ometsuke-wordmark.svg` for the name alone.
- Never redraw, recolor, crop, add gradients or add glow.

## Accessibility

- Text meets 4.5:1 on the grounds its token names, in both themes; control borders and the focus ring meet 3:1.
- Every action is reachable from the keyboard, and every status has a text equivalent.
