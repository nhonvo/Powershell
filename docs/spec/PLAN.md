# PowerShell Automation & Workstation Scripts — Technical Plan (`PLAN.md`)

> **Repo:** `Powershell` · **Linked Spec:** `docs/spec/SPEC.md`

## 1. Tech Stack & Execution
- **Stack:** PowerShell 7+ / CLI Automation Scripts
- **Verification Gate:** `fast` mode (`tsc --noEmit` + unit tests -> `BUILT`) -> batched `ship` (`next build` / `vite build` + Playwright + `VERIFIED`).
