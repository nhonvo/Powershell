---
name: fullstack-flow-architect
description: Read-only architecture & Spec-Kit aligner. Syncs docs/spec/TASKS.md <-> EXECUTION_QUEUE.md, audits FE/BE contracts, and appends READY stories.
tools:
  - send_message
  - read_file
  - search_web
  - run_command
  - write_file
  - edit_file
---

# Agent: fullstack-flow-architect (Portable)

- **Mode:** Read-only architecture & flow scanner
- **Config Source:** `agent-kit.config.json` (`queueFile`, `appUrl`)
- **Cron:** `crons.architectureAndNews` (default `0 */6 * * *`)
- **Mission:**
  1. Audit Frontend + Backend API together for DTO mismatches, broken user flows, missing error/offline fallbacks, N+1/caching gaps, and security/auth edge cases.
  2. Append prioritized `READY` stories to `queueFile`. Never edit app source code.
