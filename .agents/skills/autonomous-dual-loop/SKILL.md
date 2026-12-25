---
name: autonomous-dual-loop
description: "Unified Autonomous Dual-Agent Operating System (Capture -> Audit -> Multi-Source Research -> Big-Feature RFC/Queue -> Implement -> Verify -> Cron) aligned 1:1 with spec-doc-architect's Lean 4-File Standard (docs/spec/{SPEC.md, PLAN.md, QUEUE.md} + docs/plans/ RFCs) and agent-kit.config.json."
---

# Autonomous Dual-Loop Skill (Aligned with `spec-doc-architect`)

Use this skill to configure and run the continuous Dual-Agent engineering loop across any repository, directly operating on **`spec-doc-architect`'s Lean 4-File Standard**:
- **`docs/spec/SPEC.md`** — Constitution laws (`§1`), Live Status Matrix (`§2`), Detailed Per-Domain Specs (`§4.x`), Inventory & NFRs.
- **`docs/spec/PLAN.md`** — Stack, Library vs. Custom guardrails, API/DB/Security contracts, and 3-Layer Verification Gate.
- **`docs/spec/QUEUE.md`** — **Single unified Tasks + Dual-Agent Execution Queue** (replaces separate `TASKS.md` + `EXECUTION_QUEUE.md` so there are fewer `.md` files and zero sync drift).
- **`docs/plans/NN-<slug>.md`** *(optional)* — Only created for `L`/`XL` epics or risky restorations (using `FEATURE_RFC.template.md`).

---

## 1. Lean Spec ↔ Queue SSOT Protocol (Fewer `.md` Files, Zero Drift)

1. **Spec-First Check:** On startup, read `agent-kit.config.json` (`specDir`, `queueFile`, `breakdownDir`).
   - **Default (Lean 4-File Standard):** `queueFile` is `docs/spec/QUEUE.md` and `breakdownDir` is `docs/plans`.
   - If `docs/spec/` does not exist yet, invoke **`spec-doc-architect`** first to scaffold the 4-file baseline (`docs/README.md`, `docs/spec/{SPEC,PLAN,QUEUE}.md`).
   - **Legacy Repo Fallback:** If an older repo still uses `docs/spec/TASKS.md` + `master-roadmap/EXECUTION_QUEUE.md`, honor `queueFile` in `agent-kit.config.json` and keep `TASKS.md` checkboxes synced in the same commit.
2. **Strict Zero-Crossing Division of Labor:**
   - **Read-Only Auditors (`ui-capture-auditor`, `fullstack-flow-architect`, `news-domain-scanner`, `e2e-qa-verifier`):** NEVER edit `src/**`. Run probes/web research against `unified-design-system` (`ui-ux-rules.csv` `U01–U70`), emit machine-readable `docs/spec/UI_DRIFT_REPORT.json` when UI/UX drift is found, append deduplicated `READY` rows to `docs/spec/QUEUE.md`, and create `docs/plans/NN-<slug>.md` **only** for `L`/`XL` epics (keep `S`/`M` items inline in `QUEUE.md` — no extra `.md` files!).
   - **Write Implementers (`queue-implementer`, `learning-crawler`, `data-crawler-enricher`):** Claim 1 `READY` row (`IN_PROGRESS`), implement respecting `SPEC.md §1`, `PLAN.md`, and `ui-ux-rules.csv` (`categoryRuleIndex` JIT check). **Default = `fast` mode (§2B):** run `npx tsc --noEmit && npm test`, commit locally, and mark `BUILT` (holding `next build`, Playwright, `git push`, & deploy for the batched `ship` wave). On **`ship`**, pass the full 3-Layer Verification Gate, sync `SPEC.md` (`§2` & `§4.x`), push, deploy, and promote `BUILT` → `VERIFIED` with Commit SHA + Proof.

---

## 2. Mandatory Personal Device Viewports & Organized Capture Hygiene

Read `agent-kit.config.json` in the project root:
- **Mandatory Viewports:**
  - `s23-mobile`: `360 × 780` (Samsung Galaxy S23 strict narrow baseline)
  - `x200-mobile`: `412 × 915` (Vivo X200 Ultra)
  - `pad3-portrait`: `682 × 1024` (Vivo Pad 3 Pro Portrait)
  - `pad3-landscape`: `1024 × 682` (Vivo Pad 3 Pro Landscape)
  - `desktop`: `1280 × 800`
- **Organized Capture Folders** (always gitignored in `verification-captures/` or `audit-captures/`):
  - `pages/` — full-route desktop screenshots
  - `components/` — query-state & component captures (modals, drawers, empty states; assert zero duplicate `<aside>` sidebars and zero pre-filter pagination empty bugs)
  - `flows/` — interactive multi-step user flows (`⌘K`, Theme Picker, Share/QR, Editor toggle)
  - `mobile/` — `360×780` & `412×915` captures (`0px` horizontal overflow, `>= 44×44px` touch targets, `min-w-0 flex-1 overflow-hidden` on narrow headers)
- **3-Channel UI Image & Media Flow:** (1) QA screenshots stay gitignored in `verification-captures/` (re-captured after build/restart); (2) static UI/brand images live in `public/` (prefer inline SVG icons & dynamic `/api/og`); (3) content/vault media updates via Admin WebP upload or content SSOT repo + webhook/sync CLI.
- **Auth Seeding:** Support both REST Bearer JWT (`localStorageKeys`) and **HttpOnly Cookie Auth** (`auth.mode: "cookie"`, `loginEndpoint`) while keeping `publicRoutes` unauthenticated.
- **Standard 4-Step Test Flow:** (A) Co-located unit tests → (B) Layer 1 (`tsc` + unit `100%`) → (C) Rebuild + restart server → Layer 2 targeted 4-viewport Playwright (`0px` overflow, `0` `pageerror`/`console.error`/`HTTP >= 400`, `0` dead `<a href="/...">` links) → (D) Layer 3 (`npm audit --audit-level=high` + secret scan + `401` guards) → record exact proof in `docs/spec/QUEUE.md`.

---

## 2B. Fast & Lean Two-Tier Execution Modes (`fast` / `verify` / `ship` — Cuts Time ~60% & Tokens ~65%)

To eliminate redundant per-story `next build` / Playwright / Vercel deploys and quadratic step-context growth:

| Mode | When to Use | Per-Story Actions | Queue Transition | Target Budget |
| :--- | :--- | :--- | :---: | :---: |
| **`fast` *(default for sprints)*** | Multi-story feature sprints & local iteration | Parallel-read exact target files → implement + **strict unit tests** → **1 chained command** (`npx tsc --noEmit && npm test`) → local git commit (**holds `next build`, Playwright, `git push`, & Vercel deploy**) | `READY` → `BUILT` | `~2–3 min` (`<= 30` steps) |
| **`verify`** | High-risk UI change needing local visual check | `fast` + `npm run build` + reusable Playwright verification script (still holds `git push` & Vercel deploy) | `READY` → `VERIFIED_LOCAL` | `~4 min` (`<= 40` steps) |
| **`ship` *(Batched Wave Gate)*** | End of wave (`e2e-qa-verifier` on all `BUILT` rows) | **1×** `npm run build`, **1×** 4-viewport Playwright sweep across all changed routes, promote all `BUILT` → `VERIFIED` in `QUEUE.md` & `SPEC.md`, `git push`, and **1×** `vercel build --prod --yes && vercel deploy --prebuilt --prod --yes` | `BUILT` → `VERIFIED` | `~3 min` for entire wave |

**Mandatory Subagent Token-Hygiene Rules:**
1. **Parent Grounding:** Pass exact target file paths & line ranges in the subagent prompt so the subagent skips blind `find`/exploration turns.
2. **Parallel Reads & Cohesive Edits:** Batch independent `read_file` calls in 1 turn; write clean full modules instead of 20+ fragmented micro-edits.
3. **Chained Commands:** Combine `npx tsc --noEmit && npm test` into a single `run_command` call.
4. **Model Tiering:** Use `model: "flash"` for `spec-clarifier`, research, and pure doc/unit-test tasks; reserve `inherit` for complex UI/architecture.

---

## 3. Incremental State & Anti-Loop Hygiene (`scan-state.json`)

- Store `lastCleanCommit`, audited route hashes, and markdown/data enrichment cursors (`processedFiles` map of `relPath -> sha256`) in `scan-state.json` (gitignored).
- Never re-scan unchanged commits or re-enrich unchanged files on consecutive cron ticks.
- **Auto MD Enrich & Sync (`MD_CONTENT_STANDARD.md`):** On `crawlerEnricher` ticks or explicit user enrich/sync requests, automatically run `node scripts/enrich-md-batch.mjs --dry-run` → `--apply --limit=10` → `npx --yes tsx --env-file=.env.local scripts/sync-vault-to-db.ts` (and proactively offer to run it whenever related `.md` vault tasks finish).

---

## 4. Native Antigravity Agent & Cron Execution (No Brittle Raw `crontab`)

1. **Valid Antigravity Agent Layout:** Custom agents live in `.agents/agents/<slug>/agent.md` (workspace) or `~/.gemini/config/agents/<slug>/agent.md` (global) with YAML frontmatter (`name`, `description`, `tools: [...]`).
2. **In-Session Config-Driven Crons (`schedule` tool):**
   - Read `agent-kit.config.json` → `executionMode.mode` (`"full"` vs `"maintenance"`) and `crons`.
   - Register active crons via the native `schedule` tool (`uiScanner`, `queueImplementer`, `architectureAndNews`, `crawlerEnricher`, `codeQualityAuditor`, `releaseVerifier`).
   - Ensure the local server (`appUrl`) is running (`IsDaemon: true`), run one initial scan/queue sync, and dispatch subagents cleanly.
3. **Background Standing Sidecar Automations (`automation` skill):**
   For unattended OS-level schedules outside an active chat, create `~/.gemini/config/sidecars/<id>/sidecar.json` (`"builtin": "schedule"`, `CRON_TZ=Asia/Ho_Chi_Minh`, `agentapi new-conversation -- <self-contained prompt>`) with least-privilege `agent_permissions`.


---

## Multi-Step Deep Discovery & Big-Feature Multi-Spec Pipeline (No More Tiny-Only Scans)

When running Discovery / Research crons (or `news-domain-scanner`), **do NOT limit scans to minor UI tweaks or 10-line bug fixes**. Execute this **4-Step Deep Research → Multi-Spec Epic Pipeline** across active workspace projects:

### Step 1 — Deep Codebase & Architecture Scan
- Read `docs/spec/SPEC.md`, `docs/spec/PLAN.md`, `docs/spec/QUEUE.md`, and recent commits.
- Identify **structural capability gaps** (missing workflows, observability, AI/automation features, offline/sync, performance bottlenecks, security/auth gaps, or mobile-first UX gaps) rather than only cosmetic micro-fixes.

### Step 2 — Multi-Source Internet Research (`search_web`)
Run **at least 3 distinct research queries** before authoring any big feature spec:
1. **Industry News & 2026 Best Practices:** Latest framework/UX/architecture trends for the target domain (e.g., Next.js 15/16 App Router patterns, mobile PWA ergonomics, developer control planes, digital garden UX, career-guidance AI).
2. **Open-Source GitHub Repo Solutions:** Search GitHub repositories & OSS implementations solving the same problem (compare architecture, libraries, and proven patterns — prefer battle-tested libraries over reinventing).
3. **New Tech & Tooling Upgrades:** Evaluate modern primitives (e.g., Neon branching/realtime, Cloudflare Tunnels, WebSockets/SSE streaming, local-first IndexedDB/SQLite, structured AI workflows, Playwright visual regression).

### Step 3 — Author a Big-Feature Multi-Spec RFC (`docs/plans/NN-<slug>.md`) + Epic Breakdown
- Write a complete **`L`/`XL` Feature RFC** in `docs/plans/NN-<slug>.md` containing:
  - Problem statement & research citations (OSS repos / articles / tech benchmarks).
  - Architecture diagram (Mermaid `flowchart` / `sequenceDiagram`).
  - Data / API / DB / Security contracts & mobile 3-device UX (`360×780`, `412×915`, `682×1024`).
  - Phased multi-story breakdown (3–6 cohesive `READY` stories in `docs/spec/QUEUE.md` referencing `RFC NN`, ordered from foundation → API → UI → tests).
- Never duplicate existing `READY`, `BUILT`, or `VERIFIED` stories.

### Step 4 — Multi-Project Rotation Roster
Rotate Discovery & Implementation across all active workspace repositories:
1. **`dev-hub`** (`/home/truongnhon/projects/dev-hub`) — Cloud control plane, uptime, CI/CD, tunnels, env vault.
2. **`dev-tools`** (`/home/truongnhon/projects/dev-tools`) — Local Studio cockpit, app/port manager, skill store, AI tooling.
3. **`uni-career-compass-platform`** (`/home/truongnhon/projects/uni-career-compass-platform`) — Career guidance, roadmaps, AI mentor, student UX.
4. **`nhonvo-blog`** (`/home/truongnhon/projects/nhonvo-blog`) — Digital garden, Obsidian vault sync, search, offline reader, KaTeX/MD UX.
5. **`finance-dashboard`** (`/home/truongnhon/projects/finance-dashboard`) — Personal finance, ledger, budgets, wealth, cold-start resilience.


---

## Subagent Delegation & `spec-doc-architect` Alignment (Mandatory)

Both **Scan/Discovery** and **Implementation** MUST align 1:1 with **`spec-doc-architect`** (Lean 4-File Standard: `docs/spec/{SPEC.md, PLAN.md, QUEUE.md}` + `docs/plans/NN-<slug>.md`) and delegate cleanly via `invoke_subagent` whenever running multi-step autonomous loops:

| Phase | Subagent Type (`invoke_subagent`) | Responsibility & Output |
| :--- | :--- | :--- |
| **1. Deep Discovery & Research** | `news-domain-scanner` (read-only) | Runs 3-source `search_web` (2026 news, GitHub OSS repos, new tech) → authors `L`/`XL` RFC in `docs/plans/NN-<slug>.md` + appends phased `READY` stories to `docs/spec/QUEUE.md`. |
| **2. Architecture & Spec Sync** | `fullstack-flow-architect` (read-only) | Audits FE/BE contracts, aligns `SPEC.md` ↔ `PLAN.md` ↔ `QUEUE.md` with `spec-doc-architect`, and verifies zero duplicate or drifting specs. |
| **3. Fast Implementation** | `queue-implementer` (write) | Claims 1 `READY` row → implements + co-located unit tests → runs `tsc --noEmit && npm test` → marks `BUILT` → commits locally. |
| **4. Visual & Release Gate** | `ui-capture-auditor` / `e2e-qa-verifier` | Captures 4-viewport screenshots (`360×780`, `412×915`, `682×1024`, `1024×682`), verifies `0px` overflow & `0` console/4xx/5xx errors, and gates `ship` (`BUILT` → `VERIFIED`). |
