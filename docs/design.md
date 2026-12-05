# Castalia: design (v0)

Status: draft for approval. Nothing is built yet.
Date: 2026-12-04.

## Intent

Teams forget how things are supposed to be done. Business rules, shared
packages and conventions live in people's heads, and AI coding agents only
follow them if someone repeats them every time, or if a huge `AGENTS.md` /
`CLAUDE.md` is loaded on every pass (expensive in tokens, and it rots).

Castalia keeps that knowledge in one versioned place and serves each agent
only the part that applies to the code it is touching.

Origin: a 4-developer company (Koplik) with a single monorepo containing all
its applications and shared packages.

## Goals

- Context is plain markdown, versioned in git, readable by humans and agents.
- Entries have a **path scope**: an agent working in `apps/billing` receives
  global entries plus those scoped to that path, not the whole company's
  context. Token cost stays roughly flat as the context grows.
- **AI-agnostic.** Consumption works with any MCP-capable agent, and with
  agents that only read `AGENTS.md`. Features that use an LLM are optional and
  work with any provider.
- **Optional governance.** Solo use needs no ceremony. Teams can turn on
  review. Stricter modes can come later without changing the data model.
- One static binary (Go), Linux / macOS / Windows. All text in English.

## Non-goals (v0)

- Tracking pending work (tech debt, open decisions, migrations). Deferred.
- Own approval workflow, roles and published versions (`strict` governance).
- Consuming context from other repositories, or inheritance between packages.
- A hosted service, a web UI or accounts.

## Anti-goals

- Becoming a ticket tracker.
- Requiring any specific LLM vendor, or any LLM at all.
- Making solo use feel like enterprise process.

## Decisions taken with the author

| Decision | Choice |
|---|---|
| Name | Castalia (binary `castalia`, short command `castl`) |
| Repo | Public, personal GitHub account, Apache-2.0 |
| Relation to `bita` | Built from scratch; the old repo is not a base |
| Context storage | Package with **its own nested git repo** (as `bita` does), independent from the project's code repo |
| Scope | Entries scoped by path |
| AI | Agnostic; any model or provider |
| Governance | Optional; `off` and `review` in v0, `strict` later |
| Pending items | Out of v0 |

## Calls made by Claude (to be confirmed)

- Go, single binary. Reason: author's stack and trivial installation.
- LLM layer: OpenAI-compatible endpoint **or** a user-supplied command
  (stdin to stdout). No vendor-specific adapters in v0.
- Governance `review` delegates approval to the git host (branch, PR,
  CODEOWNERS). Castalia does not implement approvals itself in v0.
- Freshness checks via entry `refs` (see below).
- `.castalia/` as the package folder name.

## Approaches considered (governance)

- **A. One binary, governance levels in config (chosen).** Same data model for
  all levels; `off` and `review` ship first, `strict` reserved.
- B. Core and governance as separate binaries/plugins. Too much infrastructure
  for a one-person project; rejected for now.
- C. No governance of its own, defer everything to the git host. Cheapest, but
  ties the tool to a host and does not cover "other people in other contexts";
  rejected.

## Design

### Package layout

```
<project>/
  .castalia/            # its own git repo; the project repo ignores it
    castalia.json       # package config (name, governance level, ...)
    entries/
      <id>.md           # one entry per file
    .gitignore          # ignores local state
```

`castalia init` creates the package, and tells the user to ignore `.castalia/`
in the project repo (it never edits the project repo itself).

### Entry format

Markdown with YAML frontmatter:

```yaml
---
id: billing-rounding
title: Invoice totals round half-even to 2 decimals
kind: rule            # rule | decision | architecture | convention
tags: [billing, money]
scope: [apps/billing/**, packages/money/**]   # empty or absent = global
refs: [packages/money/round.ts]               # code this entry describes
reviewed: 2026-12-04
supersedes: []
---
Body in markdown.
```

- `scope`: glob patterns relative to the project root, forward slashes on every
  OS. Absent or empty means global.
- `refs`: paths the entry describes. Used for freshness warnings.
- `reviewed`: last date someone confirmed the entry still holds.

### Serving context

- MCP over stdio (`castalia mcp`). Tools: `index(path?)`, `get(id)`,
  `search(query, path?)`.
- `index(path)` returns title, kind, tags and id for global entries plus
  those whose `scope` matches `path`. Bodies are fetched on demand with
  `get`.
- `castalia context <path>` prints the same index for non-MCP use (hooks,
  scripts).
- The server can be pinned to a package version (git tag) or serve the
  current commit.
- `castalia export agents` writes a short marked block into `AGENTS.md` /
  `CLAUDE.md` explaining how to use the index. It never dumps the entries.

### Governance levels

- `off` (default): `castalia save -m "..."` commits to the main branch.
- `review`: `save` creates a branch and pushes it; merging happens on the git
  host through a PR and its own rules (CODEOWNERS, required approvals).
- `strict`: reserved. Setting it in v0 fails with a clear "not implemented".

### Freshness

`castalia check` validates entries (frontmatter, duplicate ids, scope globs
that match nothing) and warns when files listed in `refs` have commits in the
project repo newer than the entry's `reviewed` date. The project repo is only
read.

### Optional LLM layer

Used by `castalia tags suggest` in v0. Configured per user (wins) or per
package:

- `openai-compatible`: base URL, model, API key from an environment variable.
  Covers OpenAI, Ollama, LM Studio, OpenRouter and most providers.
- `command`: any program that reads the prompt on stdin and writes the answer
  on stdout.

With no provider configured, everything else works unchanged.

### Commands (v0)

`init`, `new`, `list`, `open`, `show`, `check`, `context`, `mcp`, `save`,
`export agents`, `config`, `tags suggest`, `editor`, `version`.

Terminal selector, editor detection and git wrapper are the parts worth
porting from `bita` as they are generic and already solved.

## Left to the builder

- Exact ID scheme and slug rules.
- Glob library and edge cases (case sensitivity on Windows, dotfiles).
- How `search` ranks results (start with tag and title match; no embeddings).
- Release versioning commands (`castalia release`) and how the MCP pins them.
- Installer script and release pipeline.

## Later

`strict` governance, consuming a shared package from other repos, inheritance
org to team to repo, semantic conflict check with an LLM, a CI action that
comments on PRs touching `refs`, capturing entries from a diff or PR, pending
items, and a static site for reading.

## Naming notes

Castalia: the sacred spring at Delphi, a source of knowledge for all. Checked
only on GitHub, npm and Homebrew (no clear conflicts). `cast` was rejected as
the short command because it collides with Foundry's `cast`. Domains and
trademarks have not been checked.
