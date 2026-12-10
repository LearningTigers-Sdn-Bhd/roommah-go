# Roommah UI contract

The short rules for every Roommah screen. Read this before any UI work. They are adapted from Estatell's `DESIGN.md` (`../estatell/estatell/DESIGN.md`), so Estatell components port with small changes.

## Stack

- shadcn/ui, **Nova** style, **Base UI** base. Lucide icons.
- coss ui for more polished components on the same Base UI API.
- `motion` for page, list and overlay transitions.
- TanStack Table for large tables; shadcn charts for charts.
- Inertia 3 + React 19 + TypeScript. Tailwind 4.

Installed: `@base-ui/react`, `class-variance-authority`, `clsx`, `tailwind-merge`, `lucide-react`, `tw-animate-css`, `motion`, and the `shadcn` CLI. Add coss ui components with `npx shadcn add @coss/<name>` (button is in). TanStack Table and charts are not installed yet. Adding any other package needs the user's OK (see `AGENTS.md`).

Geist serves body text and headings. Geist Mono serves codes. Roommah hosts both fonts locally. Money and count columns use tabular figures.

## 1. Themes

Users pick **light, dark or system** mode, and one **colour theme**. The default is **Orchid**.

- Code: `resources/js/lib/appearance.ts` (logic), `resources/js/components/pms/appearance-picker.tsx` (picker), the inline script in `resources/views/app.html` (applies the choice before first paint, so no flash).
- For now the choice is saved in the browser (`localStorage`). Move it to the user record once accounts exist, so it follows the user across devices.
- `/design` previews every theme. It is registered only when `APP_ENV=local`.

The public homepage and authentication pages use fixed Roommah brand colours. Saved appearance applies to the app.

Each app theme sets the accent only: `primary`, `primary-foreground`, `ring` and the decorative gradient. Neutrals, status colours and category colours stay the same across themes.

| Theme | Light accent | Dark accent | Gradient (decoration only) |
| --- | --- | --- | --- |
| **Orchid** (default) | `#704495` | `#A387BB` | `#704495` → `#FE2785` → `#FE687D` → `#CFD1DD` |
| Horizon | `#287BBA` | `#3B96DA` | `#0A0D14` → `#0C3A78` → `#2F8FD8` → `#EFC794` |
| Tangerine | `#C94D01` | `#FB6001` | `#FE4801` → `#FB6001` → `#FDAE01` → `#FEDB91` |
| Peach | `#876F76` | `#A38990` | `#9D8189` → `#F4ACB7` → `#FFCAD4` → `#FFE5D9` |
| Ponk | `#D4147A` | `#E364A7` | `#3B0A2E` → `#D4147A` → `#FF6EC7` → `#FFE6F4` |
| Absinthe | `#1A7A3A` | `#5A9F71` | `#024516` → `#06D4CB` → `#D1E77D` → `#F6CCE9` |

Rules:

- **Contrast is checked.** Each light accent is at least 4.5:1 with white text. Each dark accent is at least 6:1 on the dark background (`#0F0D14`) and uses dark text on buttons. Re-check if any value changes.
- **Gradients are decoration only:** sign-in screen, empty states, the guest concierge header, the booking site hero. Never behind tables, forms or text that people read.
- **Status colours never change with the theme.** Destructive is always red, warning amber, success green, info blue. Ponk and Absinthe sit near red and green, so check badges and destructive buttons on those themes.
- Store themes as CSS variables in `resources/css/app.css`, one `[data-theme="<name>"]` block per theme, each with a `.dark` variant. Components never know which theme is active.
- **Host branding** (logo + one brand colour) applies only to guest-facing pages: the concierge app, booking site, owner portal and emails. Never to the staff app. If the host's colour fails contrast, fall back to the theme accent.

Rejected palettes from the same set, and why, so nobody re-adds them by accident:

| Rejected | Reason |
| --- | --- |
| Neon, Ultraviolet, Rose, Candy, Blush, Dusk, Sunset | Purple-pink-cyan mesh: looks AI-generated |
| Sky, Lagoon, Reef | Too close to Horizon |
| Mint, Solaris | Too close to Estatell's emerald and the success colour; Solaris's lime fails contrast (1.42:1) |
| Ember, Citrus | Read as error red and warning yellow |
| Lime | Acid green, 1.29:1 with white |
| Amber | Covered by Tangerine |

## 2. Components first

1. Use a shadcn or coss ui component from `resources/js/components/ui/`.
2. Otherwise use a shared Roommah component from `resources/js/components/pms/`.
3. Create a new component only when neither fits. It needs a real use, light and dark mode, every theme, and keyboard support.

Never build basic components (select, dialog, date picker, table) ourselves.

Shared Roommah components worth knowing: `empty-state.tsx` is the one empty state (icon on soft rings, what is missing, what to do next, optional action); `page-section.tsx` is a titled block without a card around it. `toaster.tsx` shows the server's flash message as a toast at the top centre (mounted once in the admin and staff layouts; call `toast('Saved.')` for a client-side message). `modal-frame.tsx` is the centred modal chrome (icon, title, description, then your content); `confirm-dialog.tsx` builds on it and is the one confirmation for any action that is hard to undo (centred, icon, short message, optional detail, Cancel and the confirming button). It submits an Inertia form, so a page passes the URL, method and data and writes no handler code.

## 3. Where code lives

| Folder | Holds |
| --- | --- |
| `components/ui/` | shadcn and coss ui components |
| `components/pms/` | Shared Roommah components (2+ modules) |
| `components/pms/{feature}/` | Components used only by one domain-heavy page (`stay-view/`, `folio/`) |
| `layouts/` | App shell and layouts |
| `types/` | Shared TypeScript types |
| `pages/{Module}/{Page}.tsx` | Pages only. Never put components here |

Imports: `pages` → `pms/{feature}`, `pms/`, `ui/`. `pms/{feature}` → `pms/`, `ui/`. `pms/` → `ui/`. Feature folders never import each other.

## 4. Styling

- Use Tailwind utilities for layout, spacing, responsive behavior, focus states, and transitions. Keep custom CSS for shared theme tokens or effects that cannot be expressed clearly with utilities.
- Semantic tokens only (`bg-background`, `text-muted-foreground`, `bg-primary`) plus status tokens `success`, `warning`, `info`.
- Category tokens `category-1` to `category-12` fill items told apart by position (units on a calendar). Never used for status.
- Use named tokens and standard utilities first. Use arbitrary Tailwind values only for design-specific geometry or fluid typography that the default scale cannot express. Avoid manual `dark:` overrides and manual `z-index` on overlays.
- `flex`/`grid` with `gap-*`, never `space-y-*`. `size-*` for equal sizes. `truncate` for overflow.
- `className` on components is for layout, never for recolouring.
- Money, dates and tables use `tabular-nums`.
- A money column puts the currency in its header (`ADR (MYR)`) and shows plain amounts.
- Motion is short (150–250 ms) and respects `prefers-reduced-motion`. Use the shared reveal for landing-page sections and keep content readable before it animates. No motion on data that updates live.

## 5. Pages

Every page uses one archetype: **Index, Detail, Form, Settings, Wizard, Board, Grid calendar**. The shell owns page width and padding. Forms are never inline in tables or dashboards.

Page tabs (Detail and Settings) are links with their own routes, never client-only state. A refresh keeps the open tab, and the server sends only that tab's data.

Staff navigation uses a left sidebar with Today, Calendar, Units, Guests, Finance and Reports. Settings sits at the bottom. The server supplies permitted destinations. On phone widths the same links open from the navigation menu.

## 6. Form containers

| Container | Fields |
| --- | --- |
| AlertDialog | 0–1 (confirm a destructive action) |
| Dialog | 1–5, one section, no scroll |
| Sheet | 4–12, the page behind stays visible |
| Full page | 13+ |

Always a full page for repeating rows, uploads, multiple steps, needing a URL, or long editing. One overlay level only.

- Align actions with the content they belong to. Right-align form submits when they close a form. Place a section call to action on either side according to the layout and reading flow.

## 7. Base UI rules

- Triggers: `render={<Button />}`, never `asChild`.
- Navigation: `<Link className={buttonVariants()}>`, never `Button render={<a />}`.
- Every Select and Combobox has `items` and, in forms, `name`.
- Enum options and labels come from the Go enums through Inertia props. Never hard-code them in React.
- Icon-only buttons have `aria-label`. Loading buttons use a spinner + `disabled` + `focusableWhenDisabled`.
- Toasts use the Base UI `toast` component, not Sonner.

## 8. Data loading

- The server sends data. The browser derives views.
- Filtering, sorting, grouping and mode switches on loaded data make **no request**.
- Bounded lists (units, rate plans, charge items) load once. Unbounded lists (reservations, folio lines) paginate on the server.
- Live pages poll a `version` hash and reload partially only on change.
- The server decides prices, availability, tax and balances. Browser calculations are for display only.

## 9. Before merging

- [ ] Components first; no near-duplicates.
- [ ] Tailwind utilities first, with semantic colour tokens.
- [ ] Actions align with their content and follow the reading flow.
- [ ] Select/Combobox have `items` (+ `name` in forms).
- [ ] No `asChild`, no `sonner`, no `Button render={<a />}` for navigation.
- [ ] Form container matches the field-count rules.
- [ ] No requests for filtering or sorting loaded data.
- [ ] Checked in light and dark mode, on Orchid plus one other theme, keyboard only.
