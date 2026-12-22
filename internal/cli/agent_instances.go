package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/prefactordev/cli/internal/api"
	"github.com/prefactordev/cli/internal/output"
)

var (
	agentInstanceStatuses = []string{"preparing", "pending", "active", "complete", "failed", "cancelled", "terminated"}
	alertSeverities       = []string{"critical", "error", "warning", "info"}
	// registerExecutionModes are the agent version execution modes a
	// registration can ask for: prompt_managed when the code uses the prompt
	// version Prefactor returns, remote when its prompt is in its own code.
	registerExecutionModes = []string{"prompt_managed", "remote"}
)

// parseStatuses splits --statuses and checks each one is a known status.
func parseStatuses(value string) ([]string, error) {
	ids, err := parseIDList(value, "--statuses")
	if err != nil {
		return nil, err
	}

	for _, status := range ids {
		if !slices.Contains(agentInstanceStatuses, status) {
			return nil, fmt.Errorf("--statuses has an unknown status '%s'. Allowed: %s.", status, strings.Join(agentInstanceStatuses, ", "))
		}
	}

	return ids, nil
}

// parseAlertSeverities splits --alert-severities and checks each one is a
// known severity.
func parseAlertSeverities(value string) ([]string, error) {
	severities, err := parseIDList(value, "--alert-severities")
	if err != nil {
		return nil, err
	}

	for _, severity := range severities {
		if !slices.Contains(alertSeverities, severity) {
			return nil, fmt.Errorf("--alert-severities has an unknown severity '%s'. Allowed: %s.", severity, strings.Join(alertSeverities, ", "))
		}
	}

	return severities, nil
}

// newIdempotencyKey returns a random UUID v4, like crypto.randomUUID in
// ensureIdempotencyKey from @prefactor/core.
func newIdempotencyKey() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// optionalJSONObject parses flag as a JSON object (or @file) into body[field]
// when the flag is non-empty.
func optionalJSONObject(cmd *cobra.Command, body map[string]any, flag, field string) error {
	value := stringFlag(cmd, flag)
	if value == "" {
		return nil
	}

	parsed, err := parseJSONOption(value, "--"+flag, "object")
	if err != nil {
		return err
	}
	body[field] = parsed
	return nil
}

// optionalString copies a non-empty string flag into body[field].
func optionalString(cmd *cobra.Command, body map[string]any, flag, field string) {
	if value := stringFlag(cmd, flag); value != "" {
		body[field] = value
	}
}

// extractAgentContextBody returns agent_context.body from an agent context
// response.
func extractAgentContextBody(raw []byte) (json.RawMessage, error) {
	var result map[string]json.RawMessage
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, errors.New("Response missing agent_context.")
	}

	agentContext := bytes.TrimSpace(result["agent_context"])
	if len(agentContext) == 0 || agentContext[0] != '{' {
		return nil, errors.New("Response missing agent_context.")
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(agentContext, &fields); err != nil {
		return nil, errors.New("Response missing agent_context.")
	}

	body, ok := fields["body"]
	if !ok {
		return nil, errors.New("Response missing agent_context.body.")
	}

	return body, nil
}

// instanceDetailFields are the query fields that retrieve and show share
// beyond the TypeScript CLI's.
var instanceDetailFields = []string{"include_judges", "time_range[start_at]", "time_range[finish_at]"}

// addInstanceDetailFlags registers the options for instanceDetailFields.
func addInstanceDetailFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("include-judges", false, "Include the judges that scored the instance")
	addTimeRangeFlags(cmd, "time-range", "the time range")
}

func newAgentInstancesCommand(app *App) *cobra.Command {
	agentInstances := &cobra.Command{Use: "agent-instances", Short: "Manage agent instances"}

	list := &cobra.Command{
		Use:   "list",
		Short: "List agent instances",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			agentID := stringFlag(cmd, "agent-id")
			var statuses []string
			if flagSet(cmd, "statuses") {
				var err error
				if statuses, err = parseStatuses(stringFlag(cmd, "statuses")); err != nil {
					return err
				}
			}
			var environmentIDs []string
			if flagSet(cmd, "environment-ids") {
				var err error
				if environmentIDs, err = parseIDList(stringFlag(cmd, "environment-ids"), "--environment-ids"); err != nil {
					return err
				}
			}
			var severities []string
			if flagSet(cmd, "alert-severities") {
				var err error
				if severities, err = parseAlertSeverities(stringFlag(cmd, "alert-severities")); err != nil {
					return err
				}
			}
			q, err := parseListFlags(cmd)
			if err != nil {
				return err
			}
			if flagSet(cmd, "pagination-page-with-id") {
				if flagSet(cmd, "pagination-offset") {
					return errors.New("Use only one of --pagination-offset or --pagination-page-with-id.")
				}
				// p2 rejects page_with_id without sorting, which the OpenAPI
				// document does not say.
				if !flagSet(cmd, "sort-field") {
					return errors.New("--pagination-page-with-id requires --sort-field.")
				}
			}
			params := &api.QueryAgentInstanceListParams{AgentId: agentID, PaginationOffset: q.Offset, PaginationPageSize: q.PageSize}
			filters := fieldsQuery(cmd, "agent_version_id", "agent_prompt_version_id", "active_during[start_at]", "active_during[finish_at]", "include_risk_score", "include_alert_count", "include_classifier_labels", "pagination[page_with_id]")

			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				return c.QueryAgentInstanceList(ctx, params, idListQuery("statuses", statuses), idListQuery("environment_ids", environmentIDs), idListQuery("alert_severities", severities), filters, sortingQuery(q.Sorting))
			})
		},
	}
	list.Flags().String("agent-id", "", "Agent ID")
	list.Flags().String("statuses", "", "Comma-separated statuses to include ("+strings.Join(agentInstanceStatuses, ", ")+")")
	list.Flags().String("agent-version-id", "", "Agent version ID")
	list.Flags().String("agent-prompt-version-id", "", "Only instances that used this prompt version")
	list.Flags().String("environment-ids", "", "Comma-separated environment IDs; only instances in one of them")
	list.Flags().String("alert-severities", "", "Comma-separated alert severities ("+strings.Join(alertSeverities, ", ")+"); only instances with a raised alert of one of them")
	addTimeRangeFlags(list, "active-during", "the range instances must be active in")
	list.Flags().Bool("include-risk-score", false, "Include risk score")
	list.Flags().Bool("include-alert-count", false, "Include raised alert count")
	list.Flags().Bool("include-classifier-labels", false, "Include labels from each instance's classifier answers")
	addListFlags(list, "id", "status", "last_activity_span_at")
	list.Flags().String("pagination-page-with-id", "", "Return the page that contains this agent instance ID (requires --sort-field)")
	_ = list.MarkFlagRequired("agent-id")
	agentInstances.AddCommand(list)

	retrieve := &cobra.Command{
		Use:   "retrieve <id>",
		Short: "Retrieve agent instance",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := fieldsQuery(cmd, append(instanceDetailFields, "include_counts", "include_costs", "include_risk_score", "include_alert_count")...)
			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				return c.QueryAgentInstanceGetDetailsById(ctx, args[0], &api.QueryAgentInstanceGetDetailsByIdParams{}, query)
			})
		},
	}
	retrieve.Flags().Bool("include-counts", false, "Include span counts")
	retrieve.Flags().Bool("include-costs", false, "Include cost breakdown")
	retrieve.Flags().Bool("include-risk-score", false, "Include risk score")
	retrieve.Flags().Bool("include-alert-count", false, "Include raised alert count")
	addInstanceDetailFlags(retrieve)
	agentInstances.AddCommand(retrieve)

	show := &cobra.Command{
		Use:   "show",
		Short: "Show agent instance by id or external identifier",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			agentInstanceID := stringFlag(cmd, "agent-instance-id")
			externalIdentifier := stringFlag(cmd, "external-identifier")
			if agentInstanceID == "" && externalIdentifier == "" {
				return errors.New("Specify --agent-instance-id or --external-identifier.")
			}

			params := &api.QueryAgentInstanceGetDetailsByLookupParams{}
			if agentInstanceID != "" {
				params.AgentInstanceId = &agentInstanceID
			}
			if externalIdentifier != "" {
				params.ExternalIdentifier = &externalIdentifier
			}
			yes := true
			if boolFlag(cmd, "include-counts") {
				params.IncludeCounts = &yes
			}
			if boolFlag(cmd, "include-costs") {
				params.IncludeCosts = &yes
			}
			if boolFlag(cmd, "include-risk-score") {
				params.IncludeRiskScore = &yes
			}
			if boolFlag(cmd, "include-alert-count") {
				params.IncludeAlertCount = &yes
			}

			query := fieldsQuery(cmd, instanceDetailFields...)
			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				return c.QueryAgentInstanceGetDetailsByLookup(ctx, params, query)
			})
		},
	}
	show.Flags().String("agent-instance-id", "", "Agent instance ID")
	show.Flags().String("external-identifier", "", "External identifier")
	show.Flags().Bool("include-counts", false, "Include span counts")
	show.Flags().Bool("include-costs", false, "Include cost breakdown")
	show.Flags().Bool("include-risk-score", false, "Include risk score")
	show.Flags().Bool("include-alert-count", false, "Include raised alert count")
	addInstanceDetailFlags(show)
	agentInstances.AddCommand(show)

	agentContext := &cobra.Command{
		Use:   "agent-context <id>",
		Short: "Export debugging context JSON for an agent instance",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			call := func(ctx context.Context, c *api.Client) (*http.Response, error) {
				return c.QueryAgentInstanceGetAgentContext(ctx, args[0], &api.QueryAgentInstanceGetAgentContextParams{}, fieldsQuery(cmd, "include_risk_level"))
			}

			outputPath := stringFlag(cmd, "output")
			if outputPath == "" {
				return app.runAPI(cmd, call)
			}

			raw, err := app.callAPI(cmd, call)
			if err != nil {
				return err
			}

			body, err := extractAgentContextBody(raw)
			if err != nil {
				return err
			}

			formatted, err := output.Format(body)
			if err != nil {
				return err
			}
			if err := os.WriteFile(outputPath, append(formatted, '\n'), 0o644); err != nil {
				return err
			}
			if app.jsonOutput() {
				return app.printJSONValue(cmd, map[string]string{"output": outputPath})
			}
			return nil
		},
	}
	agentContext.Flags().String("output", "", "Write context JSON body to this file")
	agentContext.Flags().Bool("include-risk-level", false, "Include each span's risk level")
	agentInstances.AddCommand(agentContext)

	register := &cobra.Command{
		Use:   "register",
		Short: "Register agent instance",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validateSpanSchemaOptions(cmd); err != nil {
				return err
			}
			id := stringFlag(cmd, "id")
			if err := validateOptionalPfid(id, "--id"); err != nil {
				return err
			}

			agentVersion := map[string]any{
				"external_identifier": stringFlag(cmd, "agent-version-external-identifier"),
				"name":                stringFlag(cmd, "agent-version-name"),
			}
			optionalString(cmd, agentVersion, "agent-version-description", "description")
			optionalString(cmd, agentVersion, "agent-version-execution-mode", "execution_mode")
			if err := fieldBody(cmd, agentVersion, "agent-version-runtime-environment", "runtime_environment"); err != nil {
				return err
			}

			schemaVersion := map[string]any{
				"external_identifier": stringFlag(cmd, "agent-schema-version-external-identifier"),
			}
			if err := optionalJSONObject(cmd, schemaVersion, "span-schemas", "span_schemas"); err != nil {
				return err
			}
			if value := stringFlag(cmd, "span-type-schemas"); value != "" {
				parsed, err := parseJSONOption(value, "--span-type-schemas", "array")
				if err != nil {
					return err
				}
				schemaVersion["span_type_schemas"] = parsed
			}
			if err := optionalJSONObject(cmd, schemaVersion, "span-result-schemas", "span_result_schemas"); err != nil {
				return err
			}
			schemas, err := payloadSchemaOptions(cmd)
			if err != nil {
				return err
			}
			for field, schema := range schemas {
				schemaVersion[field] = schema
			}
			if err := fieldsBody(cmd, schemaVersion, "alert_schemas", "quality_schemas"); err != nil {
				return err
			}

			body := map[string]any{
				"agent_id":             stringFlag(cmd, "agent-id"),
				"agent_version":        agentVersion,
				"agent_schema_version": schemaVersion,
			}
			optionalString(cmd, body, "environment-id", "environment_id")
			optionalString(cmd, body, "purpose", "purpose")
			if err := optionalJSONObject(cmd, body, "params-payload", "params_payload"); err != nil {
				return err
			}
			if err := optionalJSONObject(cmd, body, "metadata", "metadata"); err != nil {
				return err
			}
			if id != "" {
				body["id"] = id
			}
			optionalString(cmd, body, "external-identifier", "external_identifier")
			if boolFlag(cmd, "update-current-version") {
				body["update_current_version"] = true
			}
			body["idempotency_key"] = newIdempotencyKey()

			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				reader, err := jsonBody(body)
				if err != nil {
					return nil, err
				}
				return c.ActionAgentInstanceRegisterWithBody(ctx, "application/json", reader)
			})
		},
	}
	register.Flags().String("agent-id", "", "Agent ID")
	register.Flags().String("agent-version-external-identifier", "", "Agent version external identifier")
	register.Flags().String("agent-version-name", "", "Agent version name")
	register.Flags().String("agent-version-description", "", "Agent version description")
	addChoiceFlag(register, "agent-version-execution-mode", "How this agent version runs: prompt_managed when the code uses the prompt version Prefactor returns, remote when its prompt is in its own code (default remote)", registerExecutionModes...)
	register.Flags().String("agent-schema-version-external-identifier", "", "Agent schema version external identifier")
	register.Flags().String("span-schemas", "", "JSON object or @file")
	register.Flags().String("span-type-schemas", "", "JSON array or @file")
	register.Flags().String("span-result-schemas", "", "JSON object or @file")
	register.Flags().String("environment-id", "", "Environment ID")
	register.Flags().String("purpose", "", "Why the run happened")
	addPayloadSchemaFlags(register)
	register.Flags().String("params-payload", "", "Run input: JSON object or @file")
	register.Flags().String("metadata", "", "Run metadata: JSON object or @file")
	register.Flags().String("id", "", "Agent instance ID")
	register.Flags().Bool("update-current-version", false, "Update current version")
	register.Flags().String("external-identifier", "", "Agent instance external identifier")
	addJSONFlag(register, "agent-version-runtime-environment", "Agent version SDK, runtime and OS details: JSON object or @file", "object")
	addSchemaListFlags(register)
	_ = register.MarkFlagRequired("agent-id")
	_ = register.MarkFlagRequired("agent-version-external-identifier")
	_ = register.MarkFlagRequired("agent-version-name")
	_ = register.MarkFlagRequired("agent-schema-version-external-identifier")
	agentInstances.AddCommand(register)

	create := &cobra.Command{
		Use:   "create",
		Short: "Create agent instance from an existing agent version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validateOptionalPfid(stringFlag(cmd, "id"), "--id"); err != nil {
				return err
			}

			body := map[string]any{
				"agent_version_id": stringFlag(cmd, "agent-version-id"),
				"environment_id":   stringFlag(cmd, "environment-id"),
			}
			if err := fieldsBody(cmd, body, "external_identifier", "id", "params_payload", "purpose", "status"); err != nil {
				return err
			}
			if boolFlag(cmd, "no-update-current-version") {
				body["update_current_version"] = false
			}
			body["idempotency_key"] = newIdempotencyKey()

			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				reader, err := jsonBody(body)
				if err != nil {
					return nil, err
				}
				return c.ActionAgentInstanceCreateWithBody(ctx, "application/json", reader)
			})
		},
	}
	create.Flags().String("agent-version-id", "", "Agent version ID")
	create.Flags().String("environment-id", "", "Environment ID")
	create.Flags().String("external-identifier", "", "External identifier")
	create.Flags().String("id", "", "Agent instance ID")
	addJSONFlag(create, "params-payload", "Run input: JSON object or @file", "object")
	addChoiceFlag(create, "purpose", "Why the run happened", "live", "smoke_test", "eval")
	addChoiceFlag(create, "status", "Status at create; use preparing when the run input is not ready", "pending", "preparing")
	create.Flags().Bool("no-update-current-version", false, "Keep the deployment's current version")
	_ = create.MarkFlagRequired("agent-version-id")
	_ = create.MarkFlagRequired("environment-id")
	agentInstances.AddCommand(create)

	sendMessage := &cobra.Command{
		Use:   "send-message <id>",
		Short: "Send a user message to a hosted agent instance",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{
				"message":         stringFlag(cmd, "message"),
				"idempotency_key": newIdempotencyKey(),
			}
			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				reader, err := jsonBody(body)
				if err != nil {
					return nil, err
				}
				return c.ActionAgentInstanceSendMessageWithBody(ctx, args[0], "application/json", reader)
			})
		},
	}
	sendMessage.Flags().String("message", "", "User message")
	_ = sendMessage.MarkFlagRequired("message")
	agentInstances.AddCommand(sendMessage)

	start := &cobra.Command{
		Use:   "start <id>",
		Short: "Start agent instance",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{}
			optionalString(cmd, body, "timestamp", "timestamp")
			body["idempotency_key"] = newIdempotencyKey()

			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				reader, err := jsonBody(body)
				if err != nil {
					return nil, err
				}
				return c.ActionAgentInstanceStartWithBody(ctx, args[0], "application/json", reader)
			})
		},
	}
	start.Flags().String("timestamp", "", "Timestamp")
	agentInstances.AddCommand(start)

	finish := &cobra.Command{
		Use:   "finish <id>",
		Short: "Finish agent instance",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{}
			optionalString(cmd, body, "timestamp", "timestamp")
			optionalString(cmd, body, "status", "status")
			if err := optionalJSONObject(cmd, body, "result-payload", "result_payload"); err != nil {
				return err
			}
			body["idempotency_key"] = newIdempotencyKey()

			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				reader, err := jsonBody(body)
				if err != nil {
					return nil, err
				}
				return c.ActionAgentInstanceFinishWithBody(ctx, args[0], "application/json", reader)
			})
		},
	}
	finish.Flags().String("timestamp", "", "Timestamp")
	finish.Flags().String("status", "", "Status")
	finish.Flags().String("result-payload", "", "Run result: JSON object or @file. Recorded on complete or failed; ignored on cancelled")
	agentInstances.AddCommand(finish)

	prepare := &cobra.Command{
		Use:   "prepare <id>",
		Short: "Set the input of a preparing instance and move it to pending",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			paramsPayload, err := parseJSONOption(stringFlag(cmd, "params-payload"), "--params-payload", "object")
			if err != nil {
				return err
			}

			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				reader, err := jsonBody(map[string]any{"params_payload": paramsPayload})
				if err != nil {
					return nil, err
				}
				return c.ActionAgentInstancePrepareWithBody(ctx, args[0], "application/json", reader)
			})
		},
	}
	prepare.Flags().String("params-payload", "", "Run input: JSON object or @file")
	_ = prepare.MarkFlagRequired("params-payload")
	agentInstances.AddCommand(prepare)

	recordQuality := &cobra.Command{
		Use:   "record-quality <id>",
		Short: "Record a named quality payload on an instance",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var payload any
			if value := stringFlag(cmd, "payload"); value != "null" {
				parsed, err := parseJSONOption(value, "--payload", "object")
				if err != nil {
					return err
				}
				payload = parsed
			}

			body := map[string]any{
				"name":            stringFlag(cmd, "name"),
				"payload":         payload,
				"idempotency_key": newIdempotencyKey(),
			}

			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				reader, err := jsonBody(body)
				if err != nil {
					return nil, err
				}
				return c.ActionAgentInstanceRecordQualityWithBody(ctx, args[0], "application/json", reader)
			})
		},
	}
	recordQuality.Flags().String("name", "", "Quality schema name")
	recordQuality.Flags().String("payload", "", "Quality payload: JSON object or @file, or null to clear")
	_ = recordQuality.MarkFlagRequired("name")
	_ = recordQuality.MarkFlagRequired("payload")
	agentInstances.AddCommand(recordQuality)

	agentInstances.AddCommand(&cobra.Command{
		Use:   "discard-sensitive <id>",
		Short: "Permanently delete the stored sensitive values in an instance's input, result, and metadata",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				return c.ActionAgentInstanceDiscardSensitiveWithBody(ctx, args[0], "application/json", emptyObject())
			})
		},
	})

	terminate := &cobra.Command{
		Use:   "terminate <id>",
		Short: "Terminate agent instance",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{"reason": stringFlag(cmd, "reason")}
			optionalString(cmd, body, "timestamp", "timestamp")
			body["idempotency_key"] = newIdempotencyKey()

			return app.runAPI(cmd, func(ctx context.Context, c *api.Client) (*http.Response, error) {
				reader, err := jsonBody(body)
				if err != nil {
					return nil, err
				}
				return c.ActionAgentInstanceTerminateWithBody(ctx, args[0], "application/json", reader)
			})
		},
	}
	terminate.Flags().String("reason", "", "Termination reason")
	terminate.Flags().String("timestamp", "", "Timestamp")
	_ = terminate.MarkFlagRequired("reason")
	agentInstances.AddCommand(terminate)

	return agentInstances
}
