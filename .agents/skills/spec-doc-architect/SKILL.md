---
name: spec-doc-architect
description: Lean 4-File Standard Spec Flow (synthesized from nhonvo-blog + dotfiles) aligned 1:1 with autonomous-dual-loop. Scans any codebase (Web/Full-Stack or System/Dotfiles/CLI) and generates only 4 core Markdown files (docs/README.md, docs/spec/SPEC.md, docs/spec/PLAN.md, docs/spec/QUEUE.md) plus optional docs/plans/ RFCs for L/XL epics — zero duplicate task lists, zero root clutter.
---

# Spec-Doc Architect Skill (Lean 4-File Standard Spec Flow)

Use this skill whenever onboarding, redesigning, auditing, or preparing any repository (Web/Full-Stack **or** System/Dotfiles/CLI) for `/goal` or **`autonomous-dual-loop`** execution.

It synthesizes `nhonvo-blog` (Spec-Kit, Library-vs-Custom, 3-Device & 3-Layer Gate) + `~/dotfiles` (Live Status Matrix, `§4.x` per-domain detail clarification, RFC plans, Same-Commit Integrity) into **only 4 core `.md` files** so you never maintain redundant docs or sync duplicate queues.

> **Bundled Reference & Templates (inside this skill folder):**
> - Playbook: `references/SPEC_FLOW_STANDARD.md`
> - Always-On Agent Rule: `templates/GEMINI.template.md` *(ALWAYS install to repo root `GEMINI.md` so every future agent session automatically reads and enforces `docs/spec/*`!)*
> - Spec Templates: `templates/docs.README.template.md`, `templates/SPEC.template.md`, `templates/PLAN.template.md`, `templates/QUEUE.template.md`, `templates/FEATURE_RFC.template.md`
> - **Paired Skill:** `autonomous-dual-loop` (reads/writes the exact same `docs/spec/QUEUE.md` & `docs/spec/SPEC.md`).

---

## 1. End-to-End Unified Flow (`spec-doc-architect` ↔ `autonomous-dual-loop`)

```mermaid
flowchart LR
    D["1. Discovery\nScan stack, routes, DB,\nscripts, tests & CI"] --> S["2. Lean 4-File /docs\nREADME · SPEC · PLAN · QUEUE"]
    S --> R{"L / XL Epic or\nRisky Restoration?"}
    R -->|Yes| RFC["2b. Feature RFC\ndocs/plans/NN-slug.md"]
    R -->|No| Q
    RFC --> Q["3. Unified Queue\ndocs/spec/QUEUE.md\n(/goal + auto-loop)"]
    Q --> I["4. Atomic Implement\nCode + SPEC §2/§4.x\n+ Tests in SAME commit"]
    I --> V["5. 3-Layer Gate\nUnit · 4-Viewport E2E · Security"]
    V -->|Fail| I
    V -->|Pass| M["6. Mark VERIFIED\nCommit SHA + Proof in QUEUE.md"]
```

---

## 2. Codebase Discovery Phase (Always Scan First — Never Guess)

Before writing a single doc, inspect the target repository:
1. **Stack & Entrypoints:** `package.json` / `*.csproj` / `pyproject.toml` / `install.sh`, framework configs, `.env.example`.
2. **Data, API & System Surface:** DB schema, API routes/controllers, or system scripts/units (`core/`, `desktop/`, `hardware/`, `bin/`).
3. **UI & Navigation (Web/UI):** Layouts, sidebars, mobile nav, theme tokens, interactive pages.
4. **DevTools, Tests & CI/CD:** `.devcontainer/devcontainer.json`, `.github/workflows/`, `agent-kit.config.json`, test scripts.

---

## 3. Lean 4-File Output Structure (Mandatory — Zero Bloat)

Generate or consolidate into **4 core `.md` files** (remove redundant root-level draft `.md` files once migrated):

```text
docs/
├── README.md                  # 1. Hub: Project summary, quick CLI, links & live test status
├── spec/
│   ├── SPEC.md                # 2. Living SSOT: Constitution Laws (§1) + Live Status Matrix (§2) +
│   │                          #    Architecture (§3) + Detailed §4.x Per-Domain Clarification +
│   │                          #    Managed Inventory (§5) + NFR Budgets (§6)
│   ├── PLAN.md                # 3. Technical Blueprint: Stack, Library vs. Custom Table,
│   │                          #    API/DB/UI/Security Contracts, CI/CD & 3-Layer Test Gate
│   └── QUEUE.md               # 4. Unified Tasks + Dual-Agent Execution Queue (replaces BOTH
│                              #    TASKS.md & EXECUTION_QUEUE.md)
└── plans/                     # Optional — ONLY for L/XL epics or risky system restorations
    ├── TEMPLATE.md            # From templates/FEATURE_RFC.template.md
    └── NN-feature-slug.md
```

*Legacy Compatibility:* If an existing repo already maintains `docs/spec/TASKS.md` + `master-roadmap/EXECUTION_QUEUE.md`, preserve or migrate only when requested.

---

## 4. Governance & Writing Standards (Fewer Files, Deep Context — Never Thin Summaries!)

1. **Deep Context Rule (Zero Information Loss):** Fewer `.md` files does **NOT** mean thin bullet points!
   - `docs/spec/SPEC.md` MUST include:
     - **Full Constitution (`§1`)** — all non-negotiable UI, 3-device, security, zero-overhead, local-first AI, and spec-sync laws.
     - **Live Status Matrix (`§2`)** — every domain with `Live Status`, monitored files/nodes/keys, `§4.x` pointer, and automated test assertion.
     - **Master All-Flows Architecture Mega-Chart + Critical Sequence Diagrams (`§3`)** — ONE big comprehensive Mermaid diagram connecting Clients → Edge/Auth → Core Engines → DB/Cache → External Webhooks → CI/CD, plus focused Mermaid diagrams for major user/system flows.
     - **Deep `dotfiles`-Style Per-Domain Specs (`§4.1`, `§4.2`, …)** — exact source files, full config/node/key contracts, Page/Viewport Matrix, complete Behavior & Mapping Matrix (`Trigger → Action → Mechanism → Output`), Edge Cases/Conflicts & Mitigations, and Verification Assertions.
     - **SSOT → Runtime Deployment Map + Custom Logic vs. Upstream Packages Inventory (`§5`)** *(from `dotfiles/docs/CUSTOM_CONFIGURATIONS.md` & `SYSTEM_LOGIC_AND_PACKAGE_AUDIT.md`)* & **NFR Budgets (`§6`)**.
   - `docs/spec/PLAN.md` MUST include:
     - **Tech Stack & Library vs. Build-From-Scratch Matrix (`§1`)**
     - **Complete API / CLI Contracts (`§2`)**
     - **Full Database Mermaid `erDiagram`, Indexes & Multi-Tier Caching (`§3`)**
     - **Security Threat-Surface Mermaid, Risk Findings Matrix, DevTools & Full Env Matrix (`§4`)** *(from `dotfiles/docs/SYSTEM_SECURITY_AND_UI_UX_AUDIT.md`)*
     - **CI/CD Mermaid Flowchart, 3-Layer Verification Gate & Production Cutover Checklist (`§5`)**
2. **Whole-App UI/UX & 3-Device Baseline (`unified-design-system` `U01–U70`):** Reference `unified-design-system`'s `ui-ux-rules.csv` & `appMainTree` (`ui-ux-rules.json`) as the mandatory baseline in `SPEC.md §1` & `PLAN.md` (Scrollbar, 52px Navbar, 220px Sidebar/4-tab BottomNav, Login/SignUp/Profile/Admin, Search/Notify/Pagination, 1-hop Detail, and `0px` overflow / `>= 44×44px` touch targets / `0` `< 16px` mobile zoom warnings on Samsung Galaxy S23 `360×780`, Vivo X200 Ultra `412×915`, and Vivo Pad 3 Pro `682×1024` & `1024×682`). When `docs/spec/UI_DRIFT_REPORT.json` exists, synthesize grouped findings into `docs/spec/QUEUE.md` `READY` rows (and `docs/plans/NN-ui-alignment.md` for `L`/`XL` epics).
3. **Security, DevTools & Local-First AI:** `.devcontainer` on `dev-shared-net`, zero secrets in Git, least-privilege CI (`permissions: contents: read`), local `agy` CLI (`$0` API tokens) with deterministic DB/FTS fallback in cloud prod.
4. **Standard 4-Step Test Flow & Same-Commit Integrity:** For every feature/fix: (A) add co-located unit tests, (B) pass Layer 1 (`tsc` + `vitest`), (C) rebuild + restart server and pass Layer 2 (targeted 4-viewport Playwright E2E with `0px` overflow & `0` errors), (D) pass Layer 3 (`npm audit` + `401`/path guards) — then update `docs/spec/SPEC.md` (`§2` & `§4.x`) and mark `VERIFIED` in `docs/spec/QUEUE.md` in the **same atomic commit**.
5. **3-Channel UI Image & Media Update Flow:** Whenever a UI feature touches visuals:
   - **QA Screenshots** → `verification-captures/{pages,components,flows,mobile}/` (gitignored, regenerated after build/restart via `--route=<slug>`).
   - **Static UI / Brand Assets & OG** → prefer inline SVG icons; commit static assets under `public/` in the same commit; use dynamic `/api/og` (`next/og`) for social cards.
   - **Content / Vault Media** → upload via Admin/CMS (WebP) or content SSOT repo and sync via webhook/CLI.
6. **5-Stage Clarify Context-Enrichment Pipeline (`spec-clarifier`):** Whenever clarifying a `DRAFT` spec (`M`/`L`/`XL`), always enrich context in strict order:
   `1. Request Input` → `2. Related .md Specs (SPEC/PLAN/QUEUE)` → `3. Codebase Grounding (exact files/symbols/tests)` → `4. Web Research (official docs, upstream libs, UX/security pitfalls)` → `5. Enriched .md Spec Output (docs/plans/NN-slug.md + SPEC §4.x + QUEUE READY)`.
7. **Auto MD Enrich & Sync Trigger (`references/MD_CONTENT_STANDARD.md`):** On explicit vault enrich/sync requests or `crawlerEnricher` cron, run `enrich-md-batch.mjs --dry-run` → `--apply --limit=10` → `sync-vault-to-db.ts` automatically; on related `.md` tasks, proactively ask the user before running `--apply` + sync.

---

## 5. Migrating an Existing Project to the Lean 4-File Standard

When upgrading a legacy repo (`docs/*.md` + `docs/spec/{CONSTITUTION,SPEC,PLAN,TASKS}.md` + `master-roadmap/EXECUTION_QUEUE.md`):
1. **Merge without data loss:**
   - `CONSTITUTION.md` + `SPEC.md` + Architecture/UI docs → `docs/spec/SPEC.md` (`§1` Constitution, `§2` Live Status Matrix, `§3` Architecture, `§4.x` Per-Domain Details, `§5` Inventory, `§6` NFRs).
   - `PLAN.md` + API/DB/Security/Test docs → `docs/spec/PLAN.md`.
   - `TASKS.md` + `master-roadmap/EXECUTION_QUEUE.md` → `docs/spec/QUEUE.md`.
   - Slim `docs/README.md` to hub + CLI cheat sheet; add `docs/plans/TEMPLATE.md`.
2. **Update `agent-kit.config.json`:** Point `"queueFile": "docs/spec/QUEUE.md"` and `"breakdownDir": "docs/plans"` (remove `"tasksFile"`).
3. **Prune duplicates:** Remove superseded `docs/*.md`, `docs/spec/{CONSTITUTION,TASKS}.md`, and `master-roadmap/`. See `references/SPEC_FLOW_STANDARD.md` §5 for the full checklist.
