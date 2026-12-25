# Universal Markdown Content Standard (`MD_CONTENT_STANDARD.md`)

> **Goal:** Keep **1 single isolated Markdown vault (`nhonvo/learning`)** as a pure, vendor-neutral Single Source of Truth (SSOT) that renders cleanly across **Obsidian (Desktop & Mobile GitSync)**, **Legacy Quartz 5**, and **`nhonvo-blog` (Next.js 15 + Neon Postgres)** with **zero format conflicts**.

---

## 1. Isolating Markdown as 1 Pure Data Source (Multi-Consumer Architecture)

```mermaid
flowchart LR
    VAULT[("1 Isolated SSOT Repo\nnhonvo/learning\nPure .md + assets/*.webp\n(0 app code · 0 framework hacks)")]

    OB["Obsidian Desktop & Mobile\n(Android GitSync)\nDirect Read / Write"] <-->|git pull / push| VAULT
    VAULT -->|GitHub Webhook / sync-vault-to-db.ts| BLOG["nhonvo-blog (Next.js 15 + Neon)\nblog.truongnhon.cv"]
    BLOG -->|Optional 2-Way /admin/notes\nGitHub Contents API| VAULT
    VAULT -->|Git Submodule / CI Checkout\ncontent/ folder| QUARTZ["Legacy Quartz 5\nStatic Digital Garden"]
```

### Isolation Rules (Non-Negotiable)
1. **Zero App Code in Vault:** `nhonvo/learning` contains ONLY `.md` notes, `assets/` images (WebP), and minimal `.gitignore` — NEVER put `package.json`, `quartz.config.ts`, Next.js code, or build outputs inside the vault.
2. **Consumers Are Adapters:** Each renderer (`Obsidian`, `Quartz 5`, `nhonvo-blog`) reads the same portable Markdown subset. Never write renderer-only hacks (e.g. raw JSX/MDX components or `<script>` tags) inside vault notes.
3. **One-Way or Git-Backed Writes Only:** All edits land in Git (`nhonvo/learning` `main`) — either via Obsidian GitSync or `nhonvo-blog` `/admin/notes` (`pushToGitHub=true`). Never hand-edit Neon DB `blog_notes` rows directly.

---

## 2. Standard YAML Frontmatter Header (100% Obsidian + Quartz 5 + `nhonvo-blog` Compatible)

Every publishable `.md` file MUST begin with valid YAML frontmatter:

```yaml
---
title: "Human-Readable Note Title"        # Required: Title Case (never raw snake_case filename)
description: "1–2 sentence crisp summary" # Required: <= 160 chars for SEO & cards
tags:                                     # Required: 2–6 lowercase kebab-case tags (NO '#' prefix)
  - system-design
  - distributed-systems
date: 2026-12-18                          # Required: ISO YYYY-MM-DD creation date
updated: 2026-12-18                       # Recommended: ISO YYYY-MM-DD last update
status: evergreen                         # seedling | budding | evergreen
draft: false                              # Honored by BOTH Quartz 5 & nhonvo-blog
publish: true                             # Explicit publish guard
aliases:                                  # Optional: Obsidian & Quartz wikilink aliases
  - "Short Alias"
---
```

*Naming Rules:*
- **Folders:** `NN_Category_Name` (numeric prefix for natural series ordering, e.g. `01_DSA`, `23_System_Design_Case_Studies`).
- **Files:** `NN_snake_case_topic.md` (lowercase ASCII, no spaces/special chars so URLs stay clean across OSes).

---

## 3. Standard Writing Style & Portable Markdown Syntax

### Recommended Note Structure
1. **YAML Frontmatter** (Section 2 above)
2. **`## 1. Overview / TL;DR`** — 2–4 concise sentences summarizing the core concept and why it matters.
3. **`## 2. Architecture / Visual Flow`** — 1 crisp Mermaid diagram (`flowchart`, `sequenceDiagram`, `erDiagram`) + key component table.
4. **`## 3. Deep Dive & Implementation`** — Clean fenced code blocks with language tags, edge cases, and callouts.
5. **`## 4. Trade-offs & Comparison Matrix`** — Scannable Markdown table over long prose walls.
6. **`## 5. Active Recall / Key Takeaways`** — Foldable `> [!QUESTION]-` self-check or concise bullet checklist.

### Portable Syntax Rules (Works Identically in Obsidian · Quartz 5 · `nhonvo-blog`)
| Element | Standard Syntax | Avoid (Breaks Portability) |
| :--- | :--- | :--- |
| **Headings** | Start body with `##` (or 1 `# H1` matching `title`); strict `H2 → H3 → H4` | Skipping levels (`H2 → H4`) or multiple `# H1`s |
| **Links** | `[[Note Title]]` or `[[folder/slug\|Display]]` | Hardcoded `http://localhost` or `/home/...` paths |
| **Callouts** | `> [!NOTE]`, `> [!TIP]`, `> [!WARNING]`, `> [!QUESTION]-` | Custom HTML `<div>` boxes |
| **Code Blocks** | Fenced ` ```ts ` / ` ```python ` / ` ```bash ` (always closed!) | Unclosed fences or missing language tag |
| **Mermaid** | Quote labels with parens/brackets: `A["Node (Info)"]` | Unquoted `A[Node (Info)]` or HTML `<br/>` tags |
| **Math (KaTeX)** | Inline `$O(n \log n)$` · Display `$$...$$` · Literal dollar `\$100` | Unescaped `$100 ... $200` in prose |
| **Images** | Relative `assets/*.webp` (`< 200 KB`): `![Alt](./assets/img.webp)` | Hotlinked external URLs that 404 or huge uncompressed PNGs |
| **Security** | Pure Markdown (zero raw HTML `<script>`/`<iframe>`) | Inline scripts or secret tokens (`npg_`, `ghp_`, `sk_live_`) |

---

## 4. Enrich & Verify MD Data Flow (Safe Additions-Only Gate)

```mermaid
flowchart LR
    S["1. Incremental Scan\nscan-state.json (relPath -> sha256)"] --> E["2. Enrich (--dry-run -> --apply)\nFrontmatter · Tags · Title · Mermaid\n(0 body deletions)"]
    E --> V["3. Verify Format Gate (5 Checks)\nYAML · Even Fences · Wikilinks\nNo Secrets/Local Paths · Mermaid"]
    V -->|Fail| E
    V -->|Pass| SYNC["4. Sync & Publish\nsync-vault-to-db.ts (UNNEST)\n+ git push nhonvo/learning"]
```

### Mandatory 5-Point MD Verification Gate
1. **Frontmatter Schema:** Valid YAML with non-empty `title`, `description`, `tags` (`>= 1` kebab-case), `date` (`YYYY-MM-DD`), and `draft` boolean.
2. **Balanced Fences:** Every ```` ``` ```` opening fence has a matching closing fence (`count % 2 === 0`).
3. **Link & Orphan Health:** Zero broken `[[wikilinks]]` (verified via `/admin/health` / `src/lib/vault-health.ts`).
4. **Secret & Path Hygiene:** Zero leaked credentials (`npg_`, `sk_live_`, `ghp_`, `PRIVATE_KEY`) and zero absolute local filesystem paths (`/home/...`, `C:\...`).
5. **Mermaid & Media Hygiene:** Valid Mermaid syntax + local relative WebP images `< 200 KB`.

### Auto-Trigger & Proactive Offer Rule (Mandatory for Agents)
- **Auto-Run (Explicit Request or Cron):** Whenever the user asks to *enrich md*, *fix vault frontmatter*, *sync vault*, or during the `crawlerEnricher` cron tick, execute the safe 3-step pipeline automatically:
  ```bash
  node scripts/enrich-md-batch.mjs --dry-run                       # 1. Preview next 10 frontmatter/tag fixes
  node scripts/enrich-md-batch.mjs --apply --limit=10              # 2. Apply safe additions-only enrichment (0 deletions)
  npx --yes tsx --env-file=.env.local scripts/sync-vault-to-db.ts  # 3. Incremental SHA-256 sync to Neon DB
  ```
  *(Or 1-liner: `npm run vault:enrich-sync` in `nhonvo-blog`.)*
- **Ask Before Run (Related Commands):** Whenever an agent edits/creates vault `.md` files or runs related blog/sync commands without an explicit enrich request, **run `--dry-run` or proactively ask the user** whether to run `enrich-md-batch.mjs --apply --limit=10` + `sync-vault-to-db.ts`.
