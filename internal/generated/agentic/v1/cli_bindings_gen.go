// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:c77ef93c75a022673f7703451051434e9d0f57ad2427c289699882b4b5afdae0.
package agenticv1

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
			PublicID:    "agentic.agent_activity_metrics.get",
			Command:     "agentic agent-activity-metrics get",
			Summary:     "Get Agent Activity Metrics",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "from", WireName: "from", In: "query", Required: true},
				{Name: "to", WireName: "to", In: "query", Required: true},
				{Name: "time-zone", WireName: "time_zone", In: "query", Required: false},
				{Name: "staff-ids", WireName: "staff_ids", In: "query", Required: false},
				{Name: "outlet-ids", WireName: "outlet_ids", In: "query", Required: false},
				{Name: "binding-id", WireName: "binding_id", In: "query", Required: false},
				{Name: "group-by", WireName: "group_by", In: "query", Required: false},
				{Name: "top", WireName: "top", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetAgentActivityMetricsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_activity_metrics.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"from":       {value: &input.From, required: true},
					"to":         {value: &input.To, required: true},
					"time-zone":  {value: &input.TimeZone, required: false},
					"staff-ids":  {value: &input.StaffIDs, required: false},
					"outlet-ids": {value: &input.OutletIDs, required: false},
					"binding-id": {value: &input.BindingID, required: false},
					"group-by":   {value: &input.GroupBy, required: false},
					"top":        {value: &input.Top, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetAgentActivityMetricsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_activity_metrics.get: expected *GetAgentActivityMetricsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_activity_metrics.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetAgentActivityMetricsOutput
				err := client.callGetAgentActivityMetrics(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_activity_metrics.turns.list",
			Command:     "agentic agent-activity-metrics turns list",
			Summary:     "List Agent Activity Metric Turns",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "from", WireName: "from", In: "query", Required: true},
				{Name: "to", WireName: "to", In: "query", Required: true},
				{Name: "time-zone", WireName: "time_zone", In: "query", Required: false},
				{Name: "staff-ids", WireName: "staff_ids", In: "query", Required: false},
				{Name: "outlet-ids", WireName: "outlet_ids", In: "query", Required: false},
				{Name: "binding-id", WireName: "binding_id", In: "query", Required: false},
				{Name: "group-by", WireName: "group_by", In: "query", Required: false},
				{Name: "top", WireName: "top", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "date", WireName: "date", In: "query", Required: false},
				{Name: "outcome", WireName: "outcome", In: "query", Required: false},
				{Name: "group-id", WireName: "group_id", In: "query", Required: false},
				{Name: "group-bucket", WireName: "group_bucket", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListAgentActivityMetricTurnsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_activity_metrics.turns.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"from":         {value: &input.From, required: true},
					"to":           {value: &input.To, required: true},
					"time-zone":    {value: &input.TimeZone, required: false},
					"staff-ids":    {value: &input.StaffIDs, required: false},
					"outlet-ids":   {value: &input.OutletIDs, required: false},
					"binding-id":   {value: &input.BindingID, required: false},
					"group-by":     {value: &input.GroupBy, required: false},
					"top":          {value: &input.Top, required: false},
					"page":         {value: &input.Page, required: false},
					"limit":        {value: &input.PageSize, required: false},
					"after":        {value: &input.After, required: false},
					"before":       {value: &input.Before, required: false},
					"total":        {value: &input.Total, required: false},
					"date":         {value: &input.Date, required: false},
					"outcome":      {value: &input.Outcome, required: false},
					"group-id":     {value: &input.GroupID, required: false},
					"group-bucket": {value: &input.GroupBucket, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListAgentActivityMetricTurnsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_activity_metrics.turns.list: expected *ListAgentActivityMetricTurnsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_activity_metrics.turns.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListAgentActivityMetricTurnsOutput
				err := client.callListAgentActivityMetricTurns(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_bindings.effective_config.get",
			Command:     "agentic agent-bindings effective-config get",
			Summary:     "Get Agent Binding Effective Config",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "config-ref", WireName: "config_ref", In: "query", Required: false},
				{Name: "changeset-id", WireName: "changeset_id", In: "query", Required: false},
				{Name: "changeset-revision", WireName: "changeset_revision", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetAgentBindingEffectiveConfigInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_bindings.effective_config.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":                 {value: &input.ID, required: true},
					"config-ref":         {value: &input.ConfigRef, required: false},
					"changeset-id":       {value: &input.ChangesetID, required: false},
					"changeset-revision": {value: &input.ChangesetRevision, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetAgentBindingEffectiveConfigInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_bindings.effective_config.get: expected *GetAgentBindingEffectiveConfigInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_bindings.effective_config.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetAgentBindingEffectiveConfigOutput
				err := client.callGetAgentBindingEffectiveConfig(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_bindings.list",
			Command:     "agentic agent-bindings list",
			Summary:     "List Agent Bindings",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "agent-key", WireName: "agent_key", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "filter", WireName: "filter", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListAgentBindingsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_bindings.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"agent-key": {value: &input.AgentKey, required: false},
					"page":      {value: &input.Page, required: false},
					"limit":     {value: &input.PageSize, required: false},
					"after":     {value: &input.After, required: false},
					"before":    {value: &input.Before, required: false},
					"total":     {value: &input.Total, required: false},
					"sort":      {value: &input.SortBy, required: false},
					"filter":    {value: &input.Filter, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListAgentBindingsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_bindings.list: expected *ListAgentBindingsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_bindings.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListAgentBindingsOutput
				err := client.callListAgentBindings(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.create",
			Command:     "agentic agent-changesets create",
			Summary:     "Create Published Changeset",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreatePublishedChangesetInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreatePublishedChangesetInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.create: expected *CreatePublishedChangesetInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("agentic.agent_changesets.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreatePublishedChangeset(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.discard",
			Command:     "agentic agent-changesets discard",
			Summary:     "Discard Published Changeset",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(DiscardPublishedChangesetInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*DiscardPublishedChangesetInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.discard: expected *DiscardPublishedChangesetInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_changesets.discard: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output AgentChangesetMutationOutput
				err := client.callDiscardPublishedChangeset(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.get",
			Command:     "agentic agent-changesets get",
			Summary:     "Get Published Changeset",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetPublishedChangesetInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_changesets.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetPublishedChangesetInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.get: expected *GetPublishedChangesetInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_changesets.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetPublishedChangesetOutput
				err := client.callGetPublishedChangeset(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.items.get",
			Command:     "agentic agent-changesets items get",
			Summary:     "Get Published Changeset Item",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "item-id", WireName: "item_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetPublishedChangesetItemInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_changesets.items.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":      {value: &input.ID, required: true},
					"item-id": {value: &input.ItemID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetPublishedChangesetItemInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.items.get: expected *GetPublishedChangesetItemInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_changesets.items.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetPublishedChangesetItemOutput
				err := client.callGetPublishedChangesetItem(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.items.list",
			Command:     "agentic agent-changesets items list",
			Summary:     "List Published Changeset Items",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListPublishedChangesetItemsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_changesets.items.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":     {value: &input.ID, required: true},
					"page":   {value: &input.Page, required: false},
					"limit":  {value: &input.PageSize, required: false},
					"after":  {value: &input.After, required: false},
					"before": {value: &input.Before, required: false},
					"total":  {value: &input.Total, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListPublishedChangesetItemsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.items.list: expected *ListPublishedChangesetItemsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_changesets.items.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListPublishedChangesetItemsOutput
				err := client.callListPublishedChangesetItems(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.list",
			Command:     "agentic agent-changesets list",
			Summary:     "List Published Changesets",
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
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListPublishedChangesetsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_changesets.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":   {value: &input.Page, required: false},
					"limit":  {value: &input.PageSize, required: false},
					"after":  {value: &input.After, required: false},
					"before": {value: &input.Before, required: false},
					"total":  {value: &input.Total, required: false},
					"sort":   {value: &input.SortBy, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListPublishedChangesetsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.list: expected *ListPublishedChangesetsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_changesets.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListPublishedChangesetsOutput
				err := client.callListPublishedChangesets(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.prepare",
			Command:     "agentic agent-changesets prepare",
			Summary:     "Prepare Published Changeset",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PreparePublishedChangesetInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PreparePublishedChangesetInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.prepare: expected *PreparePublishedChangesetInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_changesets.prepare: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output PrepareAgentChangesetOutput
				err := client.callPreparePublishedChangeset(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.publish",
			Command:     "agentic agent-changesets publish",
			Summary:     "Publish Public Changeset",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PublishPublicChangesetInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PublishPublicChangesetInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.publish: expected *PublishPublicChangesetInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("agentic.agent_changesets.publish: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output AgentChangesetMutationOutput
				err := client.callPublishPublicChangeset(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.put_instruction",
			Command:     "agentic agent-changesets put-instruction",
			Summary:     "Put Published Changeset Instruction",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PutPublishedChangesetInstructionInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PutPublishedChangesetInstructionInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.put_instruction: expected *PutPublishedChangesetInstructionInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_changesets.put_instruction: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output AgentChangesetLayerMutationOutput
				err := client.callPutPublishedChangesetInstruction(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.put_knowledge_entry",
			Command:     "agentic agent-changesets put-knowledge-entry",
			Summary:     "Put Published Changeset Knowledge",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PutPublishedChangesetKnowledgeInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PutPublishedChangesetKnowledgeInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.put_knowledge_entry: expected *PutPublishedChangesetKnowledgeInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_changesets.put_knowledge_entry: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output AgentChangesetMutationOutput
				err := client.callPutPublishedChangesetKnowledge(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.put_skill",
			Command:     "agentic agent-changesets put-skill",
			Summary:     "Put Published Changeset Skill",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PutPublishedChangesetSkillInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PutPublishedChangesetSkillInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.put_skill: expected *PutPublishedChangesetSkillInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_changesets.put_skill: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output AgentChangesetLayerMutationOutput
				err := client.callPutPublishedChangesetSkill(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.remove_item",
			Command:     "agentic agent-changesets remove-item",
			Summary:     "Remove Published Changeset Item",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "item-id", WireName: "item_id", In: "path", Required: true},
				{Name: "expected-revision", WireName: "expected_revision", In: "query", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(RemovePublishedChangesetItemInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_changesets.remove_item: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":                {value: &input.ID, required: true},
					"item-id":           {value: &input.ItemID, required: true},
					"expected-revision": {value: &input.ExpectedRevision, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*RemovePublishedChangesetItemInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.remove_item: expected *RemovePublishedChangesetItemInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_changesets.remove_item: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callRemovePublishedChangesetItem(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.resume_publish",
			Command:     "agentic agent-changesets resume-publish",
			Summary:     "Resume Public Changeset",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ResumePublicChangesetInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ResumePublicChangesetInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.resume_publish: expected *ResumePublicChangesetInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("agentic.agent_changesets.resume_publish: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output AgentChangesetMutationOutput
				err := client.callResumePublicChangeset(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_changesets.rollback",
			Command:     "agentic agent-changesets rollback",
			Summary:     "Rollback Public Changeset",
			HasBody:     false,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(RollbackPublicChangesetInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_changesets.rollback: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*RollbackPublicChangesetInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_changesets.rollback: expected *RollbackPublicChangesetInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("agentic.agent_changesets.rollback: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output RollbackAgentChangesetOutput
				err := client.callRollbackPublicChangeset(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_executions.get",
			Command:     "agentic agent-executions get",
			Summary:     "Fetch Agent Execution",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "include", WireName: "include", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchAgentExecutionInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_executions.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":      {value: &input.ID, required: true},
					"include": {value: &input.Include, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchAgentExecutionInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_executions.get: expected *FetchAgentExecutionInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_executions.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output AgentExecutionOutput
				err := client.callFetchAgentExecution(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_executions.list",
			Command:     "agentic agent-executions list",
			Summary:     "List Agent Executions",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "run-group", WireName: "run_group", In: "query", Required: false},
				{Name: "changeset-id", WireName: "changeset_id", In: "query", Required: false},
				{Name: "session-id", WireName: "session_id", In: "query", Required: false},
				{Name: "finish-reason", WireName: "finish_reason", In: "query", Required: false},
				{Name: "agent-key", WireName: "agent_key", In: "query", Required: false},
				{Name: "kind", WireName: "kind", In: "query", Required: false},
				{Name: "status", WireName: "status", In: "query", Required: false},
				{Name: "source-kind", WireName: "source_kind", In: "query", Required: false},
				{Name: "source-chat-id", WireName: "source_chat_id", In: "query", Required: false},
				{Name: "source-channel-id", WireName: "source_channel_id", In: "query", Required: false},
				{Name: "source-staff-id", WireName: "source_staff_id", In: "query", Required: false},
				{Name: "source-ref", WireName: "source_ref", In: "query", Required: false},
				{Name: "subject-kind", WireName: "subject_kind", In: "query", Required: false},
				{Name: "create-at[gte]", WireName: "create_at[gte]", In: "query", Required: false},
				{Name: "create-at[lt]", WireName: "create_at[lt]", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "filter", WireName: "filter", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListAgentExecutionsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_executions.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"run-group":         {value: &input.RunGroup, required: false},
					"changeset-id":      {value: &input.ChangesetID, required: false},
					"session-id":        {value: &input.SessionID, required: false},
					"finish-reason":     {value: &input.FinishReason, required: false},
					"agent-key":         {value: &input.AgentKey, required: false},
					"kind":              {value: &input.Kind, required: false},
					"status":            {value: &input.Status, required: false},
					"source-kind":       {value: &input.SourceKind, required: false},
					"source-chat-id":    {value: &input.SourceChatID, required: false},
					"source-channel-id": {value: &input.SourceChannelID, required: false},
					"source-staff-id":   {value: &input.SourceStaffID, required: false},
					"source-ref":        {value: &input.SourceRef, required: false},
					"subject-kind":      {value: &input.SubjectKind, required: false},
					"create-at[gte]":    {value: &input.CreateAtGTE, required: false},
					"create-at[lt]":     {value: &input.CreateAtLT, required: false},
					"page":              {value: &input.Page, required: false},
					"limit":             {value: &input.PageSize, required: false},
					"after":             {value: &input.After, required: false},
					"before":            {value: &input.Before, required: false},
					"total":             {value: &input.Total, required: false},
					"sort":              {value: &input.SortBy, required: false},
					"filter":            {value: &input.Filter, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListAgentExecutionsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_executions.list: expected *ListAgentExecutionsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_executions.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListAgentExecutionsOutput
				err := client.callListAgentExecutions(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_executions.trace.get",
			Command:     "agentic agent-executions trace get",
			Summary:     "Fetch Agent Trace",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "turn-id", WireName: "turn_id", In: "query", Required: false},
				{Name: "include", WireName: "include", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchAgentTraceInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_executions.trace.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":      {value: &input.ID, required: true},
					"page":    {value: &input.Page, required: false},
					"after":   {value: &input.After, required: false},
					"before":  {value: &input.Before, required: false},
					"total":   {value: &input.Total, required: false},
					"sort":    {value: &input.SortBy, required: false},
					"limit":   {value: &input.PageSize, required: false},
					"turn-id": {value: &input.TurnID, required: false},
					"include": {value: &input.Include, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchAgentTraceInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_executions.trace.get: expected *FetchAgentTraceInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_executions.trace.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchAgentTraceOutput
				err := client.callFetchAgentTrace(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_instructions.get",
			Command:     "agentic agent-instructions get",
			Summary:     "Fetch Agent Instruction",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchAgentInstructionInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_instructions.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchAgentInstructionInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_instructions.get: expected *FetchAgentInstructionInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_instructions.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output AgentInstructionOutput
				err := client.callFetchAgentInstruction(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_instructions.list",
			Command:     "agentic agent-instructions list",
			Summary:     "List Agent Instructions",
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
				{Name: "filter", WireName: "filter", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListAgentInstructionsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_instructions.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":   {value: &input.Page, required: false},
					"limit":  {value: &input.PageSize, required: false},
					"after":  {value: &input.After, required: false},
					"before": {value: &input.Before, required: false},
					"total":  {value: &input.Total, required: false},
					"sort":   {value: &input.SortBy, required: false},
					"filter": {value: &input.Filter, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListAgentInstructionsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_instructions.list: expected *ListAgentInstructionsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_instructions.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListAgentInstructionsOutput
				err := client.callListAgentInstructions(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_sessions.list",
			Command:     "agentic agent-sessions list",
			Summary:     "List Agent Sessions",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "contact-id", WireName: "contact_id", In: "query", Required: false},
				{Name: "binding-id", WireName: "binding_id", In: "query", Required: false},
				{Name: "kind", WireName: "kind", In: "query", Required: false},
				{Name: "last-activity-at[gte]", WireName: "last_activity_at[gte]", In: "query", Required: false},
				{Name: "last-activity-at[lt]", WireName: "last_activity_at[lt]", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "filter", WireName: "filter", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListAgentSessionsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_sessions.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"contact-id":            {value: &input.ContactID, required: false},
					"binding-id":            {value: &input.BindingID, required: false},
					"kind":                  {value: &input.Kind, required: false},
					"last-activity-at[gte]": {value: &input.LastActivityAtGTE, required: false},
					"last-activity-at[lt]":  {value: &input.LastActivityAtLT, required: false},
					"page":                  {value: &input.Page, required: false},
					"limit":                 {value: &input.PageSize, required: false},
					"after":                 {value: &input.After, required: false},
					"before":                {value: &input.Before, required: false},
					"total":                 {value: &input.Total, required: false},
					"sort":                  {value: &input.SortBy, required: false},
					"filter":                {value: &input.Filter, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListAgentSessionsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_sessions.list: expected *ListAgentSessionsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_sessions.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListAgentSessionsOutput
				err := client.callListAgentSessions(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_simulations.cancel_turn",
			Command:     "agentic agent-simulations cancel-turn",
			Summary:     "Cancel Published Simulation",
			HasBody:     false,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "turn-id", WireName: "turn_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CancelPublishedSimulationInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_simulations.cancel_turn: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":      {value: &input.ID, required: true},
					"turn-id": {value: &input.TurnID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CancelPublishedSimulationInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_simulations.cancel_turn: expected *CancelPublishedSimulationInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("agentic.agent_simulations.cancel_turn: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output CancelPublishedSimulationOutput
				err := client.callCancelPublishedSimulation(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_simulations.get",
			Command:     "agentic agent-simulations get",
			Summary:     "Get Published Simulation",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "turn-cursor", WireName: "turn_cursor", In: "query", Required: false},
				{Name: "turn-id", WireName: "turn_id", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetPublishedSimulationInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_simulations.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":          {value: &input.ID, required: true},
					"turn-cursor": {value: &input.TurnCursor, required: false},
					"turn-id":     {value: &input.TurnID, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetPublishedSimulationInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_simulations.get: expected *GetPublishedSimulationInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_simulations.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetPublishedSimulationOutput
				err := client.callGetPublishedSimulation(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_simulations.list",
			Command:     "agentic agent-simulations list",
			Summary:     "List Published Simulations",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "binding-id", WireName: "binding_id", In: "query", Required: false},
				{Name: "changeset-id", WireName: "changeset_id", In: "query", Required: false},
				{Name: "run-group", WireName: "run_group", In: "query", Required: false},
				{Name: "create-at[gte]", WireName: "create_at[gte]", In: "query", Required: false},
				{Name: "create-at[lt]", WireName: "create_at[lt]", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListPublishedSimulationsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_simulations.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"binding-id":     {value: &input.BindingID, required: false},
					"changeset-id":   {value: &input.ChangesetID, required: false},
					"run-group":      {value: &input.RunGroup, required: false},
					"create-at[gte]": {value: &input.CreateAtGTE, required: false},
					"create-at[lt]":  {value: &input.CreateAtLT, required: false},
					"page":           {value: &input.Page, required: false},
					"limit":          {value: &input.PageSize, required: false},
					"after":          {value: &input.After, required: false},
					"before":         {value: &input.Before, required: false},
					"total":          {value: &input.Total, required: false},
					"sort":           {value: &input.SortBy, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListPublishedSimulationsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_simulations.list: expected *ListPublishedSimulationsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_simulations.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListPublishedSimulationsOutput
				err := client.callListPublishedSimulations(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_simulations.send",
			Command:     "agentic agent-simulations send",
			Summary:     "Send Published Simulation",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "wait-seconds", WireName: "wait_seconds", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(SendPublishedSimulationInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":           {value: &input.ID, required: true},
					"wait-seconds": {value: &input.WaitSeconds, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*SendPublishedSimulationInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_simulations.send: expected *SendPublishedSimulationInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("agentic.agent_simulations.send: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output PublishedSimulationOutput
				err := client.callSendPublishedSimulation(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_simulations.start",
			Command:     "agentic agent-simulations start",
			Summary:     "Start Published Simulation",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "wait-seconds", WireName: "wait_seconds", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(StartPublishedSimulationInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"wait-seconds": {value: &input.WaitSeconds, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*StartPublishedSimulationInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_simulations.start: expected *StartPublishedSimulationInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("agentic.agent_simulations.start: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output PublishedSimulationOutput
				err := client.callStartPublishedSimulation(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_skills.get",
			Command:     "agentic agent-skills get",
			Summary:     "Fetch Agent Skill",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchAgentSkillInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_skills.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchAgentSkillInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_skills.get: expected *FetchAgentSkillInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_skills.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output AgentSkillOutput
				err := client.callFetchAgentSkill(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_skills.list",
			Command:     "agentic agent-skills list",
			Summary:     "List Agent Skills",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "scope", WireName: "scope", In: "query", Required: false},
				{Name: "agent-key", WireName: "agent_key", In: "query", Required: false},
				{Name: "staff-id", WireName: "staff_id", In: "query", Required: false},
				{Name: "q", WireName: "q", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "filter", WireName: "filter", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListAgentSkillsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_skills.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"scope":     {value: &input.Scope, required: false},
					"agent-key": {value: &input.AgentKey, required: false},
					"staff-id":  {value: &input.StaffID, required: false},
					"q":         {value: &input.SearchTerm, required: false},
					"page":      {value: &input.Page, required: false},
					"limit":     {value: &input.PageSize, required: false},
					"after":     {value: &input.After, required: false},
					"before":    {value: &input.Before, required: false},
					"total":     {value: &input.Total, required: false},
					"sort":      {value: &input.SortBy, required: false},
					"filter":    {value: &input.Filter, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListAgentSkillsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_skills.list: expected *ListAgentSkillsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_skills.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListAgentSkillsOutput
				err := client.callListAgentSkills(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.agent_steps.get",
			Command:     "agentic agent-steps get",
			Summary:     "Fetch Agent Step",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "step-id", WireName: "step_id", In: "path", Required: true},
				{Name: "include", WireName: "include", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchAgentStepInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.agent_steps.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":      {value: &input.ID, required: true},
					"step-id": {value: &input.StepID, required: true},
					"include": {value: &input.Include, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchAgentStepInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.agent_steps.get: expected *FetchAgentStepInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.agent_steps.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output AgentStepOutput
				err := client.callFetchAgentStep(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.ai_staff.get",
			Command:     "agentic ai-staff get",
			Summary:     "Fetch AI Staff",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchAIStaffInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.ai_staff.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchAIStaffInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.ai_staff.get: expected *FetchAIStaffInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.ai_staff.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output AIStaffOutput
				err := client.callFetchAIStaff(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.ai_staff.list",
			Command:     "agentic ai-staff list",
			Summary:     "List AI Staff",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "on-duty", WireName: "on_duty", In: "query", Required: false},
				{Name: "q", WireName: "q", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "filter", WireName: "filter", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListAIStaffInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.ai_staff.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"on-duty": {value: &input.OnDuty, required: false},
					"q":       {value: &input.SearchTerm, required: false},
					"page":    {value: &input.Page, required: false},
					"limit":   {value: &input.PageSize, required: false},
					"after":   {value: &input.After, required: false},
					"before":  {value: &input.Before, required: false},
					"total":   {value: &input.Total, required: false},
					"sort":    {value: &input.SortBy, required: false},
					"filter":  {value: &input.Filter, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListAIStaffInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.ai_staff.list: expected *ListAIStaffInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.ai_staff.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListAIStaffOutput
				err := client.callListAIStaff(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entries.create",
			Command:     "agentic knowledge-entries create",
			Summary:     "Create Knowledge Entry",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateKnowledgeEntryInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateKnowledgeEntryInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entries.create: expected *CreateKnowledgeEntryInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("agentic.knowledge_entries.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateKnowledgeEntry(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entries.delete",
			Command:     "agentic knowledge-entries delete",
			Summary:     "Delete Knowledge Entry",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(DeleteKnowledgeEntryInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_entries.delete: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*DeleteKnowledgeEntryInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entries.delete: expected *DeleteKnowledgeEntryInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_entries.delete: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callDeleteKnowledgeEntry(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entries.get",
			Command:     "agentic knowledge-entries get",
			Summary:     "Fetch Knowledge Entry",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchKnowledgeEntryInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_entries.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchKnowledgeEntryInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entries.get: expected *FetchKnowledgeEntryInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_entries.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchKnowledgeEntryOutput
				err := client.callFetchKnowledgeEntry(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entries.list",
			Command:     "agentic knowledge-entries list",
			Summary:     "List Knowledge Entries",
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
				{Name: "q", WireName: "q", In: "query", Required: false},
				{Name: "group-id", WireName: "group_id", In: "query", Required: false},
				{Name: "category", WireName: "category", In: "query", Required: false},
				{Name: "content-type", WireName: "content_type", In: "query", Required: false},
				{Name: "state", WireName: "state", In: "query", Required: false},
				{Name: "lang", WireName: "lang", In: "query", Required: false},
				{Name: "topic-id", WireName: "topic_id", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListKnowledgeEntriesInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_entries.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":         {value: &input.Page, required: false},
					"limit":        {value: &input.PageSize, required: false},
					"after":        {value: &input.After, required: false},
					"before":       {value: &input.Before, required: false},
					"total":        {value: &input.Total, required: false},
					"sort":         {value: &input.SortBy, required: false},
					"q":            {value: &input.SearchTerm, required: false},
					"group-id":     {value: &input.GroupID, required: false},
					"category":     {value: &input.Category, required: false},
					"content-type": {value: &input.ContentType, required: false},
					"state":        {value: &input.State, required: false},
					"lang":         {value: &input.Lang, required: false},
					"topic-id":     {value: &input.TopicID, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListKnowledgeEntriesInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entries.list: expected *ListKnowledgeEntriesInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_entries.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListKnowledgeEntriesOutput
				err := client.callListKnowledgeEntries(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entries.publish",
			Command:     "agentic knowledge-entries publish",
			Summary:     "Publish Knowledge Entry",
			HasBody:     false,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PublishKnowledgeEntryInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_entries.publish: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PublishKnowledgeEntryInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entries.publish: expected *PublishKnowledgeEntryInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("agentic.knowledge_entries.publish: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KnowledgePublicationReceipt
				err := client.callPublishKnowledgeEntry(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entries.reindex",
			Command:     "agentic knowledge-entries reindex",
			Summary:     "Reindex Knowledge Entry",
			HasBody:     false,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ReindexKnowledgeEntryInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_entries.reindex: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ReindexKnowledgeEntryInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entries.reindex: expected *ReindexKnowledgeEntryInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("agentic.knowledge_entries.reindex: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KnowledgePublicationReceipt
				err := client.callReindexKnowledgeEntry(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entries.search",
			Command:     "agentic knowledge-entries search",
			Summary:     "Search Knowledge Entries",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(SearchKnowledgeEntriesInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*SearchKnowledgeEntriesInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entries.search: expected *SearchKnowledgeEntriesInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_entries.search: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output SearchKnowledgeEntriesOutput
				err := client.callSearchKnowledgeEntries(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entries.unpublish",
			Command:     "agentic knowledge-entries unpublish",
			Summary:     "Unpublish Knowledge Entry",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UnpublishKnowledgeEntryInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_entries.unpublish: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*UnpublishKnowledgeEntryInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entries.unpublish: expected *UnpublishKnowledgeEntryInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_entries.unpublish: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callUnpublishKnowledgeEntry(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entries.update",
			Command:     "agentic knowledge-entries update",
			Summary:     "Update Knowledge Entry",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UpdateKnowledgeEntryInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*UpdateKnowledgeEntryInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entries.update: expected *UpdateKnowledgeEntryInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_entries.update: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output KnowledgeHeadOutput
				err := client.callUpdateKnowledgeEntry(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entry_revisions.get",
			Command:     "agentic knowledge-entry-revisions get",
			Summary:     "Fetch Entry Revision",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "revision-id", WireName: "revision_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchEntryRevisionInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_entry_revisions.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":          {value: &input.ID, required: true},
					"revision-id": {value: &input.RevisionID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchEntryRevisionInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entry_revisions.get: expected *FetchEntryRevisionInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_entry_revisions.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchEntryRevisionOutput
				err := client.callFetchEntryRevision(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entry_revisions.list",
			Command:     "agentic knowledge-entry-revisions list",
			Summary:     "List Entry Revisions",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListEntryRevisionsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_entry_revisions.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":     {value: &input.ID, required: true},
					"page":   {value: &input.Page, required: false},
					"limit":  {value: &input.PageSize, required: false},
					"after":  {value: &input.After, required: false},
					"before": {value: &input.Before, required: false},
					"total":  {value: &input.Total, required: false},
					"sort":   {value: &input.SortBy, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListEntryRevisionsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entry_revisions.list: expected *ListEntryRevisionsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_entry_revisions.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListEntryRevisionsOutput
				err := client.callListEntryRevisions(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_entry_revisions.restore",
			Command:     "agentic knowledge-entry-revisions restore",
			Summary:     "Restore Entry Revision",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "revision-id", WireName: "revision_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(RestoreEntryRevisionInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_entry_revisions.restore: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":          {value: &input.ID, required: true},
					"revision-id": {value: &input.RevisionID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*RestoreEntryRevisionInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_entry_revisions.restore: expected *RestoreEntryRevisionInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_entry_revisions.restore: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output KnowledgeHeadOutput
				err := client.callRestoreEntryRevision(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_index.get",
			Command:     "agentic knowledge-index get",
			Summary:     "Knowledge Index Summary",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				var input any
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_index.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_index.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output KnowledgeIndexSummaryOutput
				err := client.callKnowledgeIndexSummary(ctx, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_publications.get",
			Command:     "agentic knowledge-publications get",
			Summary:     "Fetch Knowledge Publication",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchKnowledgePublicationInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_publications.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchKnowledgePublicationInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_publications.get: expected *FetchKnowledgePublicationInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_publications.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output KnowledgePublicationOutput
				err := client.callFetchKnowledgePublication(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_publications.list",
			Command:     "agentic knowledge-publications list",
			Summary:     "List Knowledge Publications",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListKnowledgePublicationsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_publications.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":     {value: &input.ID, required: true},
					"page":   {value: &input.Page, required: false},
					"limit":  {value: &input.PageSize, required: false},
					"after":  {value: &input.After, required: false},
					"before": {value: &input.Before, required: false},
					"total":  {value: &input.Total, required: false},
					"sort":   {value: &input.SortBy, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListKnowledgePublicationsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_publications.list: expected *ListKnowledgePublicationsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_publications.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListKnowledgePublicationsOutput
				err := client.callListKnowledgePublications(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_topics.create",
			Command:     "agentic knowledge-topics create",
			Summary:     "Create Knowledge Topic",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateKnowledgeTopicInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateKnowledgeTopicInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_topics.create: expected *CreateKnowledgeTopicInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("agentic.knowledge_topics.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateKnowledgeTopic(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_topics.delete",
			Command:     "agentic knowledge-topics delete",
			Summary:     "Delete Knowledge Topic",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(DeleteKnowledgeTopicInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_topics.delete: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*DeleteKnowledgeTopicInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_topics.delete: expected *DeleteKnowledgeTopicInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_topics.delete: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callDeleteKnowledgeTopic(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_topics.get",
			Command:     "agentic knowledge-topics get",
			Summary:     "Fetch Knowledge Topic",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchKnowledgeTopicInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_topics.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchKnowledgeTopicInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_topics.get: expected *FetchKnowledgeTopicInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_topics.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output KnowledgeTopicOutput
				err := client.callFetchKnowledgeTopic(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_topics.list",
			Command:     "agentic knowledge-topics list",
			Summary:     "List Knowledge Topics",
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
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListKnowledgeTopicsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("agentic.knowledge_topics.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":   {value: &input.Page, required: false},
					"limit":  {value: &input.PageSize, required: false},
					"after":  {value: &input.After, required: false},
					"before": {value: &input.Before, required: false},
					"total":  {value: &input.Total, required: false},
					"sort":   {value: &input.SortBy, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListKnowledgeTopicsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_topics.list: expected *ListKnowledgeTopicsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_topics.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListKnowledgeTopicsOutput
				err := client.callListKnowledgeTopics(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "agentic.knowledge_topics.update",
			Command:     "agentic knowledge-topics update",
			Summary:     "Update Knowledge Topic",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UpdateKnowledgeTopicInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*UpdateKnowledgeTopicInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("agentic.knowledge_topics.update: expected *UpdateKnowledgeTopicInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("agentic.knowledge_topics.update: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callUpdateKnowledgeTopic(ctx, request, nil, &raw, opts)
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
