# PowerShell Monorepo Archive & Consolidation Report

**Date:** 2026-12-08  
**Repository:** `/home/truongnhon/projects/Powershell` (`main` @ `f87509e`)  
**Consolidation Target:** DevTools Studio Web GUI (`~/projects/dev-tools/studio` → `http://127.0.0.1:3200`)

---

## 1. Executive Summary

Six GUI/cockpit-oriented Go TUI micro-applications (`agymobile`, `agydocker`, `agyproj`, `agyollama`, `agyreview`, `agygit`) have been retired from `/home/truongnhon/projects/Powershell` and consolidated into **DevTools Studio** (`http://127.0.0.1:3200`).

- **Retired apps removed from working tree:** 6 apps (95 tracked files deleted under `apps/`), removed from `APPS` in `Makefile`, and purged from local `bin/` and `dist/windows/`. All source history remains preserved in git history (`HEAD` `f87509e` and earlier).
- **Kept CLI apps:** 5 core native CLI/TUI apps (`agybot`, `agyswitch`, `agyterm`, `agyx`, `agyport`) remain intact in `apps/`, `bin/`, and `dist/windows/`. All 5 pass `make test` and uncached `go test -count=1 ./...` (**33/33 test packages passing**).
- **Stale reference cleanup status:** **CLEANED & VERIFIED** for `apps/agyx` (`proxy`, `main.go`, `view`, `shellgen`), `Makefile`, `README.md`, and `~/.local/bin/` binaries. All 5 apps pass `make test` and `make build` with 0 errors. (Optional remaining items: `scripts/build-apps.{sh,ps1}` and `shell/windows/Microsoft.PowerShell_profile.ps1`.)

---

## 2. Retired / Archived Applications (6 Apps)

All 6 applications below have been deleted from `apps/`, `bin/`, `dist/windows/`, and the master `APPS` variable in `Makefile`. Their full source code and commit history remain recoverable via `git log` / `git checkout f87509e -- apps/<app>`.

| Retired App | Former Responsibility | Deleted Tracked Files | Removed From | DevTools Studio Replacement (`http://127.0.0.1:3200`) |
| :--- | :--- | :---: | :--- | :--- |
| **`agymobile`** | Mobile Terminal, Web PWA & Tailscale Station | 13 | `apps/`, `bin/`, `dist/windows/`, `Makefile` (`APPS`) | [`/`](http://127.0.0.1:3200/) (Responsive Mobile/Tablet Overview & Tunnels) & [`/apps`](http://127.0.0.1:3200/apps) |
| **`agydocker`** | Container Fleet & WSL2 Kernel RAM/Swap Guard | 17 | `apps/`, `bin/`, `dist/windows/`, `Makefile` (`APPS`) | [`/docker`](http://127.0.0.1:3200/docker) (Docker Stack) & [`/ports`](http://127.0.0.1:3200/ports) (Ports & RAM) |
| **`agyproj`** | Workspace Registry, Stack Detector & IDE Hub | 13 | `apps/`, `bin/`, `dist/windows/`, `Makefile` (`APPS`) | [`/apps`](http://127.0.0.1:3200/apps) (Local Apps & Project Hub, plus `/apps/[name]`) |
| **`agyollama`** | Local Ollama Daemon & AI Agent Cockpit | 11 | `apps/`, `bin/`, `dist/windows/`, `Makefile` (`APPS`) | [`/mcp`](http://127.0.0.1:3200/mcp) (MCP & Ollama) |
| **`agyreview`** | Autonomous Multi-Repo Code Reviewer & Sentinel | 32 | `apps/`, `bin/`, `dist/windows/`, `Makefile` (`APPS`) | [`/skills`](http://127.0.0.1:3200/skills) (Skills & Agents) & [`/git`](http://127.0.0.1:3200/git) (Git Repos) |
| **`agygit`** | Multi-Agent Git Fleet, Staging & Worktrees | 9 | `apps/`, `bin/`, `dist/windows/`, `Makefile` (`APPS`) | [`/git`](http://127.0.0.1:3200/git) (Git Repos) |

> **Note on `bin/` and `dist/windows/`:** Both directories are gitignored (`**/bin/` and `**/dist/` in `.gitignore`), so their cleanup does not appear in `git status -s`, but directory inspection confirms only the 5 kept binaries remain in both folders.  
> **Note on `tools/agyswarm/`:** Remains unchanged in `tools/agyswarm` (legacy/sunset standalone tool).

---

## 3. Kept CLI Applications Status (5 Apps)

All 5 kept applications are present in `apps/`, `bin/` (Linux ELF), and `dist/windows/` (Windows `.exe`), and pass both `make test` and uncached `go test -count=1 ./...`:

| App | Role | Linux Binary (`bin/`) | Windows Binary (`dist/windows/`) | Uncached Test Status (`go test -count=1 ./...`) | Notes |
| :--- | :--- | :---: | :---: | :---: | :--- |
| **`agybot`** | Flagship Telegram Remote Controller & Project Daemon | `agybot` (10.2 MB) | `agybot.exe` (10.4 MB) | **PASS** (11/11 packages) | Clean working tree |
| **`agyswitch`** | Identity, AES-256 Vault, Quota & Sessions | `agyswitch` (11.1 MB) | `agyswitch.exe` (10.7 MB) | **PASS** (9/9 packages) | Has 3 unrelated local edits (`sessions.go`, `sessions_test.go`, `view/app.go`) |
| **`agyterm`** | Terminal Fonts & Oh-My-Posh Prompt Themes | `agyterm` (3.7 MB) | `agyterm.exe` (4.0 MB) | **PASS** (5/5 packages) | Clean working tree |
| **`agyx`** | Master CLI Proxy & Unified Cockpit | `agyx` (8.6 MB) | `agyx.exe` (8.8 MB) | **PASS** (3/3 packages) | Cleaned to 5 active tools (`agybot`, `agyswitch`, `agyterm`, `agyport`, `aws`) + DevTools Studio notice |
| **`agyport`** | Fast CLI Port Manager, Process Killer & RAM Optimizer | `agyport` (10.1 MB) | `agyport.exe` (10.2 MB) | **PASS** (5/5 packages) | CLI companion to Studio [`/ports`](http://127.0.0.1:3200/ports) |

---

## 4. Stale References Cleanup Status

### 4.1 `apps/agyx` — Proxy, Help, TUI Cockpit & Shell Generator — ✅ CLEANED & VERIFIED
- **`apps/agyx/internal/proxy/proxy.go`**: Updated `GetRegisteredTools()` to register only the 5 active CLI tools (`bot`/`agybot`, `switch`/`agyswitch`, `term`/`agyterm`, `port`/`agyport`, and external `aws`).
- **`apps/agyx/internal/proxy/proxy_test.go`**: Updated `TestProxy_GetRegisteredTools` to assert 5 active tools and `TestProxy_ResolveTool` to verify all active aliases plus assert that retired names (`proj`, `git`, `docker`, `mobile`, `ollama`, `review`) return `nil`.
- **`apps/agyx/main.go`**: Cleaned `printHelp()` to document only active proxies, fixed tab indices for `port`/`tools` shortcuts, and added a DevTools Studio (`http://127.0.0.1:3200`) note for web-migrated modules.
- **`apps/agyx/internal/view/cockpit.go` & `view_test.go`**: Refactored Cockpit to 4 active tabs (`Switch`, `Bot`, `Ports`, `Tools` drawer with `agyport`, `agyterm`, `agybot`, `aws`), removed all 6 retired tool cards, added DevTools Studio (`http://127.0.0.1:3200`) notice, and updated unit tests.
- **`apps/agyx/internal/shellgen/catalog.go`, `generator.go` & `generator_test.go`**: Narrowed `GetSuiteApps()` to the 5 active Go binaries, replaced retired `agydocker`/`agygit`/`agyproj` wrappers with native `docker`/`git`/workspace-hopper equivalents, noted DevTools Studio (`http://127.0.0.1:3200`), and added negative assertions ensuring none of the 6 retired binaries appear in generated Zsh or PowerShell scripts.

### 4.2 `Makefile` — ✅ CLEANED & VERIFIED
- Cleaned `.PHONY` to remove `proj git docker mobile ollama review agyreview`.
- Updated `help` and `install` banners to `5 Apps` / `5 Linux binaries` / `All 5 apps installed`, added DevTools Studio (`http://127.0.0.1:3200`) reference, and removed single-app targets for `proj`, `git`, `docker`, `mobile`, `ollama`, `review`, and `agyreview`.

### 4.3 `README.md` — ✅ CLEANED & VERIFIED
- Updated the `apps/` directory tree to list the 5 active core CLI apps (`agybot`, `agyx`, `agyswitch`, `agyport`, `agyterm`) and noted that the 6 retired TUI apps migrated to DevTools Studio (`http://127.0.0.1:3200`).

### 4.4 Local Installed Binaries & Remaining Optional Scripts
- **Local `~/.local/bin/` — ✅ CLEANED & VERIFIED**: Removed all 6 retired binaries (`agymobile`, `agydocker`, `agyproj`, `agyollama`, `agyreview`, `agygit`).
- **Verification — ✅ PASSED**: `make test && make build` passed across all 5 active apps (`agybot`, `agyswitch`, `agyterm`, `agyx`, `agyport`) with 0 errors.
- **Optional follow-up (untouched in this pass):** `scripts/build-apps.sh`, `scripts/build-apps.ps1`, and `shell/windows/Microsoft.PowerShell_profile.ps1` still reference retired apps for legacy/Windows flows.

---

## 5. Working Tree Hygiene & Recommended Git Commit

### Working Tree Note
`git status -s` currently shows **4 unrelated modified files** alongside the archive changes:
- `apps/agyswitch/internal/service/sessions/sessions.go`
- `apps/agyswitch/internal/service/sessions/sessions_test.go`
- `apps/agyswitch/internal/view/app.go`
- `shell/assets/vscode-config/vscode.setting.json`

Stage only the archive changes (`Makefile`, deleted `apps/agy{docker,git,mobile,ollama,proj,review}`, and this report) so the archive commit remains atomic and clean:

```bash
git add Makefile doc/POWERSHELL_ARCHIVE_AND_CONSOLIDATION_REPORT.md
git add -u apps/agydocker apps/agygit apps/agymobile apps/agyollama apps/agyproj apps/agyreview
```

### Recommended Commit Message

```text
chore(apps): retire 6 TUI apps consolidated into DevTools Studio

Remove agymobile, agydocker, agyproj, agyollama, agyreview, and agygit
from apps/ and narrow Makefile APPS to the 5 core CLI tools (agybot,
agyswitch, agyterm, agyx, agyport).

All 6 retired workflows are now served by DevTools Studio
(http://127.0.0.1:3200: /, /apps, /docker, /git, /mcp, /ports, /skills),
and full source history remains preserved in git history.

Adds doc/POWERSHELL_ARCHIVE_AND_CONSOLIDATION_REPORT.md tracking test
verification and follow-up cleanup items in agyx, Makefile, README, and
build scripts.
```
