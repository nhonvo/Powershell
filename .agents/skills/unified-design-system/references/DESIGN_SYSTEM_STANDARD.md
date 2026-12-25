# Unified Design System Standard & Rule (`DESIGN_SYSTEM_STANDARD.md`)

> **Reference Gold Standard:** Synthesized 1:1 from **`finance-dashboard`** (`primitives.tsx`, `index.css`, charts) & **`dev-hub`** (`globals.css`, flat Indigo/Slate dashboard tokens) + **`nhonvo-blog`** (calm `48px` chrome & 60fps GPU drawers).  
> **Enforced By:** Skill `unified-design-system` · `autonomous-dual-loop` (`fast` → `ship`) · `GEMINI.md §5`.

---

## 1. Canonical Color Tokens (Tailwind v4 `@theme inline`)

Every web app MUST define these exact CSS variables in `:root` (Light) and `.dark` (Dark) with `@custom-variant dark (&:where(.dark, .dark *));` — **zero hardcoded `slate-*`, `gray-*`, or `zinc-*` utility classes in components**.

```css
@import "tailwindcss";
@custom-variant dark (&:where(.dark, .dark *));

@theme inline {
  --font-sans: var(--font-inter, "Inter"), ui-sans-serif, system-ui, -apple-system, sans-serif;
  --font-mono: var(--font-jetbrains-mono, "JetBrains Mono"), ui-monospace, SFMono-Regular, monospace;

  --color-canvas: var(--canvas);
  --color-surface: var(--surface);
  --color-surface-subtle: var(--surface-subtle);
  --color-border: var(--border);
  --color-border-strong: var(--border-strong);
  --color-text-primary: var(--text-primary);
  --color-text-secondary: var(--text-secondary);
  --color-text-muted: var(--text-muted);
  --color-accent: var(--accent);
  --color-accent-surface: var(--accent-surface);
  --color-ok: var(--ok);
  --color-ok-surface: var(--ok-surface);
  --color-warn: var(--warn);
  --color-warn-surface: var(--warn-surface);
  --color-danger: var(--danger);
  --color-danger-surface: var(--danger-surface);
  --color-info: var(--info);
  --color-info-surface: var(--info-surface);
}

:root {
  color-scheme: light;
  --canvas: #FAFAFA;
  --surface: #FFFFFF;
  --surface-subtle: #F4F5F7;
  --border: #E5E7EB;
  --border-strong: #D1D5DB;
  --text-primary: #111827;
  --text-secondary: #4B5563;
  --text-muted: #6B7280;
  --accent: #4F46E5;
  --accent-surface: #EEF2FF;
  --ok: #047857;
  --ok-surface: #ECFDF5;
  --warn: #B45309;
  --warn-surface: #FFFBEB;
  --danger: #B91C1C;
  --danger-surface: #FEF2F2;
  --info: #0369A1;
  --info-surface: #F0F9FF;
}

.dark {
  color-scheme: dark;
  --canvas: #0B0D11;
  --surface: #12151C;
  --surface-subtle: #1A1E28;
  --border: #232836;
  --border-strong: #32394B;
  --text-primary: #F3F4F6;
  --text-secondary: #9CA3AF;
  --text-muted: #6E778B;
  --accent: #818CF8;
  --accent-surface: #1E1B4B;
  --ok: #34D399;
  --ok-surface: #064E3B;
  --warn: #FBBF24;
  --warn-surface: #451A03;
  --danger: #F87171;
  --danger-surface: #450A0A;
  --info: #38BDF8;
  --info-surface: #082F49;
}
```

### Chart Palette Standard
- **Light Categorical:** `['#4F46E5', '#0D9488', '#D97706', '#E11D48', '#7C3AED', '#2563EB', '#059669', '#64748B']`
- **Dark Categorical:** `['#818CF8', '#2DD4BF', '#FBBF24', '#FB7185', '#A78BFA', '#60A5FA', '#34D399', '#94A3B8']`
- **Gridlines:** `#E5E7EB` (Light) / `#232836` (Dark), `strokeDasharray="2 3"`; Axis ticks `11px`, `#6B7280` / `#9CA3AF`.

---

## 2. Typography & Tabular Numbers

| Role | Class / Size | Font & Weight |
| :--- | :--- | :--- |
| **Brand / Topbar Title** | `text-sm` (`14px`) | `font-sans font-semibold tracking-tight` |
| **Page / Modal Title** | `text-base sm:text-lg` (`16–18px`) | `font-sans font-semibold tracking-tight` |
| **Card / Section Header** | `text-[13px]` or `text-sm` (`13–14px`) | `font-sans font-semibold` |
| **Hero KPI Value** | `text-2xl sm:text-[26px]` | `font-mono font-semibold tracking-tight tabular-nums` |
| **Compact KPI / Stat** | `text-lg` (`18px`) | `font-mono font-semibold tabular-nums` |
| **Body / Nav / Button** | `text-[13px]` (`13px`) | `font-sans font-medium` (body `font-normal`) |
| **Form Input** | `text-base sm:text-[13px]` | **Mandatory `16px` on mobile** to prevent iOS/Android auto-zoom |
| **Compact Control / Meta** | `text-xs` (`12px`) | `font-sans` or `font-mono tabular-nums` |
| **Micro Label / Badge / Kbd** | `text-[10px]` / `text-[11px]` | `font-mono` or `uppercase tracking-wider` |

- **Loading Rule:** Always load `Inter` (`400,500,600,700`) and `JetBrains Mono` (`400,500,600`) via `next/font/google` (Next.js) or Google Fonts `<link>` (Vite) and wire `var(--font-inter)` / `var(--font-jetbrains-mono)` into `@theme inline`.
- **Tabular Rule:** Every KPI, currency, latency, percentage, port, PID, RAM readout, and date MUST include `tabular-nums`.

---

## 3. Spacing, Radius, Elevation & Motion

- **Flat Border-First Aesthetic:** Cards, inputs, sidebars, and buttons use `1px solid var(--border)` with **no drop shadow**. Reserve `shadow-xs` for active segmented tabs, `shadow-lg` for dropdowns/popovers, and `shadow-2xl` for modals/drawers.
- **Section Rhythm:** Main padding `px-3 py-4 sm:px-6 sm:py-6`; vertical rhythm `space-y-4` (`16px`) or `space-y-5` (`20px`); grid gaps `gap-2.5` (KPIs), `gap-3` (cards), `gap-4` (major rows).
- **Radius Scale:** `rounded` (`4px` micro) · `rounded-md` (`6px` badges/`kbd`/segmented items) · `rounded-lg` (`8px` buttons/inputs/nav items) · `rounded-xl` (`12px` cards/dropdowns/toasts) · `rounded-2xl` (`16px` modals/sheets).
- **GPU Drawer Motion:** Keep overlays mounted (`aria-hidden` + `inert` + `pointer-events-none` when closed) and animate `transform: translate3d(...)` — Enter `240ms cubic-bezier(0.22, 1, 0.36, 1)`, Exit `190ms cubic-bezier(0.4, 0, 1, 1)`, lightweight scrim `bg-black/25 dark:bg-black/45` (`200ms opacity`, no full-screen blur lag). Always honor `@media (prefers-reduced-motion: reduce)`.

---

## 4. Deep Component Specifications

### 4.1 Card
```tsx
// Standard Card
className="rounded-xl border border-border bg-surface p-4 sm:p-5"
// Compact KPI Card
className="rounded-xl border border-border bg-surface px-3.5 py-3"
// Interactive Card Hover
className="transition-colors hover:border-border-strong" // or hover:border-accent/50
```

### 4.2 Button (4 Variants × 3 Sizes)
- **Base:** `inline-flex items-center justify-center gap-1.5 rounded-lg font-medium transition-colors duration-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/40 disabled:pointer-events-none disabled:opacity-50 cursor-pointer whitespace-nowrap`
- **Variants:**
  - `primary`: `bg-accent text-white hover:opacity-90`
  - `secondary`: `bg-surface border border-border text-text-primary hover:bg-surface-subtle`
  - `ghost`: `text-text-secondary hover:bg-surface-subtle hover:text-text-primary`
  - `danger`: `bg-danger text-white hover:opacity-90`
- **Sizes (3-Device Mobile Touch Target Enforced):**
  - `sm`: `min-h-[44px] sm:min-h-0 sm:h-8 px-2.5 text-xs`
  - `md`: `min-h-[44px] sm:min-h-[36px] h-9 px-3.5 text-[13px]`
  - `icon`: `min-h-[44px] min-w-[44px] sm:min-h-[36px] sm:min-w-[36px] h-9 w-9`

### 4.3 Checkbox & Toggle Switch
- **Checkbox:** `h-4 w-4 rounded border-border accent-accent cursor-pointer` wrapped inside a `min-h-[44px] sm:min-h-[28px]` label hit area.
- **Toggle Switch:** Track `h-6 w-10 rounded-full border transition-colors` (`checked ? "bg-accent border-accent" : "bg-surface-subtle border-border"`), Thumb `h-4 w-4 rounded-full bg-white transition-transform` (`translate-x-5` vs `translate-x-0.5`).

### 4.4 Input & Unified `⌘K` Search
- **Input:** `w-full rounded-lg border border-border bg-surface px-3 py-2 text-base sm:text-[13px] text-text-primary placeholder:text-text-muted focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent/20 min-h-[44px] sm:min-h-[36px]`
- **Topbar Search Pill:** Single calm search trigger (`max-w-sm`, `bg-surface-subtle/70 border border-transparent hover:border-border`, `Search… ⌘K`). Zero duplicate search boxes in sidebar + navbar.

### 4.5 Global Custom Scrollbar (Mandatory in Every App's CSS)
```css
* {
  scrollbar-width: thin;
  scrollbar-color: var(--border-strong) transparent;
}
*::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}
*::-webkit-scrollbar-track {
  background: transparent;
}
*::-webkit-scrollbar-thumb {
  background-color: var(--border-strong);
  border-radius: 9999px;
}
*::-webkit-scrollbar-thumb:hover {
  background-color: var(--accent);
}
*::-webkit-scrollbar-button {
  display: none;
}
```

### 4.6 Sticky Navbar (`48px`–`52px` Calm Chrome)
- `sticky top-0 z-30 flex h-12 sm:h-[52px] items-center justify-between gap-2 border-b border-border bg-surface/95 px-3 sm:px-4 backdrop-blur-md`
- **Focus Budget:** Max **3–4 calm interactive targets** on content/reading apps (borderless ghost icons + clean wordmark + subtle search pill + consolidated `Menu ▾` dropdown). Never cram truncated breadcrumbs or 2+ theme buttons into the top bar.

### 4.7 Collapsible / Floating Sidebar & Mobile Navigation
- **Dashboard Apps (`finance-dashboard`, `dev-hub`, `dev-tools/studio`):**
  - Desktop (`>= 1024px`): Collapsible sticky left sidebar `w-[220px] shrink-0 border-r border-border bg-surface` (`PanelLeftClose`/`PanelLeftOpen` persisted in `localStorage`).
  - Mobile (`< 1024px`): Fixed 5-slot bottom bar (`border-t border-border bg-surface/95 pb-[env(safe-area-inset-bottom)]`, `>= 44×44px` targets) + GPU slide-over drawer (`max-w-[82vw]`).
- **Reading / Knowledge Apps (`nhonvo-blog`):**
  - Default `Minimal` preset (top-only + always-mounted 60fps GPU floating drawers; dockable at `>= 1280px`).
- **Invariant:** Zero duplicate `<aside>` sidebars; zero `48px` top gap when sidebars are pinned (disable navbar auto-hide whenever a sidebar is pinned).

### 4.8 Badge / Pill & Modal / Drawer
- **Badge:** `inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-[11px] font-medium` using semantic pairs (`bg-ok-surface text-ok`, `bg-warn-surface text-warn`, `bg-danger-surface text-danger`, `bg-accent-surface text-accent`, `bg-surface-subtle text-text-muted`).
- **Modal / Popup / Drawer:** `fixed inset-0 z-50 bg-black/50` + `rounded-t-2xl sm:rounded-2xl border border-border bg-surface p-5 max-h-[90vh] overflow-y-auto` + focus-trap, **`Esc` close**, and **mandatory backdrop / click-outside-to-close** (`onClick={onClose}` on backdrop scrim + `e.stopPropagation()` on inner panel).

---

## 5. Forbidden Anti-Patterns (Auto-Flagged by `unified-design-system`)
1. Hardcoded Tailwind grays/colors (`bg-slate-*`, `text-gray-*`, `border-zinc-*`, `#0d1320`, `emerald-500`) in UI components instead of semantic tokens.
2. Missing `--border-strong`, `--accent-surface`, or global `6px` custom scrollbar.
3. Mobile buttons/inputs `< 44×44px` or mobile form inputs `< 16px` (`text-xs`/`text-sm` without `text-base sm:text-[13px]`).
4. Conditional `{open && <div />}` overlays without smooth GPU enter/exit animation.
5. Horizontal overflow `> 0px` on **Samsung Galaxy S23 (`360×780`)**, **Vivo X200 Ultra (`412×915`)**, or **Vivo Pad 3 Pro (`682×1024` & `1024×682`)**.
6. Modals, popups, dropdowns, or drawers that do NOT close when clicking the backdrop / outside area or pressing `Esc`.

---

## 6. Standard Responsive Breakpoint & 3-Device Layout Contract

Every app MUST honor these exact responsive rules across our **3 personal test devices + desktop**:

| Viewport / Breakpoint | Target Device | Shell & Grid Contract | Touch & Typography Guardrails |
| :--- | :--- | :--- | :--- |
| **`< 640px` (Base)** | **Samsung Galaxy S23 (`360×780`)** & **Vivo X200 Ultra (`412×915`)** | `1`-column stacked cards (`grid-cols-1`); horizontal scrollable tab strips (`overflow-x-auto no-scrollbar`); fixed bottom nav (`pb-[env(safe-area-inset-bottom)]`) or slim `48px` top bar; slide-over drawers (`max-w-[88vw]`); bottom-sheet modals (`rounded-t-2xl max-h-[90dvh]`). | All interactive controls `min-h-[44px] min-w-[44px]`; form inputs `text-base` (`16px` anti-zoom); `0px` document horizontal overflow (`overflow-x-clip` on root shell). |
| **`640px – 1023px` (`sm:` / `md:`)** | **Vivo Pad 3 Pro Portrait (`682×1024`)** | `2`-column KPI/card grids (`sm:grid-cols-2`); overlay drawer (never squeeze canvas `< 560px`); tables wrapped in `overflow-x-auto` container with `min-w-0`. | Compact desktop controls allowed (`sm:min-h-[36px] sm:text-[13px]`). |
| **`1024px – 1279px` (`lg:`)** | **Vivo Pad 3 Pro Landscape (`1024×682`)** | Collapsible `220px` left sidebar (auto-hidden or 1-click toggle if right rail open); `2–3` column grids; `0px` overflow. | Never pin BOTH left + right rails simultaneously at `1024px` (leaves `< 500px` center). |
| **`>= 1280px` (`xl:`)** | **Desktop (`1280×800+`)** | Full multi-zone layout (`220px` collapsible sidebar + fluid center canvas + optional `304px` right inspector); `3–4` column KPI strips. | `tabular-nums` on all metrics; `1px` flat borders. |

### Mandatory Responsive CSS Invariants
1. **Flexbox `min-w-0` Rule:** Every flex child containing text, `<input>`, `<pre>`, or `<table>` MUST have `min-w-0` so long tokens/URLs truncate instead of blowing out `360px` width.
2. **Table Containment:** Never render a raw `<table>` directly in a page column; always wrap in `<div className="min-w-0 overflow-x-auto">` (or switch to stacked mobile rows `< sm`).
3. **Header Single-Row Rule:** Top bar stays `h-12` (`48px`) or `h-[52px]` with `shrink-0` action buttons and `truncate` titles — zero 2-line wrapped headers on `360px` S23.


---

## Mobile & Full-Stack Regression Guardrails (Mandatory Checklist)

Always verify these 6 anti-regression rules during every UI audit, implementation, and `ship` wave (especially on **Samsung S23 `360×780`** & **Vivo X200 Ultra `412×915`**):

1. **Grid vs. List View Must Be Visually Distinct on Mobile:**
   - Never let `viewMode === "grid"` (`grid-cols-1`) and `viewMode === "list"` (`space-y-2.5`) render the exact same full-height cards on mobile.
   - `list` mode MUST render compact single-row items (status dot + title + subtitle/domain + compact badge + chevron) so toggling Grid/List is immediately obvious on narrow phones.
2. **Never Trap Users in an Infinite Loading Spinner (`if (loading || !data)`):**
   - Always split `if (loading)` (centered `min-h-dvh flex-col items-center justify-center`) from `if (!data)` (mobile-centered error fallback with `>= 44px` **Retry** + **Sign In** buttons).
3. **Cold-Start / Hibernating Backend Wake-Up UX:**
   - For Render free-tier APIs, ping `GET /health` with gentle exponential backoff (`6s → 10s → 15s → 20s → 25s`, max 5 retries) so we never trigger `429 hibernate-rate-limited`, and show a live wake-up progress bar + manual **Ping** + direct `/health` link instead of raw `Failed to fetch`.
4. **Mobile Navbar & Long URL Zero-Overflow (`0px`):**
   - Put `min-w-0 flex-1` on navbar search containers; drop desktop-only right padding (`pr-3 sm:pr-11`) when `⌘K` badges are hidden on mobile; use `text-sm sm:text-xs` or `text-base sm:text-[13px]` on inputs to prevent mobile auto-zoom.
   - Wrap tunnel/host URLs (e.g. `*.trycloudflare.com`) in `min-w-0 flex-1 overflow-hidden` + `truncate` alongside `shrink-0` action buttons.
5. **DB Schema & Sequence Sync Before Ship:**
   - After adding any column in Drizzle (`schema.ts`), always run `drizzle-kit push` against Neon Postgres before pushing to prod (prevents `42703 errorMissingColumn` 500s).
   - If bulk writes hit `duplicate key value violates unique constraint (*_pkey)`, resync the Postgres serial sequence with `SELECT setval(pg_get_serial_sequence('<table>', 'id'), COALESCE((SELECT MAX(id) FROM <table>), 1), true)`.
6. **Skill Frontmatter Hygiene (`SKILL.md`):**
   - Always wrap YAML `description: "..."` in double quotes whenever it contains colons (`: `) so Antigravity's skill loader parses it cleanly without notifications.
7. **Hydration-Safe Theme & `localStorage` Persistence (Next.js 15 / React 19):**
   - **Never mutate `document.documentElement.className` or `style` in a pre-hydration `<script>`** when `<html className={...}>` is managed by React 19 — React hydration will throw a hydration mismatch AND overwrite `className`, wiping `.dark` back to light mode on every reload!
   - Instead, set **only `data-theme="dark" | "light"`** in the inline `<head>` script, and define `@custom-variant dark (&:where(.dark, .dark *, [data-theme="dark"], [data-theme="dark"] *));` + `.dark, [data-theme="dark"] { ... }` in `globals.css`.
   - Always read `localStorage` (`theme`, `sidebarHidden`, `viewMode`) inside `useEffect` (never in `useState(...)` initializers or render branches) so SSR and client initial render match 100%.
