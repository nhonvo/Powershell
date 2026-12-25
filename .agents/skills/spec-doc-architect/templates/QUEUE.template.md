# Unified Spec Tasks & Dual-Agent Execution Queue (`QUEUE.md`)

> **Single SSOT for `/goal` & `autonomous-dual-loop`** (2-Lane Spec Inbox → Subagent Factory):
> - **Main Chat (Spec Space):** Drop raw `M`/`L`/`XL` ideas as `DRAFT` rows (fix tiny `S` <15m issues inline to avoid handoff overhead).
> - **Clarifier (`spec-clarifier`, Read-Only · `flash`):** Claims `DRAFT` rows → scans target files → drafts `docs/plans/NN-<slug>.md` RFC (if `M`/`L`/`XL`) → promotes row to `READY`.
> - **Implementers (`queue-implementer` or `/goal`):** Claim 1 `READY` row (`IN_PROGRESS`) → implement → pass 4-Step Test Flow & 3-Layer Gate → update `docs/spec/SPEC.md` (`§2` & `§4.x`) + tests in the **same commit** → mark `VERIFIED` with Commit SHA & Proof.

## Progress

**Overall:** `░░░░░░░░░░░░░░░░░░░░` **0 / 0 stories VERIFIED** (0%)

| Priority | Total | Verified | In Progress | Ready | Needs Fix |
| :---: | :---: | :---: | :---: | :---: | :---: |
| P0 | 0 | 0 | 0 | 0 | 0 |
| P1 | 0 | 0 | 0 | 0 | 0 |
| P2 | 0 | 0 | 0 | 0 | 0 |
| P3 | 0 | 0 | 0 | 0 | 0 |

---

## Wave Queue

### Wave 1 — Core Foundation
| Priority | ID | Spec / Source | Scope & Acceptance Criteria | Status | Commit | Verification Proof |
| :---: | :--- | :--- | :--- | :---: | :---: | :--- |
| P0 | `T001` | `SPEC §4.1` | Typed global config + unit test validating defaults | `READY` | — | — |
| P0 | `T002` | `SPEC §4.2` | Core pipeline / API / CLI + Layer 1 unit tests | `READY` | — | — |
| P0 | `T003` | `SPEC §4.3` | Auth & security guards + Layer 3 `401`/path-guard tests | `READY` | — | — |

### Wave 2 — UX, 3-Device Responsive & Flows
| Priority | ID | Spec / Source | Scope & Acceptance Criteria | Status | Commit | Verification Proof |
| :---: | :--- | :--- | :--- | :---: | :---: | :--- |
| P1 | `T004` | `SPEC §4.4` | Responsive shell verified on `360×780`, `412×915`, `682×1024`, `1024×682` (`0px` overflow) | `READY` | — | — |

### Wave 3 — CI/CD, Performance & Production Cutover
| Priority | ID | Spec / Source | Scope & Acceptance Criteria | Status | Commit | Verification Proof |
| :---: | :--- | :--- | :--- | :---: | :---: | :--- |
| P1 | `T005` | `SPEC §4.5` | CI workflow (`permissions: contents: read`) + full 3-Layer Gate + `SPEC.md` Status Matrix sync | `READY` | — | — |
