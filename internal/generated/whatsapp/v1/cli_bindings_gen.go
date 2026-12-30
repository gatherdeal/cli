// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:79ca4efb3006fcc2997eab874b5174ce62cbd99f2c55f15e7c869718f13399ed.
package whatsappv1

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
)

// CLIArgument describes a positional path value or a query flag. WireName
// locates its schema in the public contract.
type CLIArgument struct {
	Name     string
	WireName string
	In       string
	Required bool
}

// CLIBinding binds an ordinary command to the published Go client. The CLI can
// override presentation by PublicID and work with the concrete input returned
// by Bind, which also accepts the JSON document supplied through --input.
// Invoke returns the original success bytes, or a nil slice for no content.
// Errors retain the generated client's types. A keyed invocation requires the
// caller's persisted key.
type CLIBinding struct {
	PublicID    string
	Command     string
	Summary     string
	Arguments   []CLIArgument
	HasBody     bool
	Keyed       bool
	Idempotency string
	Bind        func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error)
	Invoke      func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error)

	// FilterFields maps wire field names to explicit allowed operators in declaration order.
	// It is nil when the operation has no explicit allowlist.
	// A missing field has no explicit operator restriction.
	FilterFields map[string][]string

	// Batch is set on an atomic batch write; nil otherwise.
	Batch *CLIBatch
}

// CLIBatch describes an atomic batch write (body {"items":[...]}): the CLI
// chunks its input by MaxItems, binds and invokes each chunk as its own
// request (key "<key>.<n>"), and maps item problems back to global indices.
// ItemErrors are the codes a BATCH_REJECTED lists by item index.
type CLIBatch struct {
	Verb       string
	MaxItems   int
	ItemErrors []string
}

// CLIBindings returns a fresh descriptor for each published operation.
func CLIBindings() []CLIBinding {
	return []CLIBinding{
		{
			PublicID:    "whatsapp.agents.create",
			Command:     "whatsapp agents create",
			Summary:     "Create Agent",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateAgentInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateAgentInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.agents.create: expected *CreateAgentInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("whatsapp.agents.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output CreateAgentOutput
				err := client.callCreateAgent(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.agents.delete",
			Command:     "whatsapp agents delete",
			Summary:     "Delete Agent",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "agent-id", WireName: "agent_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(DeleteAgentInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.agents.delete: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"agent-id": {value: &input.AgentID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*DeleteAgentInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.agents.delete: expected *DeleteAgentInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.agents.delete: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output DeleteAgentOutput
				err := client.callDeleteAgent(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.agents.get",
			Command:     "whatsapp agents get",
			Summary:     "Fetch Agent",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "agent-id", WireName: "agent_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchAgentInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.agents.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"agent-id": {value: &input.AgentID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchAgentInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.agents.get: expected *FetchAgentInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.agents.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchAgentOutput
				err := client.callFetchAgent(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.agents.list",
			Command:     "whatsapp agents list",
			Summary:     "Fetch Agents",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "outlet-id", WireName: "outlet_id", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "q", WireName: "q", In: "query", Required: false},
				{Name: "filter", WireName: "filter", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchAgentsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.agents.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"outlet-id": {value: &input.OutletID, required: false},
					"page":      {value: &input.Page, required: false},
					"limit":     {value: &input.PageSize, required: false},
					"after":     {value: &input.After, required: false},
					"before":    {value: &input.Before, required: false},
					"total":     {value: &input.Total, required: false},
					"sort":      {value: &input.SortBy, required: false},
					"q":         {value: &input.SearchTerm, required: false},
					"filter":    {value: &input.Filter, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchAgentsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.agents.list: expected *FetchAgentsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.agents.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchAgentsOutput
				err := client.callFetchAgents(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.agents.pairing.get",
			Command:     "whatsapp agents pairing get",
			Summary:     "Fetch Agent Pairing",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "agent-id", WireName: "agent_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchAgentPairingInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.agents.pairing.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"agent-id": {value: &input.AgentID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchAgentPairingInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.agents.pairing.get: expected *FetchAgentPairingInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.agents.pairing.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchAgentPairingOutput
				err := client.callFetchAgentPairing(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.agents.update",
			Command:     "whatsapp agents update",
			Summary:     "Update Agent",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "agent-id", WireName: "agent_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UpdateAgentInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"agent-id": {value: &input.AgentID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*UpdateAgentInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.agents.update: expected *UpdateAgentInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.agents.update: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output UpdateAgentOutput
				err := client.callUpdateAgent(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcast_suppressions.batch_create",
			Command:     "whatsapp broadcast-suppressions batch-create",
			Summary:     "Batch Create Broadcast Suppressions",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(BatchInputBatchCreateBroadcastSuppressionItem)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*BatchInputBatchCreateBroadcastSuppressionItem)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcast_suppressions.batch_create: expected *BatchInputBatchCreateBroadcastSuppressionItem input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("whatsapp.broadcast_suppressions.batch_create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output BatchOutputBatchCreateBroadcastSuppressionResult
				err := client.callBatchCreateBroadcastSuppressions(ctx, request, &output, &raw, opts)
				return raw, err
			},
			Batch: &CLIBatch{
				Verb:       "create",
				MaxItems:   100,
				ItemErrors: []string{"FORBIDDEN", "VALIDATION_FAILED"},
			},
		},
		{
			PublicID:    "whatsapp.broadcast_suppressions.create",
			Command:     "whatsapp broadcast-suppressions create",
			Summary:     "Create Broadcast Suppression",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateBroadcastSuppressionInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateBroadcastSuppressionInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcast_suppressions.create: expected *CreateBroadcastSuppressionInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("whatsapp.broadcast_suppressions.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateBroadcastSuppression(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcast_suppressions.delete",
			Command:     "whatsapp broadcast-suppressions delete",
			Summary:     "Delete Broadcast Suppression",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "suppression-id", WireName: "suppression_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(DeleteBroadcastSuppressionInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.broadcast_suppressions.delete: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"suppression-id": {value: &input.SuppressionID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*DeleteBroadcastSuppressionInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcast_suppressions.delete: expected *DeleteBroadcastSuppressionInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.broadcast_suppressions.delete: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callDeleteBroadcastSuppression(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcast_suppressions.list",
			Command:     "whatsapp broadcast-suppressions list",
			Summary:     "Fetch Broadcast Suppressions",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "to", WireName: "to", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchBroadcastSuppressionsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.broadcast_suppressions.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":   {value: &input.Page, required: false},
					"limit":  {value: &input.PageSize, required: false},
					"after":  {value: &input.After, required: false},
					"before": {value: &input.Before, required: false},
					"total":  {value: &input.Total, required: false},
					"sort":   {value: &input.SortBy, required: false},
					"to":     {value: &input.To, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchBroadcastSuppressionsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcast_suppressions.list: expected *FetchBroadcastSuppressionsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.broadcast_suppressions.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchBroadcastSuppressionsOutput
				err := client.callFetchBroadcastSuppressions(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcasts.cancel",
			Command:     "whatsapp broadcasts cancel",
			Summary:     "Cancel Broadcast",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "broadcast-id", WireName: "broadcast_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CancelBroadcastInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.broadcasts.cancel: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"broadcast-id": {value: &input.BroadcastID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CancelBroadcastInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcasts.cancel: expected *CancelBroadcastInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.broadcasts.cancel: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output BroadcastOutput
				err := client.callCancelBroadcast(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcasts.create",
			Command:     "whatsapp broadcasts create",
			Summary:     "Create Broadcast",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateBroadcastInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateBroadcastInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcasts.create: expected *CreateBroadcastInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("whatsapp.broadcasts.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output BroadcastOutput
				err := client.callCreateBroadcast(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcasts.get",
			Command:     "whatsapp broadcasts get",
			Summary:     "Broadcast Path",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "broadcast-id", WireName: "broadcast_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(BroadcastPathInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.broadcasts.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"broadcast-id": {value: &input.BroadcastID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*BroadcastPathInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcasts.get: expected *BroadcastPathInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.broadcasts.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output BroadcastOutput
				err := client.callBroadcastPath(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcasts.list",
			Command:     "whatsapp broadcasts list",
			Summary:     "Fetch Broadcasts",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "status", WireName: "status", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchBroadcastsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.broadcasts.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":   {value: &input.Page, required: false},
					"limit":  {value: &input.PageSize, required: false},
					"after":  {value: &input.After, required: false},
					"before": {value: &input.Before, required: false},
					"total":  {value: &input.Total, required: false},
					"sort":   {value: &input.SortBy, required: false},
					"status": {value: &input.Status, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchBroadcastsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcasts.list: expected *FetchBroadcastsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.broadcasts.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchBroadcastsOutput
				err := client.callFetchBroadcasts(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcasts.pause",
			Command:     "whatsapp broadcasts pause",
			Summary:     "Pause Broadcast",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "broadcast-id", WireName: "broadcast_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PauseBroadcastInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.broadcasts.pause: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"broadcast-id": {value: &input.BroadcastID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PauseBroadcastInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcasts.pause: expected *PauseBroadcastInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.broadcasts.pause: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output BroadcastOutput
				err := client.callPauseBroadcast(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcasts.recipients.add",
			Command:     "whatsapp broadcasts recipients add",
			Summary:     "Add Broadcast Recipients",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "broadcast-id", WireName: "broadcast_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(AddBroadcastRecipientsInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"broadcast-id": {value: &input.BroadcastID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*AddBroadcastRecipientsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcasts.recipients.add: expected *AddBroadcastRecipientsInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("whatsapp.broadcasts.recipients.add: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output AddBroadcastRecipientsOutput
				err := client.callAddBroadcastRecipients(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcasts.recipients.list",
			Command:     "whatsapp broadcasts recipients list",
			Summary:     "Fetch Broadcast Recipients",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "broadcast-id", WireName: "broadcast_id", In: "path", Required: true},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "status", WireName: "status", In: "query", Required: false},
				{Name: "agent-id", WireName: "agent_id", In: "query", Required: false},
				{Name: "to", WireName: "to", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchBroadcastRecipientsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.broadcasts.recipients.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"broadcast-id": {value: &input.BroadcastID, required: true},
					"page":         {value: &input.Page, required: false},
					"limit":        {value: &input.PageSize, required: false},
					"after":        {value: &input.After, required: false},
					"before":       {value: &input.Before, required: false},
					"total":        {value: &input.Total, required: false},
					"sort":         {value: &input.SortBy, required: false},
					"status":       {value: &input.Status, required: false},
					"agent-id":     {value: &input.AgentID, required: false},
					"to":           {value: &input.To, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchBroadcastRecipientsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcasts.recipients.list: expected *FetchBroadcastRecipientsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.broadcasts.recipients.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchBroadcastRecipientsOutput
				err := client.callFetchBroadcastRecipients(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcasts.recipients.remove",
			Command:     "whatsapp broadcasts recipients remove",
			Summary:     "Delete Broadcast Recipient",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "broadcast-id", WireName: "broadcast_id", In: "path", Required: true},
				{Name: "recipient-id", WireName: "recipient_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(DeleteBroadcastRecipientInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.broadcasts.recipients.remove: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"broadcast-id": {value: &input.BroadcastID, required: true},
					"recipient-id": {value: &input.RecipientID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*DeleteBroadcastRecipientInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcasts.recipients.remove: expected *DeleteBroadcastRecipientInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.broadcasts.recipients.remove: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callDeleteBroadcastRecipient(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcasts.resume",
			Command:     "whatsapp broadcasts resume",
			Summary:     "Resume Broadcast",
			HasBody:     false,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "broadcast-id", WireName: "broadcast_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ResumeBroadcastInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.broadcasts.resume: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"broadcast-id": {value: &input.BroadcastID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ResumeBroadcastInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcasts.resume: expected *ResumeBroadcastInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("whatsapp.broadcasts.resume: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output BroadcastOutput
				err := client.callResumeBroadcast(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcasts.start",
			Command:     "whatsapp broadcasts start",
			Summary:     "Start Broadcast",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "broadcast-id", WireName: "broadcast_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(StartBroadcastInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.broadcasts.start: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"broadcast-id": {value: &input.BroadcastID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*StartBroadcastInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcasts.start: expected *StartBroadcastInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.broadcasts.start: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output BroadcastOutput
				err := client.callStartBroadcast(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.broadcasts.update",
			Command:     "whatsapp broadcasts update",
			Summary:     "Update Broadcast",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "broadcast-id", WireName: "broadcast_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UpdateBroadcastInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"broadcast-id": {value: &input.BroadcastID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*UpdateBroadcastInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.broadcasts.update: expected *UpdateBroadcastInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.broadcasts.update: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output BroadcastOutput
				err := client.callUpdateBroadcast(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.chat_messages.fetch_media",
			Command:     "whatsapp chat-messages fetch-media",
			Summary:     "Fetch Chat Message Media",
			HasBody:     false,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "message-id", WireName: "message_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchChatMessageMediaInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.chat_messages.fetch_media: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"message-id": {value: &input.MessageID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchChatMessageMediaInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.chat_messages.fetch_media: expected *FetchChatMessageMediaInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("whatsapp.chat_messages.fetch_media: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output FetchChatMessageMediaOutput
				err := client.callFetchChatMessageMedia(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.chat_messages.get",
			Command:     "whatsapp chat-messages get",
			Summary:     "Fetch Chat Message",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchChatMessageInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.chat_messages.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchChatMessageInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.chat_messages.get: expected *FetchChatMessageInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.chat_messages.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchChatMessageOutput
				err := client.callFetchChatMessage(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.chat_messages.list",
			Command:     "whatsapp chat-messages list",
			Summary:     "Poll Chat Messages",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "agent-id", WireName: "agent_id", In: "query", Required: true},
				{Name: "after-rev", WireName: "after_rev", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PollChatMessagesInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.chat_messages.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"agent-id":  {value: &input.AgentID, required: true},
					"after-rev": {value: &input.AfterRev, required: false},
					"limit":     {value: &input.Limit, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PollChatMessagesInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.chat_messages.list: expected *PollChatMessagesInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.chat_messages.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output PollChatMessagesOutput
				err := client.callPollChatMessages(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.chats.get",
			Command:     "whatsapp chats get",
			Summary:     "Chat Path",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "chat-id", WireName: "chat_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ChatPathInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.chats.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"chat-id": {value: &input.ChatID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ChatPathInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.chats.get: expected *ChatPathInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.chats.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchChatOutput
				err := client.callChatPath(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.chats.list",
			Command:     "whatsapp chats list",
			Summary:     "Fetch Chats",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "agent-id", WireName: "agent_id", In: "query", Required: true},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchChatsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.chats.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"agent-id": {value: &input.AgentID, required: true},
					"page":     {value: &input.Page, required: false},
					"limit":    {value: &input.PageSize, required: false},
					"after":    {value: &input.After, required: false},
					"before":   {value: &input.Before, required: false},
					"total":    {value: &input.Total, required: false},
					"sort":     {value: &input.SortBy, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchChatsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.chats.list: expected *FetchChatsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.chats.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchChatsOutput
				err := client.callFetchChats(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.chats.members.list",
			Command:     "whatsapp chats members list",
			Summary:     "Fetch Chat Members",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "chat-id", WireName: "chat_id", In: "path", Required: true},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchChatMembersInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.chats.members.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"chat-id": {value: &input.ChatID, required: true},
					"page":    {value: &input.Page, required: false},
					"limit":   {value: &input.PageSize, required: false},
					"after":   {value: &input.After, required: false},
					"before":  {value: &input.Before, required: false},
					"total":   {value: &input.Total, required: false},
					"sort":    {value: &input.SortBy, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchChatMembersInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.chats.members.list: expected *FetchChatMembersInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.chats.members.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchChatMembersOutput
				err := client.callFetchChatMembers(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.chats.messages.list",
			Command:     "whatsapp chats messages list",
			Summary:     "Fetch Chat Messages",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "chat-id", WireName: "chat_id", In: "path", Required: true},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchChatMessagesInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.chats.messages.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"chat-id": {value: &input.ChatID, required: true},
					"page":    {value: &input.Page, required: false},
					"limit":   {value: &input.PageSize, required: false},
					"after":   {value: &input.After, required: false},
					"before":  {value: &input.Before, required: false},
					"total":   {value: &input.Total, required: false},
					"sort":    {value: &input.SortBy, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchChatMessagesInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.chats.messages.list: expected *FetchChatMessagesInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.chats.messages.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchChatMessagesOutput
				err := client.callFetchChatMessages(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.group_requests.create",
			Command:     "whatsapp group-requests create",
			Summary:     "Create Group Request",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateGroupRequestInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateGroupRequestInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.group_requests.create: expected *CreateGroupRequestInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("whatsapp.group_requests.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output CreateGroupRequestOutput
				err := client.callCreateGroupRequest(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.group_requests.get",
			Command:     "whatsapp group-requests get",
			Summary:     "Get Group Request",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "group-request-id", WireName: "group_request_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetGroupRequestInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.group_requests.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"group-request-id": {value: &input.GroupRequestID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetGroupRequestInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.group_requests.get: expected *GetGroupRequestInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.group_requests.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetGroupRequestOutput
				err := client.callGetGroupRequest(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.group_requests.preview_create",
			Command:     "whatsapp group-requests preview-create",
			Summary:     "Preview Create Group Request",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "safe",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PreviewCreateGroupRequestInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PreviewCreateGroupRequestInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.group_requests.preview_create: expected *PreviewCreateGroupRequestInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.group_requests.preview_create: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output PreviewCreateGroupRequestOutput
				err := client.callPreviewCreateGroupRequest(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.message_templates.create",
			Command:     "whatsapp message-templates create",
			Summary:     "Create Message Template",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateMessageTemplateInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateMessageTemplateInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.message_templates.create: expected *CreateMessageTemplateInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("whatsapp.message_templates.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output MessageTemplateOutput
				err := client.callCreateMessageTemplate(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.message_templates.delete",
			Command:     "whatsapp message-templates delete",
			Summary:     "Delete Message Template",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "template-id", WireName: "template_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(DeleteMessageTemplateInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.message_templates.delete: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"template-id": {value: &input.TemplateID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*DeleteMessageTemplateInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.message_templates.delete: expected *DeleteMessageTemplateInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.message_templates.delete: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callDeleteMessageTemplate(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.message_templates.get",
			Command:     "whatsapp message-templates get",
			Summary:     "Fetch Message Template",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "template-id", WireName: "template_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchMessageTemplateInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.message_templates.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"template-id": {value: &input.TemplateID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchMessageTemplateInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.message_templates.get: expected *FetchMessageTemplateInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.message_templates.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output MessageTemplateOutput
				err := client.callFetchMessageTemplate(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.message_templates.list",
			Command:     "whatsapp message-templates list",
			Summary:     "Fetch Message Templates",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "name", WireName: "name", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchMessageTemplatesInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.message_templates.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":   {value: &input.Page, required: false},
					"limit":  {value: &input.PageSize, required: false},
					"after":  {value: &input.After, required: false},
					"before": {value: &input.Before, required: false},
					"total":  {value: &input.Total, required: false},
					"sort":   {value: &input.SortBy, required: false},
					"name":   {value: &input.Name, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchMessageTemplatesInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.message_templates.list: expected *FetchMessageTemplatesInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.message_templates.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchMessageTemplatesOutput
				err := client.callFetchMessageTemplates(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.message_templates.preview",
			Command:     "whatsapp message-templates preview",
			Summary:     "Preview Message Template",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "template-id", WireName: "template_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PreviewMessageTemplateInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"template-id": {value: &input.TemplateID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PreviewMessageTemplateInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.message_templates.preview: expected *PreviewMessageTemplateInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.message_templates.preview: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output PreviewMessageTemplateOutput
				err := client.callPreviewMessageTemplate(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.message_templates.replace",
			Command:     "whatsapp message-templates replace",
			Summary:     "Replace Message Template",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "template-id", WireName: "template_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ReplaceMessageTemplateInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"template-id": {value: &input.TemplateID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ReplaceMessageTemplateInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.message_templates.replace: expected *ReplaceMessageTemplateInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.message_templates.replace: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output MessageTemplateOutput
				err := client.callReplaceMessageTemplate(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.messages.create",
			Command:     "whatsapp messages create",
			Summary:     "Create Message",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateMessageInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateMessageInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.messages.create: expected *CreateMessageInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("whatsapp.messages.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output CreateMessageOutput
				err := client.callCreateMessage(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.messages.get",
			Command:     "whatsapp messages get",
			Summary:     "Fetch Message",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "message-id", WireName: "message_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchMessageInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.messages.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"message-id": {value: &input.MessageID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchMessageInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.messages.get: expected *FetchMessageInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.messages.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchMessageOutput
				err := client.callFetchMessage(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.messages.list",
			Command:     "whatsapp messages list",
			Summary:     "Fetch Messages",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "outlet-id", WireName: "outlet_id", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "agent-id", WireName: "agent_id", In: "query", Required: false},
				{Name: "status", WireName: "status", In: "query", Required: false},
				{Name: "to", WireName: "to", In: "query", Required: false},
				{Name: "from", WireName: "from", In: "query", Required: false},
				{Name: "create-at[gte]", WireName: "create_at[gte]", In: "query", Required: false},
				{Name: "create-at[lte]", WireName: "create_at[lte]", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchMessagesInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.messages.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"outlet-id":      {value: &input.OutletID, required: false},
					"page":           {value: &input.Page, required: false},
					"limit":          {value: &input.PageSize, required: false},
					"after":          {value: &input.After, required: false},
					"before":         {value: &input.Before, required: false},
					"total":          {value: &input.Total, required: false},
					"sort":           {value: &input.SortBy, required: false},
					"agent-id":       {value: &input.AgentID, required: false},
					"status":         {value: &input.Status, required: false},
					"to":             {value: &input.To, required: false},
					"from":           {value: &input.From, required: false},
					"create-at[gte]": {value: &input.CreateAtGTE, required: false},
					"create-at[lte]": {value: &input.CreateAtLTE, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchMessagesInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.messages.list: expected *FetchMessagesInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.messages.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchMessagesOutput
				err := client.callFetchMessages(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.messages.preview_sender",
			Command:     "whatsapp messages preview-sender",
			Summary:     "Preview Sender",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "agent-id", WireName: "agent_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PreviewSenderInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("whatsapp.messages.preview_sender: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"agent-id": {value: &input.AgentID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PreviewSenderInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.messages.preview_sender: expected *PreviewSenderInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("whatsapp.messages.preview_sender: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output PreviewSenderOutput
				err := client.callPreviewSender(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "whatsapp.messages.send_text",
			Command:     "whatsapp messages send-text",
			Summary:     "Send Agent Text",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "agent-id", WireName: "agent_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(SendAgentTextInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"agent-id": {value: &input.AgentID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*SendAgentTextInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("whatsapp.messages.send_text: expected *SendAgentTextInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("whatsapp.messages.send_text: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callSendAgentText(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
	}
}

type cliArgumentTarget struct {
	value    any
	required bool
}

func bindCLIArguments(arguments map[string]jsontext.Value, targets map[string]cliArgumentTarget) error {
	for name, raw := range arguments {
		target, ok := targets[name]
		if !ok {
			return fmt.Errorf("unknown argument %q", name)
		}
		if target.required && bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return fmt.Errorf("argument %q cannot be null", name)
		}
		if err := jsonv2.Unmarshal(raw, target.value, jsonv2.RejectUnknownMembers(true)); err != nil {
			return fmt.Errorf("argument %q: %w", name, err)
		}
	}
	for name, target := range targets {
		if _, ok := arguments[name]; target.required && !ok {
			return fmt.Errorf("argument %q is required", name)
		}
	}
	return nil
}

func bindCLIBody[T any](body jsontext.Value, input **T) error {
	if err := jsonv2.Unmarshal(body, input, jsonv2.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("JSON body: %w", err)
	}
	if *input == nil {
		return fmt.Errorf("JSON body cannot be null")
	}
	return nil
}

func validCLIKey(key string) bool {
	if len(key) < 1 || len(key) > 128 {
		return false
	}
	for i := range len(key) {
		if key[i] < '!' || key[i] > '~' {
			return false
		}
	}
	return true
}
