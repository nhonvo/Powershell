# Living System & Feature Specification (`SPEC.md`)

> **Project:** `<project-slug>` (`<repo-url-or-path>`)  
> **Profile:** `[ Web Full-Stack | API Service | System / Dotfiles / CLI ]`  
> **Primary Runtime:** `<e.g., Next.js 15 + React 19 + Neon Postgres | Linux Mint 22.3 + Bash>`  
> **Live Test Status:** `<passed> / <total> Tests Passing (100%)`

---

## 1. Constitution (Non-Negotiable Engineering, UI & Safety Laws)

1. **Visual & Interaction DNA:** `<Define theme palette, typography, spacing, zero visual clutter; NEVER expose internal technical cache/debug badges in end-user UI.>`
2. **Performance & Zero-Overhead Law:**
   - Strictly meet all NFR budgets in `§6` (`TTFB`, `LCP`, `CLS`, First-Load JS, or `0 MB` idle RAM for on-demand CLI utilities).
   - **No Polling Loops / No Resident Bloat:** Never add `while true; sleep` pollers or unnecessary client JS on read-only routes.
3. **Strict Public vs. Admin / Privilege Separation:** Public visitors see ONLY read-only surfaces. All mutation/CMS/admin/sync endpoints live behind authenticated guards (`401` on unauthorized access).
4. **3-Device Responsive Law (UI Projects):** Every route MUST pass `0px` horizontal overflow and `>= 44×44px` interactive touch targets on:
   - Samsung Galaxy S23 (`360 × 780` — strict narrow baseline)
   - Vivo X200 Ultra (`412 × 915` — flagship mobile)
   - Vivo Pad 3 Pro Portrait (`682 × 1024`) & Landscape (`1024 × 682`)
5. **Upstream-First & Zero-Bloat Discipline:** Prioritize official packages, native OS/framework APIs, and lazy-loaded libraries before writing custom infrastructure. Document every decision in `docs/spec/PLAN.md §1`.
6. **Security & DevTools Compliance:** `.devcontainer` on `dev-shared-net`, zero secrets in Git, strict XSS/path/input guards, constant-time HMAC verification, and least-privilege CI (`permissions: contents: read`).
7. **Local-First AI Policy:** Prefer local `agy` CLI (`$0` API tokens) with deterministic DB/FTS fallback in cloud production unless explicitly requested.
8. **Same-Commit Spec-Code-Test Integrity (Mandatory):** Whenever code, config, routes, hotkeys, or services change, update `SPEC.md` (`§2` Status Matrix + `§4.x`), `docs/spec/QUEUE.md`, and automated tests **in the same atomic commit**, passing the **3-Layer Verification Gate** (`PLAN.md §5`).

---

## 2. Live System Specification Status Matrix

> Every row MUST have a matching deep-dive specification in `§4.x` (or an `L`/`XL` RFC in `docs/plans/NN-<slug>.md`) AND an exact automated test assertion proving it works.

| # | Specification Domain | Live Status | Implementation & Monitored Node / File / Key | Detail | Automated Test Assertion |
| :-: | :--- | :---: | :--- | :---: | :--- |
| **1** | **Global Config & Contracts** | **`PLANNED`** | `src/config/site.config.ts` (or `core/` config) | `§4.1` | `config.test.ts` (PENDING) |
| **2** | **Auth, Security & Admin** | **`PLANNED`** | `src/middleware.ts`, `src/lib/auth.ts`, `/admin/*` | `§4.2` | `auth.test.ts` + `401` guard suite (PENDING) |
| **3** | **Navigation, Layout & 3-Device UI** | **`PLANNED`** | `<shell / sidebar / mobile nav>` | `§4.3` | 4-Viewport Playwright `0px` overflow (PENDING) |
| **4** | **Core Feature Engine** | **`PLANNED`** | `<primary pipeline / reader / service>` | `§4.4` | `<unit + E2E test name>` (PENDING) |
| **5** | **Data, Sync & Multi-Tier Cache** | **`PLANNED`** | `<db / sync / cache / scripts>` | `§4.5` | `<cache + persistence tests>` (PENDING) |
| **6** | **CI/CD, Verification & Cutover** | **`PLANNED`** | `.github/workflows/ci.yml` / `./test-*.sh` | `§4.6` | 3-Layer Gate (PENDING) |

*Allowed Live Status values: `ACTIVE` · `IN_PROGRESS` · `PLANNED` · `DEPRECATED` · `PURGED`.*

---

## 3. Master End-to-End Architecture & All-Flows Mega-Chart

> **Mandatory:** Maintain ONE comprehensive Mermaid diagram uniting **Clients/Triggers → UI/Routing → Auth/Security → Core Engines → DB/Cache Tiers → External Webhooks/Integrations → CI/CD**, followed by focused sequence/flow diagrams for each critical user/system workflow.

```mermaid
flowchart TB
    subgraph Clients ["Clients & Entrypoints"]
        WEB["Web / Mobile / Tablet\n(S23 360px · X200 412px · Pad 3 Pro)"]
        ADMIN["Admin / Operator\n(/admin/* or CLI)"]
        EXT["External Triggers\n(Webhooks · Git · Cron)"]
    end

    subgraph Edge ["Edge, Routing & Security Guards"]
        CDN["L0: CDN / Reverse Proxy"]
        MW["Auth & Security Middleware\n(HMAC Cookie/JWT · Path/XSS Guards)"]
    end

    subgraph Core ["Application & Domain Engines"]
        UI["SSR / UI Shell & Client Enhancers"]
        API["API Routes / Controllers / CLI"]
        SYNC["Sync / Worker / AI Engine\n(Local agy CLI + Deterministic Fallback)"]
    end

    subgraph Data ["Data & Multi-Tier Cache"]
        L1["L1: Bounded In-Memory LRU"]
        DB[("L2: Primary DB / Storage\n(Indexes · FTS · Vectors)")]
        L3["L3: Client Offline / Local Cache"]
    end

    subgraph DevOps ["CI/CD & 3-Layer Verification Gate"]
        CI["GitHub Actions (contents: read)\nL1 Unit · L2 4-Viewport E2E · L3 Security"]
    end

    WEB --> CDN --> MW --> UI
    ADMIN --> MW --> API
    EXT -->|HMAC Verified| SYNC
    UI --> L1 --> DB
    UI --> L3
    API --> DB
    API --> SYNC --> DB
    CI -.->|Verifies & Deploys| CDN
```

### 3.1 Critical Flow Sequence Diagrams
*(Add focused `sequenceDiagram` / `flowchart` blocks here for Read/SSR, Auth & 2-Way CRUD, Mobile Navigation, Sync/Background Pipelines, etc. — never delete diagrams when consolidating docs.)*

---

## 4. Deep Per-Domain Specifications (Clarify Each Spec Domain — `dotfiles` Depth)

> **Rule:** Never leave a spec as a thin one-liner. Clarify **each** domain from `§2` with exact source files, full config/node/key contracts, Page/UI rules, complete Behavior & Mapping Matrix, Edge Cases/Conflicts & exact mitigations, and its linked automated test assertion.

### 4.1 `<Domain 1 Name>`
- **Located in:** `<exact file paths, modules, routes, or scripts>`
- **Mode & Rationale:** `<Native API / Upstream Package / On-demand CLI — why chosen & what flags/behaviors are explicitly enabled or omitted>`
- **Configuration / Nodes / Keys Contract:**
  - `<key_1>`: `<exact type, default value, and behavior>`
  - `<key_2>`: `<exact type, default value, and behavior>`
- **Behavior & Mapping Matrix:**

| Trigger / Input | Target Action | Underlying Mechanism / Flag | Expected Behavior / Output |
| :--- | :--- | :--- | :--- |
| `<e.g. GET /api/health>` | `<Health check>` | `<Route handler + DB ping>` | `<200 OK JSON in <50ms>` |
| `<e.g. Unauth mutation>` | `<Reject request>` | `<Middleware + route guard>` | `<401 Unauthorized, 0 side effects>` |

- **Edge Cases, Known Conflicts & Mitigations:**
  1. `<Exact bug/conflict/race condition -> exact architectural mitigation>`
  2. `<Offline / cold-start / stale-state fallback>`
- **Verification Assertion:** `<test file :: test case name>`

### 4.2 `<Domain 2 Name>` *(Page / UI / 3-Device Matrix Example)*
- **Located in:** `<exact layout/component paths>`
- **Page-by-Page / Viewport Matrix:**

| Route / Surface | Audience | Desktop (`>= 1024px`) | Mobile / Tablet (`360 · 412 · 682px`) |
| :--- | :---: | :--- | :--- |
| `/` | Public | `<Desktop layout>` | `<Mobile layout, >=44px targets, 0px overflow>` |
| `/admin/*` | Admin | `<Admin workspace>` | `<Drawer + touch editor>` |

- **Behavior & Mapping Matrix / Edge Cases / Verification Assertion:** `<fill in full detail>`

*(Duplicate `§4.x` for every active domain in `§2` so every spec item has complete engineering context.)*

---

## 5. Source-of-Truth Deployment Map & Managed Inventory (`dotfiles` Audit Pattern)

### 5.1 Source-of-Truth → Runtime Deployment & Override Flow
> Clarify where permanent edits live vs. generated/deployed runtime targets so changes are never lost on re-init, rebuild, or sync.

```text
<SSOT Repo / Vault / Config>
   ├── <source_config_or_vault/>  ───────►  <runtime_target / DB / ~/.config/>
   ├── <source_code_or_scripts/>  ───────►  <build_output / ~/.local/bin/>
   └── <source_ci_or_infra/>      ───────►  <deployed_env / systemd / Vercel>
```
- **Permanent Change Rule:** Always edit in `<SSOT path>` first and apply via `<apply/sync/build command>`; never hot-edit runtime artifacts directly.

### 5.2 Custom-Built Logic vs. Upstream Packages Inventory

#### Custom-Built Logic
| Component | File / Path | Type | Functional Purpose | Why Custom-Built |
| :--- | :--- | :--- | :--- | :--- |
| `<Custom Module>` | `<src/... or bin/...>` | `<TS / Python / Bash>` | `<What it does>` | `<Why no upstream package fits>` |

#### Upstream Packages, Services & Purged Legacy
| Category | Package / Service | Entrypoint / Route / Command | Key Configured Settings / Status |
| :--- | :--- | :--- | :--- |
| **Runtime / App** | `<Web Server / Service>` | `<next start / systemd unit>` | `<Silent / supervised / memory bounds>` |
| **Data / Cache** | `<Primary DB / L1 LRU>` | `<DATABASE_URL / cache.ts>` | `<Pooled / bounded max 200>` |
| **Lazy Client Libs** | `<Mermaid / Editor / QR>` | `<Dynamic import()>` | `<0 KB loaded on routes that don't use them>` |
| **Deprecated / Purged** | `<Legacy daemon / route>` | `—` | **`PURGED / INACTIVE`** — `<Reason removed & replacement>` |

---

## 6. Non-Functional Budgets

- **Latency / TTFB:** `<Warm SSR < 15ms · Cold DB < 45ms · Incremental sync < 500ms · CLI < 100ms>`
- **Frontend Vitals:** `<Mobile LCP < 1.0s · CLS 0.00 · First-Load JS < 115KB · 0 KB lazy libs on text pages>`
- **Resource Hygiene:** `<Bounded L1 LRU cache · 0 MB idle RAM for CLI tools>`
- **Reliability & Security:** `0` console/page/4xx/5xx errors · `0px` horizontal overflow on all 4 devices · `0` high/critical prod vulnerabilities · `100%` test pass rate.
