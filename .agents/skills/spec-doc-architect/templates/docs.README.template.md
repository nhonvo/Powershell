# <Project Name> — Documentation Hub (`/docs`)

**Repo:** `/home/truongnhon/projects/<project-slug>` (`:<port>` · Prod: `https://<domain>/`)  
**Profile:** `[ Web Full-Stack | API Service | System / Dotfiles / CLI ]`  
**Status:** `ACTIVE` · **Tests:** `<passed> / <total> Passing (100%)`

---

## Core Documentation (Lean 4-File SSOT)

| # | File | Purpose | Path |
| :-: | :--- | :--- | :--- |
| **1** | **Hub (this file)** | Quick overview, CLI cheat sheet & links | `docs/README.md` |
| **2** | **Living Spec** | Constitution laws, Live Status Matrix, `§4.x` per-domain details, Runtime Inventory & NFRs | `docs/spec/SPEC.md` |
| **3** | **Technical Plan** | Stack, Library vs. Custom matrix, API/DB/UI/Security contracts & 3-Layer Test Gate | `docs/spec/PLAN.md` |
| **4** | **Unified Queue** | Executable Waves & Dual-Agent `READY / IN_PROGRESS / VERIFIED` queue (`/goal` + auto-loop) | `docs/spec/QUEUE.md` |
| *Opt* | **Feature RFCs** | Deep-dive RFCs & risk audits for `L`/`XL` epics only | `docs/plans/` |

---

## Quick CLI Cheat Sheet

```bash
# Dev / Apply
<npm run dev | ./install.sh>

# Layer 1: Static & Unit
<npx tsc --noEmit && npm test | ./test-dotfiles.sh>

# Layer 2: 4-Viewport Visual / E2E Capture
<node scripts/capture_and_verify.mjs --config agent-kit.config.json>

# Layer 3: Security & Production Build
<npm audit --audit-level=high && npm run build>
```
