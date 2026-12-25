# Whole-App System & UI/UX Ruleset (`U01–U70`)

> **Machine-Readable SSOT (Agent-First, Zero Noise):** Read [`ui-ux-rules.csv`](./ui-ux-rules.csv) (`U01–U70`) + [`ui-ux-rules.json`](./ui-ux-rules.json) (`appMainTree` & `categoryRuleIndex`).  
> **Goal:** Every workspace website/dashboard (`dev-hub`, `dev-tools/studio`, `finance-dashboard`, `nhonvo-blog`, `uni-career-compass-platform`, `organizeX`, `InventoryManagementSystem`) shares **one default system architecture and one consistent user experience**.

---

## Top Summary Bullet List (Whole-App Default Standard)

### A. Global Chrome & Shell (`U13–U14`, `U22–U24`, `U30`, `U36–U38`)
- **Scrollbar (`U36`):** Global `6px` custom scrollbar (transparent track + `--border-strong` thumb), zero double-scrollbars.
- **Navbar (`U37`):** Sticky `52px` (`z-30`), Menu (`44px`) + Compact Logo + Title left; max 3–4 right actions (`⌘K` Search, Primary CTA, Refresh, ThemeToggle, Profile/Auth).
- **Sidebar & Mobile Nav (`U13–U14`, `U38`):** Collapsible `220px` desktop sidebar (`localStorage` persisted, max 4–5 flat nav items + Quick-Switch list + compact footer) · `240ms` GPU tablet drawer (`z-50`) · Fixed 4-tab mobile bottom nav (`56px` + safe area, `z-40`).
- **Tokens, Fonts & Z-Index (`U22–U24`, `U30`, `U33`):** 16 Indigo/Cool-Slate tokens only (Light + Dark parity), `Inter` + `JetBrains Mono` + `.tabular-nums`, WCAG 2.2 AA contrast & `focus-visible:ring-2`, strict `z-30 / z-40 / z-50 / z-[60]` stack.

### B. Auth, Profile & Admin Default Pages (`U32`, `U39–U42`)
- **Login (`/login`, `U39`):** Centered flat `1px` card (`max-w-sm`), BrandLogo, `text-base` inputs, password visibility toggle, OAuth + Email/Passcode, Enter submit, inline error, `?next=` redirect.
- **Sign Up (`/signup`, `U40`):** Single-col form with password strength hints, inline validation, OAuth shortcut, link to `/login`.
- **Profile & Settings (`/profile`, `U41`):** Avatar/role header, account info, Theme (`Light / Dark / System`), Sessions/Tokens & Sign Out, Data Export.
- **Admin Console (`/admin`, `U42`):** Server + UI RBAC guard (`401`/`403`), Users/Roles table (Search + Filter + `PaginationBar`), Audit Log, Diagnostics, confirm-guarded Danger Zone.

### C. Core Pages, Cards & Components (`U01–U08`, `U19–U21`, `U25–U29`, `U31`, `U34`)
- **Overview (`/`):** Balanced 2- or 4-card KPIs (`2×2` mobile / `4×1` desktop, never 5), Search + Filter chips, hide zero-count boxes, truthful `0%` progress on `Missing`.
- **Mobile vs. Web Cards (`U05–U06`):** Mobile (`p-3`, 1-col, full-width URL own row above equal-flex buttons) vs Web (`p-4`, 2-col, inline URL & right-aligned actions).
- **Lists & Tables (`U19`, `U29`, `U34`):** Lists `> 8` items MUST use Search + Filter + `PaginationBar` (`6/12/24`, `text-base sm:text-xs` select); wide tables transform to mobile cards on `< md`; empty states always include a 1-tap recovery CTA.
- **1-Hop Detail (`U20–U21`):** Sticky header + 4 URL-synced tabs (`Overview | Releases/Git | Resources/Access | Incidents/Logs`), zero duplicate drawers, zero 2-level nesting.
- **Charts, Modals, Forms & Reader (`U25–U28`, `U31`):** Responsive Light/Dark charts; mobile bottom-sheet modals vs desktop centered dialogs; inline form validation; `70ch` Markdown reader with code copy; Termux-docked mobile terminal.

### D. Behavior, System Tree & Engineering Guarantees (`U09–U12`, `U15–U18`, `U35`, `U43–U50`)
- **Click, Swipe, Loading & Toasts (`U09–U12`, `U15–U18`, `U35`):** `cursor-pointer`, `touch-manipulation`, `>= 44px` mobile targets, `disabled={busy}` (no double-submit), `1500ms` Copy `Check`, height-matched skeletons (zero CLS), SWR cache, `bottom-[72px]` mobile toast (`z-[60]`).
- **Canonical App Main Tree (`U43–U45`):** Standard routes (`/`, `/<entity>`, `/<entity>/[id]`, `/login`, `/signup`, `/profile`, `/admin`, `/ops`, branded `not-found.tsx` & `error.tsx`) + standard `src/` tree (`AppShell.tsx`, `ui/primitives.tsx`, `PaginationBar.tsx`, `CommandPalette.tsx`, `lib/*.test.ts`).
- **API, State, Perf & Security (`U46–U50`):** Uniform `{ok/data/error}` + Zod validation, URL `?tab=` sync, global `⌘K` + `/` + `Esc`, zero memory/process leaks on unmount/stop, HttpOnly cookies / token auth, zero secrets in Git/client.

### E. Standard Global Functions (`U51–U60`)
- **Search (`U51`):** Debounced (`200ms`) instant search (`/` focus + clear `×`), `⌘K` palette with arrow-key nav, recent queries, and dedicated `/search` when content-heavy.
- **Notifications (`U52`):** Header Bell (`44px`) with unread count dot, popover (desktop) / bottom-sheet (mobile), severity badges, `Mark All Read`, deep-links, optional Telegram/webhook alerts.
- **Activity/Audit Log & Import/Export (`U53–U54`):** Paginated audit timeline (`who/action/target/time`), timestamped JSON/CSV Export, and safe Import with dry-run preview & Zod validation.
- **Help, Onboarding, Bulk Actions, Live Sync, Share & PWA (`U55–U60`):** `?` keyboard shortcuts sheet, 2–3 step first-run setup card (never blank), floating bulk-select bar above mobile bottom nav (`bottom-[72px]`), Live/Syncing/Offline indicator with clean teardown, 1-tap Deep-Link Copy + QR handoff, and PWA `manifest.webmanifest` + `viewport-fit=cover`.

### F. Content, Knowledge & Studio Components (`U61–U70`, Synthesized from `nhonvo-blog`)
- **Folder Tree & Rich Editor (`U61–U62`):** Persistent collapsible `FolderTree` with count badges; `TyporaEditor` with split/live preview, `/` slash commands, WebP drag-drop upload, autosave, and unsaved-changes guard.
- **Long-Form Reader & Graph (`U63–U64`):** Reading progress bar, TOC scroll-spy/drawer, collapsible sections, `code-tabs` with Copy, Mermaid SVG/PNG export, footnote previews, backlinks, Prev/Next series nav, and touch pan/zoom/fit Knowledge Graph.
- **Saved/Offline, Social, Media, Theme Picker, Feeds & Focus Trap (`U65–U70`):** `/saved` & `/cached` offline views, optimistic Reactions + threaded Comments + `/admin/comments` moderation, `/admin/media` WebP manager, multi-preset `ThemePicker`, `/rss.xml` + `/feed.json` + `/llms.txt` + `/api/og`, and `use-focus-trap` on every overlay.
