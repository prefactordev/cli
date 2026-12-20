package cli

import (
	"context"
	"net/http"

	"github.com/spf13/cobra"

	"github.com/prefactordev/cli/internal/api"
)

// newAgentPromptVersionsCommand returns the commands that create, list and
// show an agent's prompt versions: its system prompt, user message and tool
// descriptions, stored in Prefactor.
func newAgentPromptVersionsCommand(app *App) *cobra.Command {
	promptVersions := &cobra.Command{
		Use:   "agent-prompt-versions",
		Short: "Create and view an agent's prompt versions",
	}

	list := &cobra.Command{
		Use:   "list",
		Short: "List an agent's prompt versions",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			q, err := parseListFlags(cmd)
			if err != nil {
				return err
			}
			params := &api.QueryAgentPromptVersionListParams{
				AgentId:            stringFlag(cmd, "agent-id"),
				PaginationOffset:   q.Offset,
				PaginationPageSize: q.PageSize,
			}
			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				return c.QueryAgentPromptVersionList(ctx, params, sortingQuery(q.Sorting))
			})
		},
	}
	list.Flags().String("agent-id", "", "Agent ID")
	addListFlags(list, "id", "version_number")
	_ = list.MarkFlagRequired("agent-id")
	promptVersions.AddCommand(list)

	promptVersions.AddCommand(&cobra.Command{
		Use:   "retrieve <id>",
		Short: "Retrieve a prompt version, including its content",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				return c.QueryAgentPromptVersionGetDetails(ctx, args[0], &api.QueryAgentPromptVersionGetDetailsParams{})
			})
		},
	})

	create := &cobra.Command{
		Use:   "create",
		Short: "Create a prompt version; with --environment-id, that environment uses it",
		Long: "Create a prompt version of the agent's system prompt, user message and tool descriptions.\n\n" +
			"--content is a JSON object, or @file:\n" +
			`  {"system_prompt": "You are ...", "user_message": "...",` + "\n" +
			`   "tools": [{"name": "lookup", "description": "...",` + "\n" +
			`              "parameters": [{"name": "order_id", "description": "..."}]}]}` + "\n\n" +
			"At least one of system_prompt, user_message or tools is required. With --environment-id,\n" +
			"the prompt version becomes the one the agent's deployment in that environment uses.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			body := map[string]any{
				"agent_id":        stringFlag(cmd, "agent-id"),
				"idempotency_key": newIdempotencyKey(),
			}
			optionalString(cmd, body, "environment-id", "environment_id")
			if err := fieldsBody(cmd, body, "content"); err != nil {
				return err
			}

			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				reader, err := jsonBody(body)
				if err != nil {
					return nil, err
				}
				return c.ActionAgentPromptVersionCreateWithBody(ctx, "application/json", reader)
			})
		},
	}
	create.Flags().String("agent-id", "", "Agent ID")
	create.Flags().String("environment-id", "", "Environment that should use the prompt version (omit to store it only)")
	addJSONFlag(create, "content", `System prompt, user message and tools: {"system_prompt": ..., "user_message": ..., "tools": [...]} or @file`, "object")
	_ = create.MarkFlagRequired("agent-id")
	_ = create.MarkFlagRequired("content")
	promptVersions.AddCommand(create)

	return promptVersions
}
