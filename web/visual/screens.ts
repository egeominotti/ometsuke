/* The screens the identity check compares with their mockups, in both themes. Each screen task
   appends its row. `mockup` is the dark file; the light reference is its `Light` twin, and the
   viewport is the board size of the file in canvas.json. */

export type ScreenCase = {
  /** A file of docs/design/mockups, such as `Main.dc.html`. */
  mockup: string
  /** The route in the fixtures build. */
  path: string
  /** Overrides of the mockup's `data-props`. */
  props?: Record<string, unknown>
}

export const screens: ScreenCase[] = [
  { mockup: 'Topbar.dc.html', path: '/__board/topbar' },
  { mockup: 'Sidebar.dc.html', path: '/__board/sidebar' },
  // The selected entry is the first of fixtures/ledger-events.ts.
  { mockup: 'Events.dc.html', path: '/events?entry=entry-01' },
]
