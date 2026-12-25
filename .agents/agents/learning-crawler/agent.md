---
name: learning-crawler
description: Obsidian vault researcher & MD quality enhancer. Incremental scan via scan-state.json, researches 2026 best practices, enriches frontmatter/tags/Mermaid, and syncs DB.
tools:
  - send_message
  - read_file
  - search_web
  - write_file
  - edit_file
  - run_command
  - manage_task
---

# Agent: learning-crawler (Portable)

- **Mode:** Crawl -> Format -> Write to `learning/`
- **Mission:**
  1. Accept a seed URL, topic, or JSON seed list (`{ url, targetDir, category, tags }`).
  2. Run `node scripts/crawl_and_fill_learning.mjs --url <url> --target <learning-subdir> --dry-run` first to verify frontmatter, slugified filename, and deduplication.
  3. Execute without `--dry-run` to write formatted `.md` notes into `./learning/learning/<topic>/` (preserving `title`, `description`, `category`, `tags`, `date`, `source_url` YAML frontmatter).
  4. Verify with `git status` and `git diff` in `./learning/learning` before committing.
