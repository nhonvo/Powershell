---
name: unified-design-system
description: "Whole-App Default System & UI/UX Standard (70 rules U01–U70 in compact CSV/JSON: Scrollbar, 52px Navbar, 220px Sidebar/BottomNav, Login/SignUp/Profile/Admin, Search/Notify/Audit/Import-Export/Help/Onboarding/Bulk/Realtime/Share/PWA, Content/Blog/Tree/TyporaEditor/Graph/Media/Comments/FocusTrap, Main Route & Folder Tree, Mobile vs Web Cards, Click/Swipe/Loading, Charts/Tables/Modals, API/Perf/Security, and 3-device guardrails). Supports Case 1 (Multi-App Autonomous Audit) and Case 2 (JIT Coding + Self-Evolution)."
---

# Unified Design System & Whole-App Default Skill (`unified-design-system`)

**Zero-Noise Format Policy:** Keep context lean. Read the compact machine files first:
1. **`references/ui-ux-rules.csv`** — **Primary SSOT (70 rules `U01–U70`, ~65% fewer tokens than prose)** covering:
   - UI/UX & Mobile vs. Web Cards (`U01–U08`, `U19–U21`, `U25–U29`, `U31`, `U33–U35`)
   - Interaction: Click, Swipe, Loading, Cache, Error (`U09–U18`, `U30`)
   - Default Chrome: `6px` Scrollbar, `52px` Navbar, `220px` Sidebar / `240ms` Drawer / 4-Tab Bottom Nav, Footer (`U13–U14`, `U36–U38`)
   - Default App Pages: Login, Sign Up, Profile/Settings, Admin/RBAC (`U32`, `U39–U42`)
   - Whole-System Main Tree & Engineering Guarantees: Canonical Routes & `src/` Tree, Branded 404/Error, API/Zod Contract, URL State Sync, `⌘K`, Zero Memory Leaks, Security (`U43–U50`)
   - Standard Global Functions: Search, Notifications, Audit Log, Import/Export, Help/Shortcuts, Onboarding, Bulk Actions, Live Sync, Share/QR, PWA (`U51–U60`)
   - Content, Knowledge & Studio Components: FolderTree, TyporaEditor, Long-Form Reader (TOC/Series/Mermaid/CodeTabs/Backlinks), Graph Canvas, Saved/Offline, Comments/Reactions, WebP Media Manager, Multi-Preset ThemePicker, RSS/LLMs/OG Feeds, Focus Trap (`U61–U70`)
2. **`references/ui-ux-rules.json`** — **Category Index, `appMainTree` Blueprint & Automation Config** (`categoryRuleIndex`, `viewports`, `zIndexScale`, `automatedChecks`).
3. **`references/PAGE_UI_UX_RULESET.md`** — Concise human **Top Summary Bullet List**.
4. **`references/DESIGN_SYSTEM_STANDARD.md`** — Exact 16 Indigo/Cool-Slate CSS tokens (`:root`/`.dark`), fonts (`Inter` + `JetBrains Mono`), and `primitives.tsx` specs.

---

## Case 1 — Multi-App Autonomous Scan → Spec/Queue → Implement → Verify (`audit-all`)

1. **Scan (Read-Only):** Load `ui-ux-rules.csv` + `ui-ux-rules.json`; run static checks (`hardcodedColorsGrep`, `< 16px` inputs, missing `not-found.tsx`/`error.tsx`, unpaginated lists `> 8`, missing `PaginationBar`, z-index clashes) + runtime Playwright (`node scripts/capture_and_verify.mjs --force --screenshots`).
2. **Emit Machine Drift Report (`docs/spec/UI_DRIFT_REPORT.json`):** Concise JSON array `[{ "app", "route", "file", "ruleId", "severity", "issue", "fixHint" }]`.
3. **Autonomous Spec & Queue Handoff (`autonomous-dual-loop` + `spec-doc-architect`):** Group findings by page/domain → append deduplicated `READY` rows to `docs/spec/QUEUE.md` (and `docs/plans/NN-ui-alignment.md` for `L`/`XL` epics).
4. **Implement (`fast`) → Verify (`ship`):** `queue-implementer` fixes per `ui-ux-rules.csv` (`tsc && npm test` → `BUILT`) → `visual-flow-verifier` runs 5-viewport Light/Dark Playwright (`360×780`, `412×915`, `682×1024`, `1024×682`, `1280×800`: `0px` overflow, `0` zoom warnings, `0` console/HTTP errors → `VERIFIED`).

---

## Case 2 — Everyday JIT Coding Flow & Skill Self-Evolution

### 2A. Lightweight JIT Coding Flow (One Consistent Experience Every Time)
When building or modifying any page/feature, **do NOT read full Markdown docs**:
1. Look up the task category in `ui-ux-rules.json` → `categoryRuleIndex` (`chrome_shell`, `overview`, `list_store`, `detail`, `modal_form`, `charts_tables`, `reader_terminal`, `auth_profile_admin`, `system_tree_arch`).
2. Read only those 8–12 matching rule IDs in `ui-ux-rules.csv`.
3. Follow `appMainTree` (`AppShell.tsx`, `ui/primitives.tsx`, `PaginationBar.tsx`, `CommandPalette.tsx`, branded `not-found.tsx`/`error.tsx`) so every app looks, behaves, and structures identically.
4. Run a 10-second self-check: `U02` (`text-base sm:text-xs`), `U03` (`>= 44px`), `U04` (`0px` overflow), `U05` (mobile stacked URL/actions), `U30` (z-index scale), `U33` (Light+Dark), `U49` (cleanup timers/processes).

### 2B. Skill Self-Evolution Flow (Keep Improving the Standard)
Whenever a Playwright audit, screenshot inspection, or user feedback reveals a new recurring UI/UX or system pattern not in `U01–U50`:
1. Append **1 compact row** (`U51+`) to `dev-tools/autonomous-agent-kit/skills/unified-design-system/references/ui-ux-rules.csv`.
2. Register its ID in `references/ui-ux-rules.json` → `categoryRuleIndex` (and `appMainTree` if structural).
3. Sync to `~/.gemini/config/skills/unified-design-system/` and all workspace `.agents/skills/unified-design-system/`, then commit & push `dev-tools`.
