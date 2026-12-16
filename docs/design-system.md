# zelo Design System

The UI follows the visual language of the reference screenshots in `docs/ui`
(condominium client portal). All design decisions below are derived from those
screenshots (verified by OCR + pixel sampling).

## Design tokens

Defined as Tailwind v4 theme tokens (`@theme` in `assets/css/input.css`) and
exposed as Tailwind color scales.

Every colour token is a `light-dark(light, dark)` pair, so it follows the
theme the user picked (light, dark or system). Always use a token, never a
fixed colour such as `bg-white`. See
[`tema-claro-escuro.md`](tema-claro-escuro.md) (Portuguese) for how the theme
works and how to add a token.

| Token | Light | Dark | Usage |
|---|---|---|---|
| `chrome-700` | `#3A4B56` | `#CCD4DA` | Topbar background (the topbar stays in the light values, see below) |
| `chrome-500` | `#5E6B76` | `#9AA7B1` | Avatar background, muted chrome accents |
| `chrome-100` | `#E3E7EA` | `#1B2A37` | Sidebar background |
| `chrome-200` | `#D0D6DA` | `#2B3D4C` | Borders, table dividers |
| `canvas` | `#EEEFEF` | `#0C1620` | Default page background |
| `canvas-blue` | `#F2F9FB` | `#0E1B27` | Blue-tinted canvas (dashboard hero) |
| `surface` | `#FFFFFF` | `#14212D` | Cards, inputs, buttons, pagination controls |
| `steel-500` | `#4090C0` | `#5AA5D2` | Primary accent: links, focus rings, outlines |
| `steel-50/100` | `#F0F6FA` / `#DCEAF4` | `#162E40` / `#1A3A50` | Info badges, icon bubbles, hover tints |
| `accent` | `#4090C0` | `#2A6A94` | Solid fill under white text: primary button, logo, stepper |
| `accent-hover` | `#347CA8` | `#235A7E` | Hover state of `accent` |
| `scrim` | `#001020` | `#000A14` | Veil behind the mobile navigation; dark in both themes |
| `ink-900` | `#0B1B2B` | `#E8EEF3` | Headings / primary text (navy in light) |
| `ink-500` | `#55677A` | `#9BB0C0` | Muted / secondary text |

The other steps of the `steel`, `chrome` and `ink` scales follow the same
pattern; their pairs are in `assets/css/input.css`.

`accent` and `steel-500` start with the same light value but differ in the
dark theme: `steel` gets lighter to stay readable on dark surfaces, which
would leave white text with too little contrast, so any solid fill carrying
white text uses `accent` (dark value contrast >= 4.5; in light the two are
identical).

The `ink`, `chrome` and `steel` scales invert in the dark theme (`ink-950` is
near-black in light and near-white in dark). Outside `.topbar`, never put
`text-white` on a fill from these scales: use `text-surface` on an inverted
fill (as `.page-link-current` does), or `accent` for a fill with white text.

Status colors use the Tailwind `green` (approved/used/success), `amber`
(pending/in-process) and `red` (rejected/revoked/error) scales, but the shades
the app uses (`red` 50/100/200/500/600/700/900, `green` 50/100/200/500/700/800,
`amber` 50/100/700) are redefined in `@theme` as light-dark pairs. The light
value is the Tailwind default; the dark value is tuned for dark surfaces.

The topbar is dark in both themes: `.topbar` sets `color-scheme: light`, so
the tokens inside it keep their light values. Printing is always light
(`@media print` forces `color-scheme: light`).

## Layout

- **App shell** — `web/templates/layout.templ`: dark slate topbar (brand, user
  identity, sign out) + light gray sidebar with a "MAIN NAVIGATIONS" group.
  The sidebar is a CSS-only drawer on mobile (`#nav-toggle` checkbox +
  `peer-checked:` — no JavaScript). Related entries are grouped into
  collapsible submenus (native `<details>/<summary>`, no JavaScript); the
  group holding the current page renders open. A group with a single visible
  entry is shown as a plain link.
- **Auth pages** — `AuthShell` in `web/templates/auth.templ`: centered card
  with brand mark; used by login, register, forgot/reset password.
- **Content area** — centered `max-w-6xl` container; pages compose header +
  cards + tables.

## Components (Tailwind `@layer components` in `assets/css/input.css`)

| Class | Purpose |
|---|---|
| `.btn`, `.btn-primary`, `.btn-secondary`, `.btn-ghost`, `.btn-outline`, `.btn-danger`, `.btn-sm`, `.btn-block` | Buttons; primary = `accent` (`#4090C0` in light) |
| `.page-link`, `.page-link-current`, `.page-link-disabled`, `.page-gap` | Pagination: enabled control or number, current page (`ink-950`, bold, `aria-current`), disabled edge (faded, non-link), ellipsis |
| `.card`, `.card-pad` | Rounded `surface` cards (white in light, dark navy in dark) with subtle border/shadow |
| `.page-title`, `.page-subtitle`, `.page-head` | Page header block (title + optional action) |
| `.label`, `.input`, `.select` | Form controls with steel focus ring |
| `.badge`, `.badge-info`, `.badge-neutral`, `.badge-success`, `.badge-warning`, `.badge-danger` | Status / role pills (leading dot) |
| `.alert`, `.alert-success`, `.alert-error`, `.alert-info` | Flash / error banners |
| `.table-wrap`, `.table` | Data tables: header on `chrome-50`, row hover, dividers |
| `.topbar`, `.sidebar`, `.nav-group`, `.nav-link`, `.nav-link-active` | App shell chrome |
| `.nav-details`, `.nav-summary`, `.nav-summary-active`, `.nav-sublist` | Collapsible sidebar submenu: `.nav-details` is the `<details>` group container (hook class, no visual styles; used with `group` for `group-open:`), `.nav-summary` the toggle, `.nav-sublist` the indented child links |
| `.breadcrumb` | Secondary navigation (area pages) |
| `.quick-card`, `.quick-card-icon` | Dashboard quick-action cards |
| `.empty-state`, `.empty-state-title`, `.empty-state-copy` | Empty collections |
| `.stepper`, `.stepper-item`, `.stepper-dot*`, `.stepper-line` | Multi-step progress (reference pattern; ready for wizard flows) |

## Icons (Google Material Symbols)

All icons come from the self-hosted **Google Material Symbols** (outlined)
font and MUST be rendered through the shared Templ component
`atoms.Icon` in `internal/shared/templates/atoms`. Never hand-write inline
`<svg>` markup for icons in templates.

The one exception is **data charts**: server-rendered visualisations (such as
the financial overview bars and lines) may use inline `<svg data-chart="...">`,
with the marker on the same line as `<svg`. This is never allowed for icons.
There is no JS chart library (constitution Principle VI), so charts are drawn
in Templ; `scripts/check-no-inline-svg.sh` fails any `<svg` without `data-chart`.

```text
@atoms.Icon(atoms.IconProps{Kind: atoms.IconKindMail})
```

| Kind | Ligature | Meaning |
|---|---|---|
| `building` | `apartment` | Building / condominium |
| `mail` | `mail` | Email / contact |
| `users` | `group` | People / roles |
| `home` | `home` | Dashboard / home |
| `key` | `key` | Credentials |
| `info` | `info` | Information (also fallback) |
| `chevron-left` | `chevron_left` | Breadcrumb separator |
| `arrow-right` | `arrow_forward` | Forward navigation |
| `clipboard` | `content_paste` | Records / clipboard |
| `tag` | `label` | Tag / category |
| `eye` | `visibility` | Show password |
| `eye-off` | `visibility_off` | Hide password |
| `menu` | `menu` | Mobile menu |

Usage notes:

- Size/color overrides go in `IconProps.Class` (default `h-5 w-5`); the CSS
  layer maps `h-3.5`, `h-4`, `h-5`, `h-6` to glyph sizes.
- Icons are decorative by default (`aria-hidden="true"`); interactive icons
  (e.g. the password toggle) keep the accessible name on the enclosing
  button/link.
- `DataIcon` adds a `data-icon` attribute (a stable hook for tests and DOM queries).
- The font is served from `/static/fonts/material-symbols-outlined.woff2`.

## Page → reference mapping

| zelo page | Reference |
|---|---|
| Dashboard (`dashboard.templ`) | `ui-ref-4` — greeting + date, hero + CTA, quick-action cards, roles |
| Roles / Invitations (`roles.templ`, `invitations.templ`) | `ui-ref-1` — page header + toolbar, table, status badges, actions |
| Area pages (`area.templ`) | `ui-ref-2` — breadcrumb + title + card content |
| Auth pages | no reference screenshot — kept as focused centered cards in the same palette |

## Tooling

Tailwind is pinned as a dev dependency (`npm install`), matching the version
used to build the committed `web/static/css/output.css`. Rebuild with
`make tailwind`; regenerated `*_templ.go` with `make templ`.
Content sources: Tailwind v4 auto-detects source files (including `.templ`)
from the project root, so no `content` config is needed. `assets/css/input.css`
only adds two `@source not` exclusions, for `e2e/` and `docs/`, so test strings
and the class names shown in `docs/` never add rules to the production CSS.
Other Markdown files (`README.md`, `CLAUDE.md`, `specs/`) are still scanned:
run `make tailwind` after writing class names in them.
