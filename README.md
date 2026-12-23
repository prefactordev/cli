# Prefactor CLI

Command-line interface for [Prefactor](https://prefactor.tech).

## Install

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/prefactordev/cli/main/install.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/prefactordev/cli/main/install.ps1 | iex
```

The installer downloads the release for your platform, checks it against the release's `SHA256SUMS`, and installs it to `~/.prefactor/bin/prefactor` (`%USERPROFILE%\.prefactor\bin\prefactor.exe` on Windows). It puts that directory on your `PATH`: `install.sh` adds it to your shell profile and links `prefactor` into a directory already on `PATH`, such as `~/.local/bin`, so it works at once; `install.ps1` adds it to your user `PATH`.

Pass `latest` for the newest build from `main`, or a version such as `0.8.0` to pin it:

```sh
curl -fsSL https://raw.githubusercontent.com/prefactordev/cli/main/install.sh | bash -s -- latest
```

### mise

With [mise](https://mise.jdx.dev), add the CLI to a project's `mise.toml`, which installs the newest release:

```sh
mise use packslip:github.com/prefactordev/cli
```

Add `--global` to install it for your user instead. mise checks each release's [packslip](https://packslip.dev) bundle, which this repository's release workflow signs, before installing it. Update and remove a mise installation with mise (`mise upgrade packslip:github.com/prefactordev/cli`, `mise unuse packslip:github.com/prefactordev/cli`); `prefactor update` and `prefactor uninstall` refuse to act on it and say which to run, and `prefactor doctor` shows `currentExecutableInstalledBy: mise packslip:github.com/prefactordev/cli`. mise installs stable releases only.

### Managing the installation

Manage an installation made by `install.sh` or `install.ps1` with the CLI:

| Command | Effect |
|---------|--------|
| `prefactor update [--channel stable\|latest] [--version <version>]` | Install the newest release of the channel you installed, or the one given. A pinned install stays on its version |
| `prefactor doctor` | Show where the CLI is installed, which release, and whether its directory is on `PATH` |
| `prefactor uninstall` | Remove the CLI, keeping your profiles in `~/.prefactor/prefactor.json` |

Both CLIs install to and read the same `~/.prefactor` files, and this CLI's `install` accepts the options the TypeScript CLI's `update` passes to the binary it downloads, so once the TypeScript CLI's last release updates from this repository, `prefactor update` moves a TypeScript installation over.

## First use

```sh
prefactor login                       # sign in through the browser
prefactor agents list                 # check access
prefactor setup <agent_id>            # print PREFACTOR_* values for an agent's SDK
prefactor setup --create --name "Support bot"   # or create the agent first
```

In a terminal, commands that are missing an ID let you pick it from a list: `prefactor setup` alone offers your agents, or a new one. Add `--json` to any command for JSON output.

## Skills for coding agents

The `skills/` directory holds skills that teach a coding agent to use the CLI:

- `bootstrap-existing-agent-with-prefactor-cli`: provision an agent's credentials with `prefactor setup` and write them into the project.
- `inspect-agent-run-with-prefactor-cli`: investigate an agent run from its spans and the agent's code.
- `push-agent-prompts-and-tools-with-prefactor-cli`: store an agent's system prompt, user message and tool descriptions as a prompt version with `prefactor agent-prompt-versions create`, then change the code to read them from Prefactor.

The CLI carries them, matching its version. Install them into the current project for the coding agents found in your home directory:

```sh
prefactor skills install
```

`--global` installs into your home directory instead, and `--agent` (repeatable) picks the agents: `claude-code`, `codex`, `cursor`, `opencode`, `github-copilot`, `gemini-cli`, `windsurf`, `amp`, or `universal` for any agent that reads `.agents/skills`. The directories match the [skills](https://github.com/vercel-labs/skills) CLI's, so this works too:

```sh
npx skills add https://github.com/prefactordev/cli
```

If you installed the CLI with mise, `prefactor skills install` refuses and points you to `mise skills sync`, which links the skills for the version the project uses into `.agents/skills` (or `.claude/skills`), and keeps them out of git. Set `skills.auto_sync = true` under `[settings]` in `mise.toml` to sync them whenever mise installs or upgrades the CLI.

The skills for instrumenting an agent with the SDK are in the [Prefactor TypeScript SDK](https://github.com/prefactordev/typescript-sdk/tree/main/skills).

## MCP server for AI assistants

Prefactor serves a read-only MCP server at `<base URL>/mcp` over Streamable HTTP. It lets Claude Code, Codex, Cursor and VS Code answer questions about your agents, runs, judge verdicts and alerts. Add it to the clients on this machine with:

```sh
prefactor mcp install
```

`mcp install` finds Claude Code, Codex and Cursor by their directories in your home directory, as `skills install` does, and VS Code by its settings directory. `--client` (repeatable) picks them instead: `claude-code`, `codex`, `cursor` or `vscode`. Each client gets an entry named `prefactor` whose URL is the selected profile's base URL followed by `/mcp`. Without a saved `default` profile it uses `PREFACTOR_API_URL`, or `https://app.prefactorai.com`. Restart the client, or reload its MCP servers, afterwards. Cursor asks you to approve a server in a project's `.cursor/mcp.json` before it starts it.

| Client | `--global` (the default) | `--project` |
|--------|--------------------------|-------------|
| Claude Code | `~/.claude.json` (user scope) | `.mcp.json` |
| Codex | `~/.codex/config.toml` (or `$CODEX_HOME/config.toml`) | `.codex/config.toml`, which Codex reads in trusted projects |
| Cursor | `~/.cursor/mcp.json` | `.cursor/mcp.json` |
| VS Code | `mcp.json` in the VS Code user directory | `.vscode/mcp.json` |

The project is the git repository that contains the current directory. Only the `prefactor` entry changes: other servers, settings and the order of keys stay as they were. Each file is copied to `<file>.prefactor.bak` before it changes, and running the command again changes nothing. A file the CLI cannot edit safely, such as JSON with comments, is left alone and reported; `prefactor mcp config` prints the entry to add by hand.

| Command | Effect |
|---------|--------|
| `prefactor mcp install [--client <client>]... [--project\|--global] [--auth oauth\|api-token]` | Add the server to the clients found, or those given |
| `prefactor mcp config --client <client> [--project\|--global] [--auth oauth\|api-token]` | Print the entry for one client without writing it, for teams that manage client configuration themselves. It makes no request to Prefactor |
| `prefactor mcp uninstall [--client <client>]... [--project\|--global]` | Remove only the `prefactor` entry, from every client or those given |
| `prefactor mcp token [--config <file>]` | Print the profile's read-only token, creating it if there is none, for `--auth api-token` |

All of them take `--profile`.

### Signing in with OAuth (the default)

By default the entry holds only the URL. The client signs you in to Prefactor in the browser the first time it connects, and keeps its own sign-in. Prefactor is the OAuth authorisation server, so the client needs no token from the CLI and `mcp install` makes no request to Prefactor.

| Client | Entry | How to sign in |
|--------|-------|----------------|
| Claude Code | `"prefactor": {"type": "http", "url": "<base URL>/mcp"}` in `mcpServers` | Run `/mcp` in Claude Code, choose `prefactor`, then Authenticate |
| Codex | `[mcp_servers.prefactor]` with `url = "<base URL>/mcp"` | Run `codex mcp login prefactor` |
| Cursor | `"prefactor": {"url": "<base URL>/mcp"}` in `mcpServers` | Open Cursor Settings, then MCP, and choose Connect |
| VS Code | `"prefactor": {"type": "http", "url": "<base URL>/mcp"}` in `servers` | Start the server, then accept the sign-in prompt |

### Signing in with a read-only API token

`--auth api-token` is for clients, or CI, that cannot sign in through a browser. The client sends a read-only account API token as a bearer token. The MCP server refuses a full-access token, such as the one `prefactor login` creates.

No command writes a token into a client's configuration. Codex, Cursor and Claude Code read it from the `PREFACTOR_MCP_TOKEN` environment variable, which you set before starting them:

```sh
export PREFACTOR_MCP_TOKEN="$(prefactor mcp token)"
```

| Client | Entry |
|--------|-------|
| Claude Code | `"type": "http"`, `"url"` and `"headers": {"Authorization": "Bearer ${PREFACTOR_MCP_TOKEN}"}` |
| Codex | `url` and `bearer_token_env_var = "PREFACTOR_MCP_TOKEN"` |
| Cursor | `"url"` and `"headers": {"Authorization": "Bearer ${env:PREFACTOR_MCP_TOKEN}"}` |
| VS Code | `"type": "http"`, `"url"` and `"headers": {"Authorization": "Bearer ${input:prefactor-mcp-token}"}`, with a password input that asks for the token the first time the server starts and keeps it in VS Code's secret storage |

The first time `mcp install --auth api-token` or `mcp token` runs for a profile, it creates a read-only account API token for the profile's account (`api-tokens create --token-scope account --role read_only`), which expires after 90 days. It keeps the token in the profile, in `prefactor.json` next to the profile's own token, as `mcp_api_key`, `mcp_api_key_id` and `mcp_api_key_expires_at`. The file keeps its `0600` permissions. Later runs check the token with Prefactor and reuse it. When Prefactor refuses it (it was revoked or has expired), or it expires within 7 days, the CLI creates a new one, stores it and revokes the old one. `mcp install` prints the token's ID; revoke it with `prefactor api-tokens revoke <id>`. When the token is replaced, export `PREFACTOR_MCP_TOKEN` again.

If Prefactor refuses to create a token because the profile's own token cannot create tokens, for example because it is already read-only, the commands use the profile's own token, but only after Prefactor confirms it is read-only.

`prefactor login` and `prefactor profiles add` replace the whole profile, so the next run creates a new read-only token; the old one still works until it expires or you revoke it. The TypeScript CLI does not know the `mcp_*` keys and drops them when it saves `prefactor.json`, with the same effect.

`--auth api-token` needs a saved profile to keep the token in; `PREFACTOR_API_TOKEN` is not enough.

### Upgrading from the local server

Earlier versions of `mcp install` set clients up to start a local server with `prefactor mcp serve`. That command has been removed. Run `prefactor mcp install` again to replace those entries with the remote one, or `prefactor mcp uninstall` to remove them.

### MCP tools or CLI commands

Use the MCP tools to ask questions: what agents exist, how their runs went, what a judge said about a run, which alerts are open. Use the CLI's other commands to make changes (creating agents, judges and deployment tokens, editing knowledge bases), in scripts and in CI, and for data the MCP tools do not cover, such as writing a run's full context to a file with `agent-instances agent-context --output`. The bundled skills say the same to coding agents.

## Commands

| Command | Description |
|---------|-------------|
| `prefactor login` | Sign in through the browser and save the token to the `default` profile |
| `prefactor profiles list` | List configured profiles |
| `prefactor profiles add <name> [baseUrl] --api-token <token>` | Add or update a profile |
| `prefactor profiles remove <name>` | Remove a profile |
| `prefactor setup [agent_id] [--create --name <name> [--description <text>]]` | Mint a deployment token for an agent and print `PREFACTOR_*` setup values, or JSON with `--json` |
| `prefactor ping [--api-token <token>] [--api-url <url>]` | Verify the selected or supplied API token |
| `prefactor mcp install`, `config`, `uninstall`, `serve`, `token` | Connect AI assistants to the read-only Prefactor MCP server (see [MCP server for AI assistants](#mcp-server-for-ai-assistants)) |
| `prefactor import langfuse --dry-run [--env <file>] [--days <n>]` | Show the agents and runs an import from Langfuse would bring in, sending nothing to Prefactor (see [`import langfuse`](#import-langfuse)) |
| `prefactor pfid generate [--count <n>] [--account-id <id>]` | Generate Prefactor IDs |
| `prefactor version` | Print the CLI version |
| `prefactor install`, `update`, `doctor`, `uninstall` | Manage the installed CLI (see [Install](#install)) |

Resource commands cover every operation in the Prefactor API, grouped by resource; `api/coverage.yaml` lists the few left out on purpose. The groups are `accounts`, `environments`, `agents`, `judges`, `agent-versions`, `agent-schema-versions`, `agent-deployments`, `agent-associations`, `agent-instance-associations`, `agent-knowledgebase-links`, `agent-risk-versions`, `agent-prompt-versions`, `agent-instances`, `agent-spans`, `alerts`, `teams`, `people`, `risk-profiles`, `integrations`, `api-tokens`, `admin-users`, `admin-user-invites`, `llm-providers`, `llm-provider-models`, `knowledgebases`, `knowledgebase-documents`, `knowledgebase-document-revisions`, `knowledgebase-revisions`, `bulk` and `utils`. Run `prefactor <group> --help` for the subcommands.

Each command has an option for every field of its API request, named after the field in kebab case: `agent_version_id` is `--agent-version-id` and `time_range[start_at]` is `--time-range-start-at`. List commands take `--sort-field`, `--sort-direction`, `--pagination-offset` and `--pagination-page-size`. JSON options accept a JSON value or `@path/to/file.json`.

### Global flags

| Flag | Environment variable | Effect |
|------|----------------------|--------|
| `--json` | `PREFACTOR_OUTPUT_FORMAT=json` | Print JSON from every command except `--version`/`-V`, including `version`, `profiles` and `login` (whose instructions and token prompt then go to stderr). The variable only sets the default, so `--content-only` still prints plain content, and values other than `json` are ignored |
| `--fields <a,b.c>` | | Keep only these fields of the JSON output. Paths continue through arrays, so `summaries.id` keeps the id of every summary. Implies `--json` |
| `--no-input` | `PREFACTOR_NO_INPUT=1` | Never prompt |
| `--yes` | | Accept the default answer to every prompt |

The CLI is interactive only when stdin and stdout are terminals and no coding agent is detected: none of `CLAUDECODE`, `CURSOR_AGENT`, `GEMINI_CLI`, `CODEX_SANDBOX`, `CODEX_CI`, `AGENT` or `AI_AGENT` is set to a value other than empty, `0`, `false`, `no` or `off`. Otherwise a command that needs missing input fails at once and names the flag to pass, so an agent never waits on a prompt.

### `setup`

`setup <agent_id>` checks the agent exists, chooses an environment, creates a deployment token for the agent there, pings with it to check it, and prints the values an SDK reads: `PREFACTOR_API_URL`, `PREFACTOR_API_TOKEN`, `PREFACTOR_AGENT_ID` and `PREFACTOR_AGENT_IDENTIFIER`. `--create --name <name>` creates the agent first. The environment is that of the agent's only deployment, or of its only deployment with a current version; an agent with no deployment uses the first environment of the first account.

In interactive mode, `setup` with no agent shows a picker of agents with a choice to create one, and asks for the new agent's name and description. It asks which environment to use instead of choosing when the agent has several deployments, or, with no deployment, when there are several accounts or environments. Outside interactive mode it fails or chooses as above, like the TypeScript CLI.

### `import langfuse`

`import langfuse --dry-run` shows what an import from Langfuse would bring in. It needs no Prefactor login and sends nothing to Prefactor. Without `--dry-run` the command stops and says uploading is not available yet.

It reads `LANGFUSE_PUBLIC_KEY`, `LANGFUSE_SECRET_KEY` and `LANGFUSE_BASE_URL` (or `LANGFUSE_HOST`, defaulting to `https://cloud.langfuse.com`) from the first of these that sets both keys, and says which one it used:
1. The shell environment. When mise is active, this includes its `[env]` section.
2. The nearest `.env`, from the current directory up to the root of its git repository.

Quoted values are accepted. `--env <file>` reads the keys only from that file, in `.env` format. When the file that gave the keys sets no host, the host comes from `LANGFUSE_BASE_URL` or `LANGFUSE_HOST` in the shell, or is the default. The command says which source gave the host.

When no source sets both keys, the command stops, says where it looked and which variables to set, and does not ask for the keys.

Prefactor cannot import from Langfuse's HIPAA region: when the host is `hipaa.cloud.langfuse.com`, the command stops before sending any request.

The command then:
1. Shows the Langfuse project and organisation the keys belong to. A `401` usually means the keys are for another region, so it says how to set `LANGFUSE_BASE_URL`.
2. Checks the keys can read traces, with a one-row Observations API v2 query, because the projects call succeeds even for keys that cannot. When Langfuse answers `403` (no `traces:read` permission), it stops, explains how to create a Viewer key (Project Settings > API Keys > Create new API keys > Viewer; Full access and Developer keys also work) and says which variables to set to it.
3. Counts runs (root observations) by trace name and environment over the last `--days` days (30 by default), with the Metrics API v2. That API returns at most 1,000 rows and cannot page, so when a query fills them the command splits the window in two and counts each half.
4. In interactive mode, lists the trace names busiest first, all ticked, and lets you untick them. Each trace name becomes one agent.
5. Prints the plan: each agent with its runs per environment, the total, and a rough estimate of how long reading the runs takes at the Langfuse Hobby plan's 30 requests a minute. Outside interactive mode, and with `--json`, the plan is JSON, without the estimate.

The CLI never prints or logs the keys, including in errors and JSON. Requests that get `429` wait as `Retry-After` asks.

### Output

At a terminal, results are drawn for reading:
- Lists are tables, with the name, status, a time and the ID first. They drop the least useful columns to fit the width, and say where the page sits in the list.
- Single resources are cards, with counts such as `instance_counts` drawn as bars.
- Spans, instances and alerts get a duration and a timeline of when each ran.
- Statuses are coloured, times are relative, and `prefactor --help` lists every command group.

Output that goes to a pipe or a file, `--json`, `--fields`, `PREFACTOR_OUTPUT_FORMAT=json` and a detected coding agent all get JSON and plain help, exactly as the TypeScript CLI prints them. `NO_COLOR` keeps the layout without colour.

### Pickers and `@latest`

In interactive mode, a command missing a required resource ID shows a list to choose from (type `/` to search), for example the agents for `prefactor agent-instances list`. Every other check runs first, so the CLI never asks you to pick for a command that would fail anyway. Resources that belong to another, such as an agent's instances, ask for the parent first unless the command already has it. A list with one entry is used without asking, except on commands that delete, revoke, terminate, archive, retire, suspend or discard data. Pickers draw on stderr, so stdout keeps the command's output; they show at most 1000 entries, the newest first except for revisions, which the API cannot sort. `agent-instance-associations` pickers ask for a judge, then one of its runs.

There are no pickers outside interactive mode, when stderr is not a terminal, with `--yes`, or with JSON output (`--json`, `--fields` or `PREFACTOR_OUTPUT_FORMAT=json`); a missing ID then fails with the argument or flag to pass.

`@latest` stands for the instance of an agent with the highest ID, which is the newest one created, wherever an agent instance ID is accepted, including inside ID lists: `prefactor agent-instances retrieve @latest`. Scope it to an agent with `<agent_id>/@latest`, which works without a terminal. Without a scope, the agent comes from the command's `--agent-id`, or from a picker in interactive mode. Where a judge run is expected, as in `agent-instance-associations list-from --agent-instance-ids`, `<judge_id>/@latest` is the judge's newest run. Case does not matter.

`--profile <name>` or `PREFACTOR_PROFILE` selects a profile. Without either, the `default` profile is used, and `PREFACTOR_API_TOKEN` and `PREFACTOR_API_URL` apply when it is not configured.

Profiles live in `prefactor.json`, looked up as the TypeScript CLI does: first in the root of the git repository that contains the current directory (or the current directory outside a repository), then next to the binary, or in the parent of its directory when that directory is named `bin`. Symlinks to the binary are followed. The managed install at `~/.prefactor/bin/prefactor` therefore uses `~/.prefactor/prefactor.json`.

### Differences from the TypeScript CLI

Commands, flags, output, help and errors match the TypeScript CLI, renamed to kebab case. Command-line mistakes are reported in Commander's words and order. These differences are deliberate:

- Requests send `sorting[field]`/`sorting[direction]` and `agent_ids[]`/`agent_instance_ids[]`/`statuses[]`, the forms p2 accepts. The TypeScript CLI sends `sorting=-name` and repeated `agent_ids=` or `statuses=`, which p2 rejects.
- Help for a subcommand ends with a "Global Options:" section listing `--profile` and the flags below it.
- When the server does not offer the browser login, `login` asks for a token only in interactive mode. It does not read one piped on stdin; use `prefactor profiles add default <baseUrl> --api-token <token>` instead.
- The `X-Prefactor-SDK` header is `prefactor-cli@<version>` rather than `@prefactor/core@<version>`.
- Errors that come from the runtime are worded by Go rather than Bun, for example invalid JSON in a flag, a missing `@file` and network failures.
- Pickers, `@latest`, `--json`, `--fields`, `--no-input` and `--yes` are new.
- Commands and options for API operations and request fields the TypeScript CLI lacks are new: `agent-instances create` and `send-message`, `admin-users update-role`, `admin-user-invites resend`, `api-tokens update`, the `agent-knowledgebase-links` and `agent-risk-versions` groups, and options such as `environments create --purpose`. Their values are checked as the TypeScript CLI checks its own, with choices listed in help. Where p2 is stricter than the OpenAPI document, the CLI says so: `--pagination-page-with-id` is refused without `--sort-field`, and the help for `environments create --purpose` says p2 requires it. The option stays optional there so that the command still matches the TypeScript CLI, which has no `--purpose`.
- `playground` is left out.
- `install --version <version>` and `update --version <version>` install that version. The TypeScript CLI prints its own version for them instead, so a pinned install or update there does nothing.
- `install.ps1` adds the bin directory to the user's `PATH`.
- `setup` fails with "API token create response is missing token." when the token response has no token, where the TypeScript CLI prints `undefined` as the token and pings with it.
- IDs in a request path are escaped, as the OpenAPI document's single path segment requires: `teams retrieve a/b` requests `/api/v1/team/a%2Fb`. Many TypeScript commands put the ID in the path as given, so `a/b`, `?` and `#` change the request there.
- Integer options such as `--pagination-page-size`, `--pagination-offset` and `pfid generate --count` refuse values beyond the 64-bit integer range, which the API declares them as. The TypeScript CLI rounds them and sends values such as `1e+22`.
- JSON options are sent as written, so duplicate keys, number spelling such as `1.50`, and large integers reach the API unchanged; a number too large for JSON, such as `1e400`, is an error. The TypeScript CLI parses and re-serializes them, which keeps the last duplicate, writes `1.5`, rounds large integers and turns `1e400` into `null`.
- Base URLs must be well formed: `profiles add` and requests refuse an empty URL, surrounding spaces, `http:/host` and backslashes, which the TypeScript CLI's URL parser accepts. Both refuse a port above 65535.
- `uninstall` also removes the empty `~/.prefactor/bin` and `~/.prefactor` directories, which the TypeScript CLI means to remove but leaves behind.
- Request bodies list their fields in alphabetical order, and requests without a body still send `Content-Type: application/json`.
- `login` gives up on a request that takes more than 30 seconds, and `update` on a download that takes more than 5 minutes. The TypeScript CLI waits indefinitely.
- `update` and the install scripts download releases from `prefactordev/cli` rather than `prefactordev/typescript-sdk`.

## Development

The Go toolchain and golangci-lint are pinned with [mise](https://mise.jdx.dev):

```sh
mise install
go build ./cmd/prefactor
go test ./...
golangci-lint run ./...
```

### API client

`api/openapi.json` is the OpenAPI document the live API serves at `https://app.prefactorai.com/api/v1/openapi`, with its keys sorted (`jq -S .`). `internal/api/client.gen.go` is generated from it and committed:

```sh
go generate ./...
```

Generation first runs `tools/specnormalize`, which writes `api/openapi.normalized.json`. The p2 document describes most request bodies as `"in": "body"` parameters, which OpenAPI 3.0 does not allow, so the normaliser moves them into a JSON `requestBody` before `oapi-codegen` runs. CI fails when the committed generated files differ from a fresh `go generate`.

`test/parity/contract_test.go` checks the requests this CLI sends against the document: `test/parity/contract-cases/` has a valid invocation of every operation, and each request's operation, parameters, body fields and types must match it. It runs with `go test ./...`.

`api/coverage.yaml` maps every operation in the OpenAPI document to the command that calls it, or marks it excluded or pending. `go test ./...` fails when an operation is missing from it, and when a command has no option for a field of its operation's request (`internal/cli/request_fields_test.go` lists the few exceptions).

`.github/workflows/spec-sync.yml` fetches that document each day and, when it differs, opens a pull request from the `spec-sync` branch with the new document and regenerated client. That pull request's CI shows what has to change. It uses no secrets: the document is public, and the workflow opens the pull request with `GITHUB_TOKEN`. Pull requests opened that way do not trigger CI, so the workflow dispatches `ci.yml` on the `spec-sync` branch and its checks show on the pull request. This needs "Allow GitHub Actions to create and approve pull requests" in the repository's Actions settings.

### Parity with the TypeScript CLI

`test/parity` runs the cases in `test/parity/cases/` through the TypeScript CLI and this CLI against a recording server, and compares requests, output and exit codes. It also compares every command's `--help`, except the root's, which lists options and commands only one CLI has. Options and commands this CLI adds from the API are left out of the comparison:

```sh
PARITY_TS_CLI="bun ~/code/typescript-sdk/packages/cli/src/bin/cli.ts" go test -tags parity ./test/parity/
```

Build the TypeScript SDK first (`bun run build` in that repository), because the TypeScript CLI runs against the built `@prefactor/core`.

### Releases

Pushing a tag `vX.Y.Z` releases that version: `.github/workflows/release.yml` builds the archives with [GoReleaser](https://goreleaser.com) (`.goreleaser.yaml`) as a draft release with `SHA256SUMS` and GitHub's generated release notes, smoke tests them on macOS, Linux (glibc and musl) and Windows, on x64 and arm64, then publishes the release, which makes it the one the stable channel installs. Versions continue from the TypeScript CLI's last release, which is v0.7.0 or v0.7.1, so the first release here is v0.8.0 or later; the workflow refuses an older tag.

Each push to `main` replaces the `canary` pre-release, which the latest channel installs, after the same smoke tests (`.github/workflows/canary.yml`). Its version is the next patch version with the commit, such as `0.7.1-canary.1a2b3c4`.

After a release or canary is published, `.github/workflows/verify-install.yml` installs it from GitHub with the real install scripts on every platform.

The archive names are the TypeScript CLI's, which both CLIs' `update` download: `prefactor-<darwin|linux|windows>-<x64|arm64>.<tar.gz|zip>`, and `prefactor-linux-<x64|arm64>-musl.tar.gz`, which holds the same static Linux build. To build them locally and run the smoke test:

```sh
goreleaser release --snapshot --clean
scripts/smoke.sh dist canary
```

`go test ./...` runs `install.sh`, and `install.ps1` when `pwsh` is installed, against a local release server (`test/installers`).

### Command-line checks

`internal/cli/commander_flags.go` holds each option's string, choices and argument parser as the TypeScript CLI defines them. It is generated from `internal/cli/testdata/typescript-commands.json` by `go generate ./...`. To refresh the JSON after the TypeScript CLI changes:

```sh
bun tools/commandergen/dump-commands.ts ~/code/typescript-sdk/packages/cli/src/cli.ts > internal/cli/testdata/typescript-commands.json
```

`go test ./...` checks every command, argument and option against it, including descriptions and option order. A command or option the TypeScript CLI lacks must call an API operation or send one of its request fields.
