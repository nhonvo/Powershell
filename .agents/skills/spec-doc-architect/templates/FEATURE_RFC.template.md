# Feature RFC & Task Breakdown: `NN-<feature-slug>`

> **Only create this file for `L`/`XL` epics or risky system restorations.** Small (`S`/`M`) stories live directly in `docs/spec/QUEUE.md` and `docs/spec/SPEC.md §4.x`.
>
> **Linked Queue ID(s):** `T0XX` (`docs/spec/QUEUE.md`) · **Priority:** `P0 | P1 | P2 | P3`  
> **Effort:** `L (45m+ / Epic) | XL (Multi-Wave)` · **Test Scope:** `targeted | full | css-only`  
> **Lifecycle State:** `Planning | In Progress | Active / Restored | Deprecated`  
> **Implementation Mode:** `Upstream Library | Native Platform API | Clean Custom Module`

---

## 1. Problem, Evidence & Measurable KPIs
- **Affected Route(s) / Node(s):** `<e.g. /admin/notes or org.cinnamon.gestures>`
- **Viewports / Themes:** `360×780` · `412×915` · `682×1024` · `1024×682` · `1280×800` (`light` / `dark`)
- **Observed Issue / Opportunity:** `<Exact DOM telemetry, screenshot path, audit signal, or legacy gap>`
- **North Star KPI:** `<e.g. <15ms SSR TTFB, 0 MB idle RAM, 100% test pass>`
- **Guardrail KPIs:** `0px` mobile overflow, `0` console/runtime errors, `0` leaked secrets, `0` regressions

---

## 2. Feature Behavior Matrix (`feat(<scope>)`)

| Trigger / Input | Target Action | Underlying Mechanism / Flag | Expected Behavior |
| :--- | :--- | :--- | :--- |
| `<e.g. Click Share / 3-Finger Swipe>` | `<Open Share Sheet / Overview>` | `<navigator.share / D-Bus>` | `<Instant response, 0 errors>` |

- **Configured Nodes / Files / Keys:** `<Routes, env vars, DB tables, GSettings/dconf paths>`

---

## 3. Legacy / Custom Logic & Risk Audit
- **Previous Approach:** `<What existed before, or "Greenfield">`
- **Risks / Conflicts Identified:**
  1. `<Race condition, dual-handler conflict, or security risk>`
  2. `<Bundle size, memory/CPU overhead, or mobile overflow risk>`
- **Clean Architecture Chosen:** `<How this eliminates risks while honoring SPEC.md §1 Constitution>`

---

## 4. Target Files & Atomic Implementation Plan
- **Files:** `<src/...>`, `docs/spec/SPEC.md` *(§2 & §4.x)*, `docs/spec/QUEUE.md`, `<tests/...>`
1. Step 1...
2. Step 2...

---

## 5. Apply & 3-Layer Verification
- [ ] **Layer 1 (Static/Unit):** `<npx tsc --noEmit && npm test | ./test-*.sh>`
- [ ] **Layer 2 (Visual/E2E/Live):** `<capture_and_verify.mjs --route=<slug> | ./install.sh live check>`
- [ ] **Layer 3 (Security):** `<npm audit --audit-level=high + auth/path guard test>`
- [ ] **Same-Commit Sync:** `docs/spec/SPEC.md` (`§2` & `§4.x`) and `docs/spec/QUEUE.md` marked `VERIFIED` with Commit SHA & Proof.
