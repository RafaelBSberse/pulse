# Design system

Pulso is open while someone is playing or singing. The interface should be easy to read from a
music stand and otherwise stay out of the way.

Tokens live in `web/src/tokens.css`, components in `web/src/styles.css`. Views use those classes
and tokens and do not define their own colours.

## Decisions

| Topic | Decision | Why |
|---|---|---|
| Theme | Dark only. The light theme that followed the OS was removed. | One calm look, chosen for practice sessions. |
| Surfaces | Cool graphite: `--bg` `#121416`, `--surface` `#181b1e`, `--surface-2` `#20252a`. | No pure black, no warm cast. |
| Text | `--fg` `#d8dde2`, `--muted` `#a9b2bb`. Never pure white. | Less glare, and 7:1 or better on every surface text sits on. |
| Accent | One desaturated steel blue, `#91b1c9`. | Marks the main action, focus and progress without shouting. |
| State colours | Soft green, amber and red, only for state. | Colour always means something. |
| Type | System font stack; weights 400, 500, 600; nothing under 13px (11px only on tabs below 360px). | Works offline and under the server's CSP, no font download. |
| Figures | Tabular numbers on timers, BPM and stats. | Digits do not jump while counting. |
| Spacing | 4, 8, 12, 16, 24, 32, 48. | |
| Radius | 8px controls, 12px containers, pill for status. | |
| Shadow | Only on the floating "session running" bar. | Hierarchy comes from surface tone and hairlines. |
| Motion | 140ms colour transitions; all motion off with `prefers-reduced-motion`. | Nothing moves unless the user did something (or the metronome is ticking). |

## Patterns

- **One filled button per area.** Everything else is tonal (`.btn`), `ghost`, or `bad`.
- **Selection is quiet:** `.seg` and `.btn.toggle` use a tone change plus an accent edge, not a solid fill.
- **Lists are grouped:** `.group` holds rows divided by hairlines, instead of one card per item.
- **Touch targets** are at least 44px (40px in the desktop sidebar, 38px segments inside a 46px track).
- **Layout:** `.page` (44rem) for reading, `.page.wide` (64rem) with `.cols` for Today and Metronome.
  Bottom tabs under 900px, sidebar from 900px.
- **States:** `.loading` skeleton, `.empty` for first use, `p.err` and `.banner` for problems.
