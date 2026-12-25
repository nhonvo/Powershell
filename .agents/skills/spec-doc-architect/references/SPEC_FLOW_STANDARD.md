# Standard Spec & Autonomous Flow (`SPEC_FLOW_STANDARD.md`)

> **Reference Baselines:** `nhonvo-blog/docs/` (Spec-Kit, Library-vs-Custom, 3-Device & 3-Layer Gate) + `~/dotfiles/` (`SPEC.md` Live Status Matrix & `§4.x` detail, `docs/CUSTOM_CONFIGURATIONS.md` SSOT→Runtime map, `docs/SYSTEM_LOGIC_AND_PACKAGE_AUDIT.md` Custom vs. Upstream audit, `docs/SYSTEM_SECURITY_AND_UI_UX_AUDIT.md` Threat-Surface Mermaid & Risk Matrix, `docs/plans/TEMPLATE.md` RFCs, Same-Commit Integrity) + `autonomous-dual-loop` (Dual-Agent Queue & Cron).
>
> **Core Principle — Fewer Files, Deeper Context (Lean 4-File SSOT):** Manage **only 4 core `.md` files** per repository (plus optional `docs/plans/NN-<slug>.md` only for `L`/`XL` epics) — **NEVER thin summaries!** Consolidate ALL rich technical depth (full Constitution, Master All-Flows Architecture Mega-Chart + sequence diagrams, `dotfiles`-grade `§4.x` per-domain detail, full API contracts, full DB `erDiagram`, full Env/Security matrix, and CI/CD Mermaid chart) inside `SPEC.md` and `PLAN.md` so you get zero file sprawl AND zero lost context.

---

## 1. End-to-End Unified Flow (`spec-doc-architect` + `autonomous-dual-loop`)

```mermaid
flowchart LR
    D["1. Discovery\nScan stack, routes, DB,\nscripts, tests & CI"] --> S["2. Lean 4-File /docs\nREADME · SPEC · PLAN · QUEUE"]
    S --> R{"L / XL Epic or\nRisky Restoration?"}
    R -->|Yes| RFC["2b. Feature RFC\ndocs/plans/NN-slug.md"]
    R -->|No| Q
    RFC --> Q["3. Dual-Agent Queue\ndocs/spec/QUEUE.md\n(Auditors append READY)"]
    Q --> I["4. Atomic Implement\nCode + SPEC §Status/§4.x\n+ Tests in SAME commit"]
    I --> V["5. 3-Layer Gate\nUnit · 4-Viewport E2E · Security"]
    V -->|Fail| I
    V -->|Pass| M["6. Mark VERIFIED\nCommit SHA + Proof in\ndocs/spec/QUEUE.md"]
```

---

## 2. Lean 4-File Directory Layout (Zero Redundant `.md` Files)

```text
docs/
├── README.md                  # 1. Hub: Project summary, quick CLI, links & live test status
├── spec/
│   ├── SPEC.md                # 2. Living SSOT: Constitution Laws (§1) + Live Status Matrix (§2) +
│   │                          #    Architecture (§3) + Per-Domain Detail Clarification (§4.x) +
│   │                          #    Managed Inventory (§5) + NFR Budgets (§6)
│   ├── PLAN.md                # 3. Technical Blueprint: Stack, Library vs. Custom Table,
│   │                          #    API/DB/UI/Security Contracts, CI/CD & 3-Layer Test Gate
│   └── QUEUE.md               # 4. Unified Tasks + Dual-Agent Execution Queue (replaces BOTH
│                              #    TASKS.md & EXECUTION_QUEUE.md — used by /goal & auto-loop)
└── plans/                     # Optional — ONLY for L/XL epics or risky system restorations
    ├── TEMPLATE.md            # Unified Feature RFC + Task Breakdown template
    └── NN-feature-slug.md
```

*Legacy Compatibility:* Existing repositories that already split `docs/spec/TASKS.md` and `master-roadmap/EXECUTION_QUEUE.md` remain supported via `agent-kit.config.json` (`queueFile`), but all new or refactored projects use the single `docs/spec/QUEUE.md`.

---

## 3. Non-Negotiable Governance Laws

1. **Discovery Before Authoring:** Never guess routes, schemas, config keys, or system units. Inspect the repository first.
2. **Per-Domain Detail Clarification (`SPEC.md` §2 & §4.x):** Every row in the Live Status Matrix (`ACTIVE` · `IN_PROGRESS` · `PLANNED` · `DEPRECATED` · `PURGED`) MUST point to a detailed `§4.x` clarification (exact files, config keys/flags, behavior mapping matrix, edge-case mitigations, and automated test assertion).
3. **Single Queue SSOT (`docs/spec/QUEUE.md`):** Read-only auditors (`ui-capture-auditor`, `fullstack-flow-architect`, `news-domain-scanner`) ONLY append `READY` rows. Write implementers (`queue-implementer` or `/goal`) claim 1 row (`IN_PROGRESS`), pass all gates, commit, and mark `VERIFIED` with Commit SHA + Proof.
4. **Same-Commit Spec-Code-Test Integrity:** Whenever code, config, routes, hotkeys, or services change, update `docs/spec/SPEC.md` (Status Matrix + `§4.x`), `docs/spec/QUEUE.md`, and automated tests **in the same atomic commit**.
5. **Upstream-First / Zero-Bloat (`PLAN.md`):** Evaluate official packages, native APIs, or lazy libraries before writing custom code. Never add polling loops or unnecessary client JS.
6. **3-Device Responsive Law (UI Projects):** Verify `0px` horizontal overflow and `>= 44×44px` touch targets on Samsung Galaxy S23 (`360 × 780`), Vivo X200 Ultra (`412 × 915`), and Vivo Pad 3 Pro (`682 × 1024` portrait · `1024 × 682` landscape).
7. **Standard 4-Step Feature Test Flow & 3-Layer Gate (Mandatory Before Done):**
   - **Step A (Co-Located Unit Tests):** Add/update unit tests (`vitest` / `pytest` / `./test-*.sh`) alongside every new helper, parser, state transition, or security guard.
   - **Step B (Layer 1 — Static & Unit):** Run `npx tsc --noEmit` + `npm test` (`100%` pass rate).
   - **Step C (Build, Restart & Layer 2 — 4-Viewport Visual/Flow E2E):** Run `npm run build` + restart the local production server (never test stale builds), then run targeted Playwright verification (`--route=<slug>` / `audit-flows-and-capture.mjs`) across `S23 (360×780)`, `X200 (412×915)`, `Pad 3 Pro (682×1024 & 1024×682)`, and `Desktop (1280×800)` asserting `0px` overflow, `>= 44×44px` touch targets, `0` console/page/4xx/5xx errors, and interactive feature assertions.
   - **Step D (Layer 3 — Security & Same-Commit Proof):** Run `npm audit --audit-level=high`, secret scan on build output, and `401`/path-guard checks; record exact test counts + Commit SHA in `docs/spec/QUEUE.md` and update `docs/spec/SPEC.md §2`.
8. **UI Feature Image & Media Update Flow (3-Channel Rule):**
   - **Verification Screenshots (Gitignored):** Edit UI → build & restart server → run `capture_and_verify.mjs --route=<slug>` / `audit-flows-and-capture.mjs` → inspect PNGs in `verification-captures/{pages,components,flows,mobile}/` (`keepLastRuns: 3`, never committed).
   - **App Static UI Assets & Social OG (`public/` & `/api/og`):** Prefer inline icon SVGs (`lucide-react`); commit static brand/manifest assets in `public/` in the same feature commit; auto-generate OG social cards via `next/og` (`/api/og`).
   - **Content / CMS / Vault Media:** Upload via Admin/CMS (WebP) or external content repo → push/sync via webhook or sync CLI so runtime storage stays aligned with SSOT.
9. **2-Lane Spec Inbox & 5-Stage Clarify Enrichment (`DRAFT → READY`):**
   - Keep the main chat clean as a **Spec & Review Space**: fix tiny `S` (<15m) items inline (`0` subagent overhead); drop `M`/`L`/`XL` ideas as `DRAFT` in `docs/spec/QUEUE.md`.
   - **5-Stage Clarify Context-Enrichment Pipeline (`spec-clarifier`, Read-Only · `flash`):**
     `1. Request Input` → `2. Related .md Specs (SPEC/PLAN/QUEUE/plans)` → `3. Codebase Grounding (exact files/symbols/tests)` → `4. Web Research (official docs, upstream libs, UX/security pitfalls)` → `5. Enriched .md Output (docs/plans/NN-slug.md + SPEC §4.x + promote DRAFT → READY)`.
   - Approved `READY` rows are executed by `queue-implementer` (`model: inherit`) or `/goal`.
10. **Standardized Env Governance (`dev-hub` Vault):** Register every project's production/local env variables in **`dev-hub`** (`ServiceEnvConfigTab` / encrypted `service_env_vars` table) and document key names in `docs/spec/PLAN.md §4` + `.env.example` — never hardcode or commit secret values.
11. **Isolated Markdown Data Standard (`MD_CONTENT_STANDARD.md`):** Keep Markdown vaults (e.g. `nhonvo/learning`) 100% isolated as pure data repos (zero app code) using portable YAML frontmatter + writing style compatible with **Obsidian**, **Legacy Quartz 5**, and **`nhonvo-blog`**, verified via the 5-Point MD Gate before sync.

---

## 4. Bundled Templates (6 Total)

| Template | Target Path | Purpose |
| :--- | :--- | :--- |
| `GEMINI.template.md` | `GEMINI.md` *(repo root)* | **Always-on agent rule** auto-loaded every session so agents always read & sync `docs/spec/*` |
| `docs.README.template.md` | `docs/README.md` | Concise hub, live status & CLI cheat sheet |
| `SPEC.template.md` | `docs/spec/SPEC.md` | Constitution + Live Status Matrix + Master Mega-Chart + `§4.x` details + Inventory + NFRs |
| `PLAN.template.md` | `docs/spec/PLAN.md` | Stack, Library vs. Custom table, API/DB ER/Security Threat-Surface & 3-Layer Gate |
| `QUEUE.template.md` | `docs/spec/QUEUE.md` | Unified `/goal` Waves + Dual-Agent Execution Queue |
| `FEATURE_RFC.template.md` | `docs/plans/TEMPLATE.md` | Optional `L`/`XL` Feature RFC & Task Breakdown |

---

## 5. Migration Guide (Legacy Multi-Doc Repo → Lean 4-File Standard)

Use this 5-step checklist to migrate any existing project (e.g. `nhonvo-blog`, `finance-dashboard`, `dev-hub`) from the legacy 13+ `.md` layout (`docs/*.md` + `docs/spec/{CONSTITUTION,SPEC,PLAN,TASKS}.md` + `master-roadmap/EXECUTION_QUEUE.md`) to the Lean 4-File SSOT with **zero data loss**:

1. **Audit & Inventory Existing Docs:** List all `docs/**/*.md`, `master-roadmap/**/*.md`, and root draft `.md` files. Identify unique facts (Constitution rules, API endpoints, DB tables, security guards, open/verified tasks, CLI commands).
2. **Consolidate into the 4 Core Files:**
   - `docs/spec/CONSTITUTION.md` + `docs/spec/SPEC.md` + `docs/ARCHITECTURE_AND_FLOWS.md` + `docs/GLOBAL_CONFIG_AND_UI.md` → **`docs/spec/SPEC.md`** (`§1` Constitution, `§2` Live Status Matrix, `§3` Architecture Mermaid, `§4.x` Per-Domain Details, `§5` Inventory, `§6` NFRs).
   - `docs/spec/PLAN.md` + `docs/API_CONTRACTS.md` + `docs/DATABASE_AND_CACHE.md` + `docs/SECURITY_AND_DEVTOOLS.md` + `docs/TEST_CICD_AND_CLI.md` → **`docs/spec/PLAN.md`** (Stack, Library vs. Custom table, compact API/DB/Security contracts, 3-Layer Gate & Cutover checklist).
   - `docs/spec/TASKS.md` + `master-roadmap/EXECUTION_QUEUE.md` → **`docs/spec/QUEUE.md`** (preserve verified commits/proofs + all open `READY` stories in one table).
   - Shrink **`docs/README.md`** to a concise hub + CLI cheat sheet pointing to the 3 `docs/spec/` files.
   - Copy `FEATURE_RFC.template.md` → `docs/plans/TEMPLATE.md` (migrate any active `L`/`XL` `master-roadmap/tasks/EPIC-*.md` into `docs/plans/` if still open).
3. **Update Automation Config:** In `agent-kit.config.json`, set:
   ```json
   "specDir": "docs/spec",
   "queueFile": "docs/spec/QUEUE.md",
   "breakdownDir": "docs/plans"
   ```
   (remove deprecated `"tasksFile"`).
4. **Prune Redundant Files:** Delete the superseded legacy `docs/*.md`, `docs/spec/{CONSTITUTION,TASKS}.md`, and `master-roadmap/` once all facts are confirmed in the 4 core files.
5. **Sync Skills & Verify:** Run `bootstrap.sh <project>` (without `--force` to keep your customized docs) to refresh `.agents/skills/{spec-doc-architect,autonomous-dual-loop}`, then verify `git status` shows only the clean 4-file layout.
