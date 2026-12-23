---
name: bootstrap-existing-agent-with-prefactor-cli
description: Use when Prefactor resources and runtime credentials need to be provisioned via the Prefactor CLI before SDK instrumentation is added.
---

# Bootstrap agent with Prefactor CLI

Provision Prefactor credentials with the CLI before changing application code.

Core principle: provision first, instrument second.

## Coding assistant usage

Apply this skill first when the user asks to:

- "set up Prefactor for this agent"
- "register a Prefactor agent and get env vars"
- "use the CLI to bootstrap Prefactor"
- "prepare IDs and env vars before instrumentation"

After this skill completes:

1. If the provider is supported, continue with the `instrument-existing-agent-with-prefactor-sdk` skill from the [Prefactor TypeScript SDK](https://github.com/prefactordev/typescript-sdk/tree/main/skills).
2. If the provider is unsupported, continue with that repository's `create-provider-package-with-core` skill.
3. Hand off the setup env values and the selected package.
4. If the user wants to manage the agent's prompts and tool descriptions in Prefactor, continue after instrumentation with the `push-agent-prompts-and-tools-with-prefactor-cli` skill.

## Prerequisites

- The Prefactor CLI is installed: `prefactor version` prints a version. If it is missing, ask the human to install it with `curl -fsSL https://raw.githubusercontent.com/prefactordev/cli/main/install.sh | bash` (macOS and Linux) or `irm https://raw.githubusercontent.com/prefactordev/cli/main/install.ps1 | iex` (Windows PowerShell).
- If the project uses mise (it has a `mise.toml`, `.mise.toml` or `mise/config.toml`) and its config does not list `packslip:github.com/prefactordev/cli`, offer to run `mise use packslip:github.com/prefactordev/cli` in the project root, whether or not the CLI is already installed. It installs the newest CLI and adds it to the project's mise config, so everyone working on the project has the CLI and `mise upgrade` keeps it current. Run it only if the human agrees.
- The human has already run `prefactor login` in a real terminal.
- You are working in the project root (or the directory that should receive env values).

Do not run `prefactor login`, `prefactor profiles add`, or invent API tokens. If setup fails because the CLI is not signed in, stop and ask the human to run `prefactor login`.

## CLI, not MCP tools

Use the CLI for this skill even when the Prefactor MCP tools are available. The MCP server only reads Prefactor and cannot create agents or tokens. Use MCP tools to ask about agents and runs once the agent is instrumented.

## CLI workflow

Use one setup command. Pass `--json` so you can parse fields reliably; JSON output and a coding agent's shell both turn off the CLI's prompts, so setup never waits for input.

Existing agent:

```bash
prefactor setup <agent_id> --json
```

New agent:

```bash
prefactor setup --create --name "<short-agent-name>" --description "<short description>" --json
```

`prefactor setup` checks the agent, chooses the environment of its deployment, mints a deployment-scoped runtime token, validates that token with ping, and prints:

- `api_url`
- `api_token`
- `agent_id`
- `agent_identifier`

If setup cannot choose an environment, because the agent has several deployments and none or several have a current version, report the error to the human rather than creating environments or tokens yourself.

Treat setup output as the single source of truth for Prefactor configuration. Do not list accounts, create environments, create API tokens manually, or register agent instances as part of first-run bootstrap.

## Write env values

Add the setup values to the project's existing env pattern (same file type, loading mechanism, and naming conventions as other secrets). Prefer the API-key pattern if several exist.

Map JSON fields to:

```bash
PREFACTOR_API_URL=<api_url>
PREFACTOR_API_TOKEN=<api_token>
PREFACTOR_AGENT_ID=<agent_id>
PREFACTOR_AGENT_IDENTIFIER=<agent_identifier>
```

Do not invent a new secret layout. Do not commit `prefactor.json` (it can contain profile tokens).

## Package selection

Inspect the project and choose the matching Prefactor adapter:

- LangChain -> `@prefactor/langchain`
- AI SDK -> `@prefactor/ai`
- OpenClaw -> `@prefactor/openclaw`
- Claude SDK -> `@prefactor/claude`
- Custom/unsupported provider -> the `create-provider-package-with-core` skill from the Prefactor TypeScript SDK

Install the chosen package with the project's existing package manager. When handing off to instrumentation, import helpers from that same adapter package.

## Verification

- Setup exited successfully.
- Env values match setup output.
- Package choice matches the provider.
- `prefactor.json` is not staged for commit.

## Common mistakes

- Instrumenting code before running `prefactor setup`.
- Running `prefactor login` or creating tokens outside setup.
- Ignoring setup JSON and inventing env keys or package names.
- Mixing adapter `init` with `withSpan`/`shutdown` from `@prefactor/core` unless an explicit tracer is passed.
- Committing `prefactor.json`.
