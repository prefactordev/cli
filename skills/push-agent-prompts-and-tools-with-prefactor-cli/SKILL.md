---
name: push-agent-prompts-and-tools-with-prefactor-cli
description: Use when an agent's prompts and tool descriptions should be managed in Prefactor, after the agent is instrumented with a Prefactor SDK. Finds the system prompt, user message and tool descriptions in the code, stores them as a prompt version with `prefactor agent-prompt-versions create`, then changes the code to read them from Prefactor.
---

# Push prompts and tools with the Prefactor CLI

Find the agent's system prompt, user message and tool descriptions, store them in Prefactor as a prompt version with the CLI, and once the human confirms the result, change the code to read them from Prefactor.

Core principle: store the prompt version first, then change the code. Keep the original text in code.

## When to use

Apply this skill when the user asks to:

- "manage this agent's prompts in Prefactor"
- "send the prompts and tools to Prefactor"
- "let us edit the system prompt or tool descriptions in Prefactor"

Run it after `bootstrap-existing-agent-with-prefactor-cli` and the SDK's `instrument-existing-agent-with-prefactor-sdk` skill. Reading prompts from Prefactor needs a `@prefactor/core` release with `agentPrompt()` and the `executionMode` option. Applying stored tool descriptions needs an integration that supports them; today that is `@prefactor/ai` (the Vercel AI SDK). With another integration, store and read the prompts only, and leave tools out.

## Prerequisites

- `prefactor version` prints a version, and the human has run `prefactor login`. Do not run `prefactor login` or create API tokens yourself.
- `PREFACTOR_AGENT_ID` is set from `prefactor setup`.
- The environment the prompt version is for. Run `prefactor agent-deployments list --agent-id <agent_id> --json` and use the deployment's `environment_id`. If the agent has several deployments, ask the human which environment to use.

## 1. Find the prompts and tools

Look for:

- **System prompt**: the system prompt or instructions passed to the model. It is usually a string constant, a template literal or a file read at start-up.
- **User message**: the first user message, only for an agent that runs from one fixed message, such as a scheduled report. Leave it out for an agent that people chat with.
- **Tools**: tools passed to the model, with their names, descriptions and the descriptions of their top-level parameters. With the AI SDK these are the objects built with `tool({ description, inputSchema })` and passed as `tools` to `generateText` or `streamText`. The tool name is the key in that object.

Leave out text that changes on every run, such as retrieved documents or conversation history.

## 2. Write the content file

Write the content to `prefactor/agent-prompt.json`, in this format:

```json
{
  "system_prompt": "You are a support agent.",
  "tools": [
    {
      "name": "lookup_order",
      "description": "Looks up an order by id.",
      "parameters": [{ "name": "order_id", "description": "Order id" }]
    }
  ]
}
```

- Include at least one of `system_prompt`, `user_message` or `tools`. Leave a field out to keep what the code has.
- Tool names must match the keys the code passes to the model exactly, and must not repeat. List tools in name order.
- Prefactor stores only descriptions. Each tool's input schema and parameter types stay in the code. Leave a `description` out to keep the one in code.
- Copy prompt text exactly, including whitespace and line breaks.

Commit the file. It is what CI stores later (step 7).

## 3. Store the prompt version and confirm

Show the human a summary: the first line of the system prompt and user message, and each tool name with its description. Ask them to confirm before storing it.

```bash
prefactor agent-prompt-versions create \
  --agent-id <agent_id> \
  --environment-id <environment_id> \
  --content @prefactor/agent-prompt.json \
  --json
```

The output has the prompt version's `id` and `version_number`. Content that matches an existing prompt version of the agent reuses that version. With `--environment-id`, the prompt version becomes the one the agent's deployment in that environment uses. Tell the human the version number. Do not change the code until they confirm the prompt version looks right.

To use an existing prompt version in an environment instead, run `prefactor agent-deployments set-prompt-version <deployment_id> --agent-prompt-version-id <prompt_version_id>`.

If the command fails with a validation error, fix the file and run it again. If it fails with `not_permitted`, the signed-in profile is read-only or deployment-scoped; ask the human to sign in with full access.

## 4. Change the code to read from Prefactor

Only make this change once every environment the agent runs in has a prompt version, and the human agrees. With `@prefactor/ai`:

```ts
const prefactor = init({
  provider: new PrefactorAISDK(),
  httpConfig: { ...httpConfig, executionMode: 'prompt_managed' },
});

const prompt = await prefactor.agentPrompt();

const result = await generateText({
  model,
  system: prompt.systemPrompt ?? SYSTEM_PROMPT,
  tools: prompt.tools(tools),
  prompt: input,
});
```

- `executionMode: 'prompt_managed'` registers each run as a prompt-managed agent version, so Prefactor gives the run the current prompt version of its environment. Without it, runs register as `remote` and get no stored prompt.
- A prompt-managed run can't register in an environment without a prompt version: `agentPrompt()` rejects with `AgentPromptVersionMissingError`. It rejects with `AgentPromptLoadError` for any other failure, such as when Prefactor can't be reached. The SDK has no built-in fallback prompts. Don't run the agent when `agentPrompt()` rejects, unless the human asks for the agent to run with the prompt in code; then catch `AgentPromptLoadError` and use the original text.
- Call `agentPrompt()` once at the start of each run, before the first model call. It registers the run. In a long-running process, call `prefactor.finishCurrentRun()` between runs so the next run registers again and picks up a newer prompt version.
- `prompt.systemPrompt` and `prompt.userMessage` are the stored text, or `null` when the prompt version doesn't have them. Use the original text for a `null` value.
- `prompt.tools(tools)` returns copies of the tools with the stored descriptions applied, matched by tool name and top-level parameter name. Anything without a stored description keeps its own.
- Change only how the prompt text and tools reach the model. Do not move or rename the original constants.
- To stop using stored prompts, remove `executionMode` or set it to `'remote'`.

## 5. Record how the agent is expected to run

If the human agrees, record that the agent is expected to run with prompts from Prefactor:

```bash
prefactor agents update <agent_id> --execution-mode prompt_managed
```

The agent's execution mode guides how Prefactor shows the agent. It doesn't decide how runs register or whether a run gets a stored prompt; the code's `executionMode` does that.

## 6. Verify

- `prefactor agent-prompt-versions list --agent-id <agent_id> --json` lists the stored prompt version, and `prefactor agent-deployments retrieve <deployment_id> --json` shows it as `current_prompt_version_id`.
- Run the agent once. `prefactor agent-instances list --agent-id <agent_id> --agent-prompt-version-id <prompt_version_id> --json` lists the run.
- The project builds and its tests pass.

## 7. Keep Prefactor up to date

When prompts or tools change in code, update the content file and store it again. Unchanged content reuses the existing prompt version, so it is safe to run on every merge. Offer to add a CI step on the main branch:

```bash
prefactor agent-prompt-versions create --agent-id "$PREFACTOR_AGENT_ID" \
  --environment-id "$PREFACTOR_ENVIRONMENT_ID" \
  --content @prefactor/agent-prompt.json --json
```

CI needs an account API token with full access, set up by the human. Storing with `--environment-id` replaces any prompt version someone chose or edited in Prefactor for that environment, so mention this when offering the CI step.

## Common mistakes

- Changing the code before the prompt version is confirmed.
- Setting `executionMode: 'prompt_managed'` in code before every environment has a prompt version.
- Expecting `prefactor agents update --execution-mode prompt_managed` to give runs the stored prompt; only the code's `executionMode` does that.
- Deleting the prompt text from code; it is used for anything the prompt version doesn't have.
- Tool names in the file that do not match the names the code passes to the model, so stored descriptions are never applied.
- Putting input schemas or parameter types in the file; only descriptions are stored.
- Storing with a deployment-scoped token; it needs the signed-in profile or an account token.
