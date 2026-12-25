# Project Rules & Always-On Spec Protocol (`GEMINI.md`)

> **Always-On Rule (Auto-Loaded Every Session):** Every agent or developer working in this repository MUST follow the **Lean 4-File Spec Standard** (`docs/README.md`, `docs/spec/SPEC.md`, `docs/spec/PLAN.md`, `docs/spec/QUEUE.md`, plus optional `docs/plans/NN-<slug>.md` for `L`/`XL` epics).

---

## 1. Mandatory Spec-First Workflow (Every Prompt / Task)
1. **Read Spec Before Coding:** Before editing any code, config, route, or UI, inspect:
   - `docs/spec/SPEC.md` (`§1` Constitution laws, `§2` Live Status Matrix, `§3` Architecture Mega-Chart, `§4.x` domain details).
   - `docs/spec/PLAN.md` (API/DB/Security contracts, Library vs. Custom rules, 3-Layer Verification Gate).
   - `docs/spec/QUEUE.md` (check open `READY` / `IN_PROGRESS` stories to avoid duplicate work).
2. **Same-Commit Spec-Code-Test Integrity (Non-Negotiable):**
   - Whenever code, config, routes, hotkeys, or services change, update `docs/spec/SPEC.md` (`§2` Status Matrix + `§4.x` detail), mark the story `VERIFIED` in `docs/spec/QUEUE.md` (with Commit SHA + Verification Proof), and add/update automated tests **in the same atomic commit**.
3. **Fewer `.md` Files, Deep Context:** Keep `S`/`M` stories inline in `docs/spec/QUEUE.md`. Only create a Feature RFC in `docs/plans/NN-<slug>.md` for `L`/`XL` epics or risky changes. Never create stray root-level draft `.md` files.

---

## 2. Personal 3-Device Responsive & 3-Layer Verification Gate
1. **3-Device Responsive Law (UI Projects):** `0px` horizontal overflow (`scrollWidth <= innerWidth`) and `>= 44×44px` touch targets on:
   - Samsung Galaxy S23 (`360 × 780`)
   - Vivo X200 Ultra (`412 × 915`)
   - Vivo Pad 3 Pro Portrait (`682 × 1024`) & Landscape (`1024 × 682`)
2. **Standard 4-Step Test Flow & 3-Layer Gate Before Marking `VERIFIED`:**
   - **Step A (Co-Located Tests):** Add/update unit tests alongside every new helper, parser, state logic, or auth/path guard.
   - **Step B (Layer 1 — Static & Unit):** Typecheck + unit tests (`100%` pass rate).
   - **Step C (Build, Restart & Layer 2 — Visual/E2E/Live):** Build (`npm run build`) + restart local server, then run targeted Playwright capture (`--route=<slug>`) verifying `0px` overflow, `>= 44px` targets, `0` console/page/4xx/5xx errors, and feature assertions (or live idempotent `./install.sh` + `./test-*.sh`).
   - **Step D (Layer 3 — Security & Proof):** `npm audit --audit-level=high`, zero leaked secrets, `401` auth/path guards, and log exact test proof + Commit SHA in `docs/spec/QUEUE.md` + `docs/spec/SPEC.md §2`.

---

## 3. Capture Hygiene, UI Image Flows & Autonomous Queue Rules (`agent-kit.config.json`)
1. **3-Channel UI Image & Media Update Flow:**
   - **Verification Screenshots (Gitignored):** Never commit screenshots. Keep `verification-captures/`, `audit-captures/`, and `scan-state.json` in `.gitignore` (`keepLastRuns: 3`). After UI edits, build/restart and run targeted `--route=<slug>` capture.
   - **App Static Assets & OG:** Prefer inline SVG icons (`lucide-react`); commit static brand/manifest images in `public/` in the same commit; rely on dynamic `/api/og` (`next/og`) for social cards.
   - **Content / Vault Media:** Upload via Admin/CMS (WebP) or content repo SSOT and sync via webhook/CLI.
2. **Anti-Loop:** Skip re-scanning unchanged commits (`lastCleanCommit` in `scan-state.json`) unless `--force` is passed. Never re-file an issue already `READY`, `IN_PROGRESS`, or recently `VERIFIED` in `docs/spec/QUEUE.md`.
3. **2-Lane Spec Inbox & 5-Stage Clarify Enrichment:** Fix `S` (<15m) tasks inline (`0` handoff overhead). For `M`/`L`/`XL` work, drop as `DRAFT` in `docs/spec/QUEUE.md` → `spec-clarifier` (`flash`) enriches via **`Request Input → Related .md Specs → Codebase Grounding → Web Research → Enriched .md RFC`** (`docs/plans/NN-<slug>.md` + `READY`) → `queue-implementer` executes & verifies.
4. **Standardized Env Governance (`dev-hub`):** Register all project env variables in `dev-hub`'s encrypted Service Env Vault (`prod` / `local`) and document key names in `docs/spec/PLAN.md §4` + `.env.example`.
5. **MD Content Enrich & Sync Auto-Rule (`MD_CONTENT_STANDARD.md`):**
   - When asked to enrich/sync vault `.md` notes (or on `crawlerEnricher` cron), automatically run: `node scripts/enrich-md-batch.mjs --dry-run` → `node scripts/enrich-md-batch.mjs --apply --limit=10` → `npx --yes tsx --env-file=.env.local scripts/sync-vault-to-db.ts` (or `npm run vault:enrich-sync`).
   - Whenever touching vault `.md` files during a related task, **proactively ask** the user if they want to run the safe additions-only enrich + incremental Neon sync pipeline.
6. **User Input Priority:** If the user sends a direct fix/feature request while crons are idle or running, execute it immediately and log/update the corresponding row in `docs/spec/QUEUE.md` + `docs/spec/SPEC.md` so the SSOT never drifts.
7. **Default Execution Mode = `fast` (`BUILT` → Batched `ship` `VERIFIED`):** Unless the user explicitly says `ship` / `deploy` / `verify`, ALL story implementations MUST default to **`fast` mode**: parallel-read target files → implement + strict unit tests → run `npx tsc --noEmit && npm test` (100% green) → commit locally with `QUEUE.md` marked **`BUILT`**, **holding `npm run build`, Playwright, `git push`, and Vercel deploy** for a single batched `ship` wave (`BUILT` → `VERIFIED`).

---

## 4. Dual-Presentation Links & Branch Guardrails
- Always present `.md` deliverables with both clickable `file:///` absolute URIs and copyable workspace-relative paths.
- Never push to protected `main` if `branches.protectMain` is `true` in `agent-kit.config.json`.

---

## 5. Unified Design System Rule (`unified-design-system` & `DESIGN_SYSTEM_STANDARD.md`)
- All web apps MUST follow the single **`DESIGN_SYSTEM_STANDARD.md`** baseline (synthesized from `finance-dashboard` & `dev-hub`): Indigo/Cool-Slate semantic tokens (`--canvas`, `--surface`, `--surface-subtle`, `--border`, `--border-strong`, `--text-primary/secondary/muted`, `--accent`, `--accent-surface`, `--ok/warn/danger/info` + `*-surface`), `Inter` + `JetBrains Mono` + `.tabular-nums`, flat `1px` border-first cards (`rounded-xl`), global `6px` custom scrollbar, `48–52px` calm sticky navbar, collapsible/floating sidebar with `240ms` GPU drawer transitions, `>= 44×44px` mobile touch targets, and `text-base sm:text-[13px]` mobile inputs.
- **Zero Hardcoded Colors:** Never write `bg-slate-*`, `text-gray-*`, `border-zinc-*`, or raw hexes in UI components when a semantic token exists.
- Invoke skill **`unified-design-system`** (`audit` or `fix` in `fast` mode → batched `ship`) whenever building or refactoring UI components, shells, or themes.
