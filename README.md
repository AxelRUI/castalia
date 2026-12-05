# Castalia

Versioned project context, served to AI agents by path.

Teams forget how things are supposed to be done: business rules, shared
packages, conventions. Agents only follow them if someone repeats them every
time, or if a huge `AGENTS.md` is loaded on every pass. Castalia keeps that
knowledge as markdown in git and gives each agent **only the entries that apply
to the path it is working on**. It works with any model or agent.

> Status: v0, in development. See [docs/design.md](docs/design.md).

## Install

Linux and macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/AxelRUI/castalia/main/install.sh | sh
```

This installs `castalia` and the short alias `castl` in `~/.local/bin`
(`--dir` to change it, `--version vX.Y.Z` to pin). On Windows, download the
`.zip` from the releases page. From source (Go): 
`go install github.com/axelrui/castalia/cmd/castalia@latest`. Requires `git`.

## First steps

```sh
castalia init                                   # creates .castalia/ (its own git repo)
castalia new billing-rounding --title "Totals round half-even" \
  --kind rule --scope "apps/billing/**"
castalia context apps/billing                   # what an agent gets for this path
castalia check                                  # validate, warn about stale entries
castalia save -m "Add billing rounding rule"    # commit
castalia mcp                                    # serve to your agent
```

`init` tells you to add `.castalia/` to your project's `.gitignore`; Castalia
never edits the project repo.

## Entries

One markdown file per entry in `.castalia/entries/`:

```yaml
---
id: billing-rounding
title: Invoice totals round half-even to 2 decimals
kind: rule            # rule | decision | architecture | convention
tags: [billing, money]
scope: [apps/billing/**, packages/money/**]   # empty = global
refs: [packages/money/round.ts]               # code this entry describes
reviewed: 2026-12-04
---
Body in markdown.
```

`check` warns when files in `refs` changed after `reviewed`, so forgotten rules
become visible.

## Connect an agent

MCP (stdio) with any compatible client:

```json
{ "mcpServers": { "castalia": { "command": "castalia", "args": ["mcp"] } } }
```

Tools: `index(path)`, `get(id)`, `search(query, path)`. `index` returns the
global entries plus those scoped to the path, and the agent reads bodies on
demand. Pin a released version with `castalia release v1.0.0` and
`castalia mcp --at v1.0.0`.

No MCP? `castalia export agents` writes a short block into `AGENTS.md` (or
`--file CLAUDE.md`) that tells the agent to run `castalia context <path>`.

## Governance

Set `"governance"` in `.castalia/castalia.json`:

- `off` (default): `castalia save` commits to `main`.
- `review`: `save` commits on a branch and pushes it; approve with a pull
  request and your host's rules (CODEOWNERS, required reviews).
- `strict`: reserved for a later version.

## Optional: an LLM for tags

`castalia tags suggest [--apply]` proposes tags for untagged entries. It needs
a provider, configured per user (stored outside the package, never the key):

```sh
# any OpenAI-compatible endpoint: OpenAI, Ollama, LM Studio, OpenRouter...
castalia config set llm.provider openai-compatible
castalia config set llm.baseUrl http://localhost:11434/v1
castalia config set llm.model llama3.1
castalia config set llm.apiKeyEnv OPENAI_API_KEY    # name of the env var

# or any program: prompt on stdin, answer on stdout
castalia config set llm.provider command
castalia config set llm.command my-llm-script --flag
```

Without a provider, every other command works unchanged. Entry contents are
sent to the provider you choose.

## Commands

`init`, `new`, `list`, `show`, `open`, `context`, `check`, `save`, `release`,
`mcp`, `export agents`, `config`, `tags suggest`, `editor set`, `version`.
`list` is interactive in a terminal (Enter opens the entry in your editor).

License: Apache-2.0.
