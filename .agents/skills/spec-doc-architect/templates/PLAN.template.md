# Technical Plan, Contracts & Verification Blueprint (`PLAN.md`)

**Stack:** `<Framework> · <Language> · <Database / Storage> · <Styling / Runtime> · <Test & E2E Tools>`

---

## 1. Library vs. Build-From-Scratch Evaluation (Upstream-First & Zero-Bloat)

| Feature / Capability | Decision | Package / Native Approach | Rationale (Size / Overhead / Maintenance) |
| :--- | :---: | :--- | :--- |
| `<Auth Session>` | **Built-In / Native** | `Web Crypto / node:crypto HMAC-SHA256` | `0 KB` extra deps, Edge-compatible, constant-time verify. |
| `<Rich Editor / Diagrams>` | **Library (Lazy)** | `<package>` (dynamic `import()`, `ssr: false`) | Battle-tested UX; `0 KB` shipped to pages that don't use it. |
| `<Small Domain Enhancer>` | **Build Custom** | `~60 LOC` typed module | Tightly coupled to domain schema, zero dependency bloat. |

---

## 2. Complete API / CLI Contracts

Base URL / Entrypoint: `https://<domain>` (Local: `http://127.0.0.1:<port>`)

### 2.1 Public / Read-Only Surface
| Method & Path / Command | Query / Payload | Response (`200 OK`) | Cache / Rate Policy |
| :--- | :--- | :--- | :--- |
| `GET /api/health` | — | `{ status: "ok" }` | `no-store` |
| `GET /api/<resource>` | `?q=&limit=30&offset=0` | `{ items[], total }` | `s-maxage=30, swr=120` |

### 2.2 Auth, Admin & Mutation Surface (Protected → `401` if Guest)
| Method & Path | Auth | Request Body / Headers | Response | Side Effects |
| :--- | :---: | :--- | :--- | :--- |
| `POST /api/auth/login` | Public | `{ username, password }` | `200` / `401` | Sets `HttpOnly` signed session cookie |
| `POST/PATCH/DELETE /api/manage/*` | Admin | JSON payload | `200` / `201` / `401` | Validates input, mutates DB, invalidates L1 |
| `POST /api/sync/webhook` | HMAC | `X-Hub-Signature-256` | `200` / `401` | Constant-time HMAC verify + incremental sync |

---

## 3. Database Schema (Mermaid ER), Indexes & Multi-Tier Cache

```mermaid
erDiagram
    primary_items ||--o{ item_relations : "source_id"
    primary_items {
        text id PK
        text slug UK
        text title
        text content_sha
        timestamptz updated_at
    }
    item_relations {
        text source_id PK,FK
        text target_id PK
    }
```

### Indexing & Query Rules
- **Metadata-Only List Projections:** Never `SELECT` heavy body/HTML blobs in list/search endpoints.
- **Covering Indexes:** `<List exact composite, GIN FTS, or vector HNSW indexes.>`
- **Batching:** `<e.g. UNNEST batch upserts (50/query) for bulk sync.>`

### Multi-Tier Caching Policy
| Tier | Layer | TTL / Eviction Policy | Target Latency |
| :---: | :--- | :--- | :---: |
| **L0** | Edge CDN (Vercel / Cloudflare) | `s-maxage=60, stale-while-revalidate=600` | `< 20ms` |
| **L1** | Server In-Memory Bounded LRU | Bounded (`max 200`), instant invalidate on write | `< 5ms` |
| **L2** | Primary DB (Pre-rendered / Indexed) | Updated incrementally via SHA-256 diff | `< 35ms` |
| **L3** | Client PWA / `localStorage` Offline | Bounded LRU (`60` items), pinned never evicted | `0ms` |

---

## 4. Security Architecture, Threat-Surface Audit, DevTools & Env Matrix

### 4.1 Security & Hardening Posture (Mermaid Threat-Surface)
```mermaid
flowchart TD
    subgraph Hardened ["Verified Hardened Controls"]
        AUTH["Edge + Handler Auth (HttpOnly HMAC -> 401)"]
        XSS["XSS & Path Guards (allowDangerousHtml: false · assertSafePath)"]
        CI["CI Hardening (permissions: contents: read · npm audit)"]
    end
    subgraph Watch ["Active Risk / Exposure Watchlist"]
        ENV["Prod Env Secrets Required Before Cutover"]
        NET["Bind Local Services to 127.0.0.1 (Never 0.0.0.0)"]
    end
```

### 4.2 Security & Risk Findings Matrix
| Subsystem | Current State | Risk Severity | Failure Mode & Impact | Remediation / Control |
| :--- | :--- | :---: | :--- | :--- |
| `<e.g. Admin APIs>` | `<Guarded by Edge + Handler>` | `HARDENED` | `<Unauthorized note mutation>` | `<Returns 401; verified by prod-auth-guard test>` |
| `<e.g. Local DB / Port>` | `<Bound to 127.0.0.1>` | `HARDENED` | `<LAN exposure on Wi-Fi>` | `<Never expose 0.0.0.0 on dev containers>` |
| `<e.g. Prod Secrets>` | `<Pending Vercel config>` | `HIGH` | `<Unconfigured auth in prod>` | `<Set all required env vars before DNS cutover>` |

### 4.3 DevTools & Container Compliance
- `.devcontainer/devcontainer.json` attached to **`dev-shared-net`**, registered in `dev-tools/apps.json`.
- Zero secrets in Git or build output; constant-time HMAC verification (`crypto.timingSafeEqual`).

### Environment Variable Matrix (`.env.example` Committed · `.env.local` Gitignored)
| Variable | Required In | Purpose |
| :--- | :---: | :--- |
| `DATABASE_URL` | Local & Prod | Pooled DB connection string (`sslmode=require`) |
| `NEXT_PUBLIC_SITE_URL` | Local & Prod | Canonical origin URL |
| `SESSION_SECRET` | Prod | `>= 32`-byte random HMAC signing secret |
| `ADMIN_PASSCODE` | Prod | Admin auth credential (enforces `401` on protected routes) |

---

## 5. CI/CD Pipeline, 3-Layer Verification Gate & Production Cutover

```mermaid
flowchart LR
    PR["Push / PR to main"] --> L1["Layer 1: Static & Unit\ntsc --noEmit · lint · vitest / test-*.sh"]
    L1 --> L3["Layer 3: Security\nnpm audit --audit-level=high · 401 & secret scan"]
    L3 --> BLD["Production Build / Apply\nnpm run build / ./install.sh"]
    BLD --> L2["Layer 2: 4-Viewport Playwright\nS23 (360) · X200 (412) · Pad 3 Pro (682/1024)"]
    L2 --> DEP["Deploy & Smoke Check"]
```

| Layer | Tool / Command | Pass Criteria |
| :---: | :--- | :--- |
| **Layer 1 (Unit)** | `<npx tsc --noEmit && npm test>` | `0` type errors, `100%` unit tests passing |
| **Layer 2 (E2E/UI)** | `<node scripts/capture_and_verify.mjs --config agent-kit.config.json>` | `0px` overflow on all 4 devices, `>= 44px` targets, `0` console/page/4xx/5xx errors |
| **Layer 3 (Security)** | `<npm audit --audit-level=high>` + auth guard tests | `0` high/critical prod vulns, `0` leaked secrets, `401` on unauth admin APIs |

### Production Cutover Checklist
1. Configure all required production env vars in hosting platform.
2. Verify Layer 1 + Layer 2 + Layer 3 pass `100%` green on production build.
3. Verify DB/data parity and zero broken links/health issues.
4. Confirm custom domain TLS, `401` on protected admin endpoint, and `200` on public health/feeds.
