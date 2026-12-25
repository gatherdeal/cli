// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:cf2e43e19f083b0ce1bd88c9072cae77bdfdb669c87eeddf8946678b547103ad.
package crmv1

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
			PublicID:    "crm.contact_duplicates.dismiss",
			Command:     "crm contact-duplicates dismiss",
			Summary:     "Dismiss Contact Duplicate",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(DismissContactDuplicateInput)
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
				request, ok := input.(*DismissContactDuplicateInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_duplicates.dismiss: expected *DismissContactDuplicateInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_duplicates.dismiss: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callDismissContactDuplicate(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_duplicates.get",
			Command:     "crm contact-duplicates get",
			Summary:     "Get Contact Duplicate",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetContactDuplicateInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_duplicates.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetContactDuplicateInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_duplicates.get: expected *GetContactDuplicateInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_duplicates.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetContactDuplicateOutput
				err := client.callGetContactDuplicate(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_duplicates.list",
			Command:     "crm contact-duplicates list",
			Summary:     "List Contact Duplicates",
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
				input := new(ListContactDuplicatesInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_duplicates.list: unexpected JSON body")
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
				request, ok := input.(*ListContactDuplicatesInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_duplicates.list: expected *ListContactDuplicatesInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_duplicates.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListContactDuplicatesOutput
				err := client.callListContactDuplicates(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_external_events.create",
			Command:     "crm contact-external-events create",
			Summary:     "Create Contact External Event",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(RecordContactExternalEventInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*RecordContactExternalEventInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_external_events.create: expected *RecordContactExternalEventInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_external_events.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateContactExternalEvent(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_external_events.list",
			Command:     "crm contact-external-events list",
			Summary:     "List Contact External Events",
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
				{Name: "contact-id", WireName: "contact_id", In: "query", Required: true},
				{Name: "occurred-at[gte]", WireName: "occurred_at[gte]", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListContactExternalEventsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_external_events.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":             {value: &input.Page, required: false},
					"limit":            {value: &input.PageSize, required: false},
					"after":            {value: &input.After, required: false},
					"before":           {value: &input.Before, required: false},
					"total":            {value: &input.Total, required: false},
					"sort":             {value: &input.SortBy, required: false},
					"contact-id":       {value: &input.ContactID, required: true},
					"occurred-at[gte]": {value: &input.OccurredAtGTE, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListContactExternalEventsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_external_events.list: expected *ListContactExternalEventsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_external_events.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListContactExternalEventsOutput
				err := client.callListContactExternalEvents(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_link_conflicts.list",
			Command:     "crm contact-link-conflicts list",
			Summary:     "List Contact Link Conflicts",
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
				input := new(ListContactLinkConflictsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_link_conflicts.list: unexpected JSON body")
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
				request, ok := input.(*ListContactLinkConflictsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_link_conflicts.list: expected *ListContactLinkConflictsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_link_conflicts.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListContactLinkConflictsOutput
				err := client.callListContactLinkConflicts(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_link_conflicts.resolve",
			Command:     "crm contact-link-conflicts resolve",
			Summary:     "Resolve Contact Link Conflict",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ResolveContactLinkConflictInput)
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
				request, ok := input.(*ResolveContactLinkConflictInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_link_conflicts.resolve: expected *ResolveContactLinkConflictInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_link_conflicts.resolve: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output ResolveContactLinkConflictOutput
				err := client.callResolveContactLinkConflict(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_logs.batch_create",
			Command:     "crm contact-logs batch-create",
			Summary:     "Batch Create Contact Logs",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(BatchInputBatchCreateContactLogItem)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*BatchInputBatchCreateContactLogItem)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_logs.batch_create: expected *BatchInputBatchCreateContactLogItem input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_logs.batch_create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output BatchOutputKeyedAcknowledgment
				err := client.callBatchCreateContactLogs(ctx, request, &output, &raw, opts)
				return raw, err
			},
			Batch: &CLIBatch{
				Verb:       "create",
				MaxItems:   100,
				ItemErrors: []string{"CRM_CONTACT_NOT_FOUND", "FORBIDDEN", "VALIDATION_FAILED"},
			},
		},
		{
			PublicID:    "crm.contact_logs.create",
			Command:     "crm contact-logs create",
			Summary:     "Create Contact Log",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateContactLogInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateContactLogInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_logs.create: expected *CreateContactLogInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_logs.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateContactLog(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_logs.list",
			Command:     "crm contact-logs list",
			Summary:     "Fetch Contact Logs",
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
				{Name: "contact-id", WireName: "contact_id", In: "query", Required: true},
				{Name: "q", WireName: "q", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchContactLogsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_logs.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":       {value: &input.Page, required: false},
					"limit":      {value: &input.PageSize, required: false},
					"after":      {value: &input.After, required: false},
					"before":     {value: &input.Before, required: false},
					"total":      {value: &input.Total, required: false},
					"sort":       {value: &input.SortBy, required: false},
					"filter":     {value: &input.Filter, required: false},
					"contact-id": {value: &input.ContactID, required: true},
					"q":          {value: &input.Query, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchContactLogsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_logs.list: expected *FetchContactLogsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_logs.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchContactLogsOutput
				err := client.callFetchContactLogs(ctx, request, &output, &raw, opts)
				return raw, err
			},
			FilterFields: map[string][]string{
				"contact_id": {"EQ", "IN"},
				"create_at":  {"GTE", "LTE"},
				"id":         {"EQ", "IN"},
			},
		},
		{
			PublicID:    "crm.contact_merges.create",
			Command:     "crm contact-merges create",
			Summary:     "Create Contact Merge",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateContactMergeRequest)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateContactMergeRequest)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_merges.create: expected *CreateContactMergeRequest input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_merges.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateContactMerge(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_merges.get",
			Command:     "crm contact-merges get",
			Summary:     "Fetch Contact Merges By ID",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetContactMergeInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_merges.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetContactMergeInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_merges.get: expected *GetContactMergeInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_merges.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetContactMergeOutput
				err := client.callFetchContactMergesByID(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_merges.list",
			Command:     "crm contact-merges list",
			Summary:     "List Contact Merges",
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
				input := new(ListContactMergesInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_merges.list: unexpected JSON body")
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
				request, ok := input.(*ListContactMergesInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_merges.list: expected *ListContactMergesInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_merges.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListContactMergesOutput
				err := client.callListContactMerges(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_outlet_shares.grant_access",
			Command:     "crm contact-outlet-shares grant-access",
			Summary:     "Share Outlet Contact",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "outlet-id", WireName: "outlet_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ShareOutletContactInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"outlet-id": {value: &input.OutletID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ShareOutletContactInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_outlet_shares.grant_access: expected *ShareOutletContactInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_outlet_shares.grant_access: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callShareOutletContact(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_snapshots.list",
			Command:     "crm contact-snapshots list",
			Summary:     "Fetch Contact Snapshots",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchContactSnapshotsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_snapshots.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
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
				request, ok := input.(*FetchContactSnapshotsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_snapshots.list: expected *FetchContactSnapshotsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_snapshots.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchContactSnapshotsOutput
				err := client.callFetchContactSnapshots(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_tag_assignments.add",
			Command:     "crm contact-tag-assignments add",
			Summary:     "Add Contact Tag Assignment",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "contact-id", WireName: "contact_id", In: "path", Required: true},
				{Name: "tag-id", WireName: "tag_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(AddContactTagAssignmentInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_tag_assignments.add: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"contact-id": {value: &input.ContactID, required: true},
					"tag-id":     {value: &input.TagID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*AddContactTagAssignmentInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tag_assignments.add: expected *AddContactTagAssignmentInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_tag_assignments.add: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callAddContactTagAssignment(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_tag_assignments.batch_add",
			Command:     "crm contact-tag-assignments batch-add",
			Summary:     "Batch Add Contact Tag Assignments",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(BatchInputBatchAddContactTagAssignmentItem)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*BatchInputBatchAddContactTagAssignmentItem)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tag_assignments.batch_add: expected *BatchInputBatchAddContactTagAssignmentItem input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_tag_assignments.batch_add: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output BatchOutputContactTagAddResult
				err := client.callBatchAddContactTagAssignments(ctx, request, &output, &raw, opts)
				return raw, err
			},
			Batch: &CLIBatch{
				Verb:       "add",
				MaxItems:   100,
				ItemErrors: []string{"CRM_CONTACT_NOT_FOUND", "CRM_CONTACT_TAG_GROUP_ARCHIVED", "CRM_CONTACT_TAG_NOT_FOUND", "FORBIDDEN", "VALIDATION_FAILED"},
			},
		},
		{
			PublicID:    "crm.contact_tag_assignments.batch_remove",
			Command:     "crm contact-tag-assignments batch-remove",
			Summary:     "Batch Remove Contact Tag Assignments",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(BatchInputBatchRemoveContactTagAssignmentItem)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*BatchInputBatchRemoveContactTagAssignmentItem)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tag_assignments.batch_remove: expected *BatchInputBatchRemoveContactTagAssignmentItem input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_tag_assignments.batch_remove: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output BatchOutputContactTagRemoveResult
				err := client.callBatchRemoveContactTagAssignments(ctx, request, &output, &raw, opts)
				return raw, err
			},
			Batch: &CLIBatch{
				Verb:       "remove",
				MaxItems:   100,
				ItemErrors: []string{"CRM_CONTACT_NOT_FOUND", "CRM_CONTACT_TAG_NOT_FOUND", "FORBIDDEN", "VALIDATION_FAILED"},
			},
		},
		{
			PublicID:    "crm.contact_tag_assignments.remove",
			Command:     "crm contact-tag-assignments remove",
			Summary:     "Remove Contact Tag Assignment",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "contact-id", WireName: "contact_id", In: "path", Required: true},
				{Name: "tag-id", WireName: "tag_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(RemoveContactTagAssignmentInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_tag_assignments.remove: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"contact-id": {value: &input.ContactID, required: true},
					"tag-id":     {value: &input.TagID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*RemoveContactTagAssignmentInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tag_assignments.remove: expected *RemoveContactTagAssignmentInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_tag_assignments.remove: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callRemoveContactTagAssignment(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_tag_groups.create",
			Command:     "crm contact-tag-groups create",
			Summary:     "Create Contact Tag Group",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateContactTagGroupInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateContactTagGroupInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tag_groups.create: expected *CreateContactTagGroupInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_tag_groups.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateContactTagGroup(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_tag_groups.delete",
			Command:     "crm contact-tag-groups delete",
			Summary:     "Archive Contact Tag Group",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ArchiveContactTagGroupInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_tag_groups.delete: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ArchiveContactTagGroupInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tag_groups.delete: expected *ArchiveContactTagGroupInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_tag_groups.delete: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callArchiveContactTagGroup(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_tag_groups.get",
			Command:     "crm contact-tag-groups get",
			Summary:     "Get Contact Tag Group",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetContactTagGroupInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_tag_groups.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetContactTagGroupInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tag_groups.get: expected *GetContactTagGroupInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_tag_groups.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetContactTagGroupOutput
				err := client.callGetContactTagGroup(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_tag_groups.list",
			Command:     "crm contact-tag-groups list",
			Summary:     "Fetch Contact Tag Groups",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchContactTagGroupsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_tag_groups.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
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
				request, ok := input.(*FetchContactTagGroupsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tag_groups.list: expected *FetchContactTagGroupsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_tag_groups.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchContactTagGroupsOutput
				err := client.callFetchContactTagGroups(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_tag_groups.update",
			Command:     "crm contact-tag-groups update",
			Summary:     "Update Contact Tag Group",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UpdateContactTagGroupInput)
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
				request, ok := input.(*UpdateContactTagGroupInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tag_groups.update: expected *UpdateContactTagGroupInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_tag_groups.update: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callUpdateContactTagGroup(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_tags.batch_create",
			Command:     "crm contact-tags batch-create",
			Summary:     "Batch Create Contact Tags",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(BatchInputBatchCreateContactTagItem)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*BatchInputBatchCreateContactTagItem)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tags.batch_create: expected *BatchInputBatchCreateContactTagItem input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_tags.batch_create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output BatchOutputKeyedAcknowledgment
				err := client.callBatchCreateContactTags(ctx, request, &output, &raw, opts)
				return raw, err
			},
			Batch: &CLIBatch{
				Verb:       "create",
				MaxItems:   100,
				ItemErrors: []string{"CRM_CONTACT_TAG_ALREADY_EXISTS", "CRM_CONTACT_TAG_GROUP_ARCHIVED", "CRM_CONTACT_TAG_GROUP_NOT_FOUND", "FORBIDDEN", "VALIDATION_FAILED"},
			},
		},
		{
			PublicID:    "crm.contact_tags.create",
			Command:     "crm contact-tags create",
			Summary:     "Create Contact Tag",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateContactTagInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateContactTagInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tags.create: expected *CreateContactTagInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contact_tags.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateContactTag(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contact_tags.list",
			Command:     "crm contact-tags list",
			Summary:     "Fetch Contact Tags",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "q", WireName: "q", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "filter", WireName: "filter", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchContactTagsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contact_tags.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":   {value: &input.Page, required: false},
					"limit":  {value: &input.PageSize, required: false},
					"after":  {value: &input.After, required: false},
					"before": {value: &input.Before, required: false},
					"total":  {value: &input.Total, required: false},
					"q":      {value: &input.SearchTerm, required: false},
					"sort":   {value: &input.SortBy, required: false},
					"filter": {value: &input.Filter, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchContactTagsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contact_tags.list: expected *FetchContactTagsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contact_tags.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchContactTagsOutput
				err := client.callFetchContactTags(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contacts.batch_create",
			Command:     "crm contacts batch-create",
			Summary:     "Batch Create Contacts",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(BatchInputBatchCreateContactItem)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*BatchInputBatchCreateContactItem)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contacts.batch_create: expected *BatchInputBatchCreateContactItem input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contacts.batch_create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output BatchOutputKeyedAcknowledgment
				err := client.callBatchCreateContacts(ctx, request, &output, &raw, opts)
				return raw, err
			},
			Batch: &CLIBatch{
				Verb:       "create",
				MaxItems:   100,
				ItemErrors: []string{"CRM_CONTACT_CHILD_KIND_MISMATCH", "CRM_CONTACT_FIELD_ARCHIVED", "CRM_CONTACT_FIELD_VALUE_OCCUPIED", "CRM_CONTACT_NOT_FOUND", "CRM_CONTACT_PHONE_OCCUPIED", "CRM_CONTACT_REFERRER_NOT_ALLOWED", "CRM_CONTACT_TAG_GROUP_ARCHIVED", "CRM_CONTACT_TAG_NOT_FOUND", "FORBIDDEN", "VALIDATION_FAILED"},
			},
		},
		{
			PublicID:    "crm.contacts.create",
			Command:     "crm contacts create",
			Summary:     "Create Contact",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateContactInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateContactInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contacts.create: expected *CreateContactInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contacts.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateContact(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contacts.find_or_create",
			Command:     "crm contacts find-or-create",
			Summary:     "Resolve Outlet Contact",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "outlet-id", WireName: "outlet_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ResolveOutletContactInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"outlet-id": {value: &input.OutletID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ResolveOutletContactInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contacts.find_or_create: expected *ResolveOutletContactInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contacts.find_or_create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callResolveOutletContact(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contacts.get",
			Command:     "crm contacts get",
			Summary:     "Fetch Contact By ID",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "with-phones", WireName: "with_phones", In: "query", Required: false},
				{Name: "with-emails", WireName: "with_emails", In: "query", Required: false},
				{Name: "with-tags", WireName: "with_tags", In: "query", Required: false},
				{Name: "with-attributes", WireName: "with_attributes", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchContactByIDInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contacts.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":              {value: &input.ID, required: true},
					"with-phones":     {value: &input.WithPhones, required: false},
					"with-emails":     {value: &input.WithEmails, required: false},
					"with-tags":       {value: &input.WithTags, required: false},
					"with-attributes": {value: &input.WithAttributes, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchContactByIDInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contacts.get: expected *FetchContactByIDInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contacts.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchContactByIDOutput
				err := client.callFetchContactByID(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contacts.list",
			Command:     "crm contacts list",
			Summary:     "Fetch Contacts",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "query", Required: false},
				{Name: "exclude-id", WireName: "exclude_id", In: "query", Required: false},
				{Name: "kind", WireName: "kind", In: "query", Required: false},
				{Name: "is-verified", WireName: "is_verified", In: "query", Required: false},
				{Name: "name", WireName: "name", In: "query", Required: false},
				{Name: "phone", WireName: "phone", In: "query", Required: false},
				{Name: "phone-exact", WireName: "phone_exact", In: "query", Required: false},
				{Name: "has-phone", WireName: "has_phone", In: "query", Required: false},
				{Name: "email", WireName: "email", In: "query", Required: false},
				{Name: "tag-id", WireName: "tag_id", In: "query", Required: false},
				{Name: "tag-id-conjunction", WireName: "tag_id_conjunction", In: "query", Required: false},
				{Name: "q", WireName: "q", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "filter", WireName: "filter", In: "query", Required: false},
				{Name: "start-at", WireName: "start_at", In: "query", Required: false},
				{Name: "end-at", WireName: "end_at", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "with-phones", WireName: "with_phones", In: "query", Required: false},
				{Name: "with-emails", WireName: "with_emails", In: "query", Required: false},
				{Name: "with-tags", WireName: "with_tags", In: "query", Required: false},
				{Name: "with-attributes", WireName: "with_attributes", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchContactsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.contacts.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":                 {value: &input.IDs, required: false},
					"exclude-id":         {value: &input.ExcludeIDs, required: false},
					"kind":               {value: &input.Kind, required: false},
					"is-verified":        {value: &input.IsVerified, required: false},
					"name":               {value: &input.Name, required: false},
					"phone":              {value: &input.Phone, required: false},
					"phone-exact":        {value: &input.PhoneExact, required: false},
					"has-phone":          {value: &input.HasPhone, required: false},
					"email":              {value: &input.Email, required: false},
					"tag-id":             {value: &input.TagIDs, required: false},
					"tag-id-conjunction": {value: &input.TagIDsConjunction, required: false},
					"q":                  {value: &input.SearchTerm, required: false},
					"sort":               {value: &input.SortBy, required: false},
					"filter":             {value: &input.Filter, required: false},
					"start-at":           {value: &input.StartTime, required: false},
					"end-at":             {value: &input.EndTime, required: false},
					"page":               {value: &input.Page, required: false},
					"limit":              {value: &input.PageSize, required: false},
					"after":              {value: &input.After, required: false},
					"before":             {value: &input.Before, required: false},
					"total":              {value: &input.Total, required: false},
					"with-phones":        {value: &input.WithPhones, required: false},
					"with-emails":        {value: &input.WithEmails, required: false},
					"with-tags":          {value: &input.WithTags, required: false},
					"with-attributes":    {value: &input.WithAttributes, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchContactsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contacts.list: expected *FetchContactsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contacts.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchContactsOutput
				err := client.callFetchContacts(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contacts.unlink_account",
			Command:     "crm contacts unlink-account",
			Summary:     "Unlink Contact Account",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UnlinkContactAccountInput)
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
				request, ok := input.(*UnlinkContactAccountInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contacts.unlink_account: expected *UnlinkContactAccountInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.contacts.unlink_account: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callUnlinkContactAccount(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.contacts.update",
			Command:     "crm contacts update",
			Summary:     "Partial Update Contact By ID",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PartialUpdateContactByIDInput)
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
				request, ok := input.(*PartialUpdateContactByIDInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.contacts.update: expected *PartialUpdateContactByIDInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.contacts.update: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callPartialUpdateContactByID(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.deal_contacts.list",
			Command:     "crm deal-contacts list",
			Summary:     "List Deal Contacts",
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
				input := new(ListDealContactsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.deal_contacts.list: unexpected JSON body")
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
				request, ok := input.(*ListDealContactsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.deal_contacts.list: expected *ListDealContactsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.deal_contacts.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListDealContactsOutput
				err := client.callListDealContacts(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.deal_snapshots.list",
			Command:     "crm deal-snapshots list",
			Summary:     "Fetch Deal Snapshots",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchDealSnapshotsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.deal_snapshots.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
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
				request, ok := input.(*FetchDealSnapshotsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.deal_snapshots.list: expected *FetchDealSnapshotsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.deal_snapshots.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchDealSnapshotsOutput
				err := client.callFetchDealSnapshots(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.deals.create",
			Command:     "crm deals create",
			Summary:     "Create Sales Pipeline Deal",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateSalesPipelineDealInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateSalesPipelineDealInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.deals.create: expected *CreateSalesPipelineDealInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.deals.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateSalesPipelineDeal(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.deals.get",
			Command:     "crm deals get",
			Summary:     "Get Deal",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetDealInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.deals.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetDealInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.deals.get: expected *GetDealInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.deals.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetDealOutput
				err := client.callGetDeal(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.deals.list",
			Command:     "crm deals list",
			Summary:     "List Deals",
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
				{Name: "pipeline-id", WireName: "pipeline_id", In: "query", Required: false},
				{Name: "stage-id", WireName: "stage_id", In: "query", Required: false},
				{Name: "q", WireName: "q", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListDealsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.deals.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":        {value: &input.Page, required: false},
					"limit":       {value: &input.PageSize, required: false},
					"after":       {value: &input.After, required: false},
					"before":      {value: &input.Before, required: false},
					"total":       {value: &input.Total, required: false},
					"sort":        {value: &input.SortBy, required: false},
					"filter":      {value: &input.Filter, required: false},
					"pipeline-id": {value: &input.PipelineID, required: false},
					"stage-id":    {value: &input.StageID, required: false},
					"q":           {value: &input.Query, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListDealsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.deals.list: expected *ListDealsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.deals.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListDealsOutput
				err := client.callListDeals(ctx, request, &output, &raw, opts)
				return raw, err
			},
			FilterFields: map[string][]string{
				"id":          {"EQ", "IN"},
				"pipeline_id": {"EQ", "IN"},
				"stage_id":    {"EQ", "IN"},
			},
		},
		{
			PublicID:    "crm.deals.update",
			Command:     "crm deals update",
			Summary:     "Update Deal",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UpdateDealInput)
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
				request, ok := input.(*UpdateDealInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.deals.update: expected *UpdateDealInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.deals.update: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output DealRevisionOutput
				err := client.callUpdateDeal(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.field_definitions.archive",
			Command:     "crm field-definitions archive",
			Summary:     "Archive Field Definition",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ArchiveFieldDefinitionInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.field_definitions.archive: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ArchiveFieldDefinitionInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.field_definitions.archive: expected *ArchiveFieldDefinitionInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.field_definitions.archive: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callArchiveFieldDefinition(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.field_definitions.create",
			Command:     "crm field-definitions create",
			Summary:     "Create Field Definition",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateFieldDefinitionInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateFieldDefinitionInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.field_definitions.create: expected *CreateFieldDefinitionInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.field_definitions.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateFieldDefinition(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.field_definitions.unarchive",
			Command:     "crm field-definitions unarchive",
			Summary:     "Unarchive Field Definition",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UnarchiveFieldDefinitionInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.field_definitions.unarchive: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*UnarchiveFieldDefinitionInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.field_definitions.unarchive: expected *UnarchiveFieldDefinitionInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.field_definitions.unarchive: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callUnarchiveFieldDefinition(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.field_definitions.update",
			Command:     "crm field-definitions update",
			Summary:     "Update Field Definition",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UpdateFieldDefinitionInput)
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
				request, ok := input.(*UpdateFieldDefinitionInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.field_definitions.update: expected *UpdateFieldDefinitionInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.field_definitions.update: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callUpdateFieldDefinition(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.field_schemas.get",
			Command:     "crm field-schemas get",
			Summary:     "Get Field Schema",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "object-type", WireName: "object_type", In: "path", Required: true},
				{Name: "with-archived", WireName: "with_archived", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetFieldSchemaInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.field_schemas.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"object-type":   {value: &input.ObjectType, required: true},
					"with-archived": {value: &input.WithArchived, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetFieldSchemaInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.field_schemas.get: expected *GetFieldSchemaInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.field_schemas.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetFieldSchemaOutput
				err := client.callGetFieldSchema(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.leads.claim",
			Command:     "crm leads claim",
			Summary:     "Claim Lead",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ClaimLeadInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.leads.claim: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ClaimLeadInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.leads.claim: expected *ClaimLeadInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.leads.claim: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callClaimLead(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.leads.convert",
			Command:     "crm leads convert",
			Summary:     "Convert Lead",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ConvertLeadInput)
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
				request, ok := input.(*ConvertLeadInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.leads.convert: expected *ConvertLeadInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.leads.convert: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callConvertLead(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.leads.get",
			Command:     "crm leads get",
			Summary:     "Get Lead",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetLeadInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.leads.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetLeadInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.leads.get: expected *GetLeadInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.leads.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetLeadOutput
				err := client.callGetLead(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.leads.list",
			Command:     "crm leads list",
			Summary:     "List Leads",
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
				{Name: "is-unassigned", WireName: "is_unassigned", In: "query", Required: false},
				{Name: "status", WireName: "status", In: "query", Required: false},
				{Name: "invalid-reason", WireName: "invalid_reason", In: "query", Required: false},
				{Name: "resolution", WireName: "resolution", In: "query", Required: false},
				{Name: "owner-id", WireName: "owner_id", In: "query", Required: false},
				{Name: "outlet-id", WireName: "outlet_id", In: "query", Required: false},
				{Name: "contact-id", WireName: "contact_id", In: "query", Required: false},
				{Name: "source-definition-id", WireName: "source_definition_id", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListLeadsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.leads.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":                 {value: &input.Page, required: false},
					"limit":                {value: &input.PageSize, required: false},
					"after":                {value: &input.After, required: false},
					"before":               {value: &input.Before, required: false},
					"total":                {value: &input.Total, required: false},
					"sort":                 {value: &input.SortBy, required: false},
					"is-unassigned":        {value: &input.IsUnassigned, required: false},
					"status":               {value: &input.Status, required: false},
					"invalid-reason":       {value: &input.InvalidReason, required: false},
					"resolution":           {value: &input.Resolution, required: false},
					"owner-id":             {value: &input.OwnerID, required: false},
					"outlet-id":            {value: &input.OutletID, required: false},
					"contact-id":           {value: &input.ContactID, required: false},
					"source-definition-id": {value: &input.SourceDefinitionID, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListLeadsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.leads.list: expected *ListLeadsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.leads.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListLeadsOutput
				err := client.callListLeads(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.leads.resolve_contact",
			Command:     "crm leads resolve-contact",
			Summary:     "Resolve Lead Contact",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ResolveLeadContactInput)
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
				request, ok := input.(*ResolveLeadContactInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.leads.resolve_contact: expected *ResolveLeadContactInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.leads.resolve_contact: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callResolveLeadContact(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.leads.update",
			Command:     "crm leads update",
			Summary:     "Update Lead",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UpdateLeadInput)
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
				request, ok := input.(*UpdateLeadInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.leads.update: expected *UpdateLeadInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.leads.update: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callUpdateLead(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.sales_pipelines.list",
			Command:     "crm sales-pipelines list",
			Summary:     "List Pipelines",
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
				{Name: "q", WireName: "q", In: "query", Required: false},
				{Name: "with-stages", WireName: "with_stages", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ListPipelinesInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.sales_pipelines.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":        {value: &input.Page, required: false},
					"limit":       {value: &input.PageSize, required: false},
					"after":       {value: &input.After, required: false},
					"before":      {value: &input.Before, required: false},
					"total":       {value: &input.Total, required: false},
					"sort":        {value: &input.SortBy, required: false},
					"filter":      {value: &input.Filter, required: false},
					"q":           {value: &input.Query, required: false},
					"with-stages": {value: &input.WithStages, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ListPipelinesInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.sales_pipelines.list: expected *ListPipelinesInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.sales_pipelines.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListPipelinesOutput
				err := client.callListPipelines(ctx, request, &output, &raw, opts)
				return raw, err
			},
			FilterFields: map[string][]string{
				"id":   {"EQ", "IN"},
				"name": {"EQ_FOLD", "CONTAINS_FOLD"},
			},
		},
		{
			PublicID:    "crm.segment_memberships.batch_add",
			Command:     "crm segment-memberships batch-add",
			Summary:     "Batch Add Segment Memberships",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(BatchInputBatchAddSegmentMembershipItem)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*BatchInputBatchAddSegmentMembershipItem)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segment_memberships.batch_add: expected *BatchInputBatchAddSegmentMembershipItem input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.segment_memberships.batch_add: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output BatchOutputSegmentMembershipAddResult
				err := client.callBatchAddSegmentMemberships(ctx, request, &output, &raw, opts)
				return raw, err
			},
			Batch: &CLIBatch{
				Verb:       "add",
				MaxItems:   100,
				ItemErrors: []string{"CRM_CONTACT_NOT_FOUND", "CRM_SEGMENT_KIND_MISMATCH", "CRM_SEGMENT_NOT_FOUND", "FORBIDDEN", "VALIDATION_FAILED"},
			},
		},
		{
			PublicID:    "crm.segment_memberships.batch_remove",
			Command:     "crm segment-memberships batch-remove",
			Summary:     "Batch Remove Segment Memberships",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(BatchInputBatchRemoveSegmentMembershipItem)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*BatchInputBatchRemoveSegmentMembershipItem)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segment_memberships.batch_remove: expected *BatchInputBatchRemoveSegmentMembershipItem input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.segment_memberships.batch_remove: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output BatchOutputSegmentMembershipRemoveResult
				err := client.callBatchRemoveSegmentMemberships(ctx, request, &output, &raw, opts)
				return raw, err
			},
			Batch: &CLIBatch{
				Verb:       "remove",
				MaxItems:   100,
				ItemErrors: []string{"CRM_CONTACT_NOT_FOUND", "CRM_SEGMENT_KIND_MISMATCH", "CRM_SEGMENT_NOT_FOUND", "FORBIDDEN", "VALIDATION_FAILED"},
			},
		},
		{
			PublicID:    "crm.segment_memberships.list",
			Command:     "crm segment-memberships list",
			Summary:     "Fetch Segment Memberships",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "segment-id", WireName: "segment_id", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchSegmentMembershipsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.segment_memberships.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":       {value: &input.Page, required: false},
					"limit":      {value: &input.PageSize, required: false},
					"after":      {value: &input.After, required: false},
					"before":     {value: &input.Before, required: false},
					"total":      {value: &input.Total, required: false},
					"segment-id": {value: &input.SegmentID, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchSegmentMembershipsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segment_memberships.list: expected *FetchSegmentMembershipsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.segment_memberships.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchSegmentMembershipsOutput
				err := client.callFetchSegmentMemberships(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.segment_snapshot_members.list",
			Command:     "crm segment-snapshot-members list",
			Summary:     "Fetch Segment Snapshot Members",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "snapshot-id", WireName: "snapshot_id", In: "path", Required: true},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchSegmentSnapshotMembersInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.segment_snapshot_members.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"snapshot-id": {value: &input.SnapshotID, required: true},
					"page":        {value: &input.Page, required: false},
					"limit":       {value: &input.PageSize, required: false},
					"after":       {value: &input.After, required: false},
					"before":      {value: &input.Before, required: false},
					"total":       {value: &input.Total, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchSegmentSnapshotMembersInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segment_snapshot_members.list: expected *FetchSegmentSnapshotMembersInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.segment_snapshot_members.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchSegmentSnapshotMembersOutput
				err := client.callFetchSegmentSnapshotMembers(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.segment_snapshots.create",
			Command:     "crm segment-snapshots create",
			Summary:     "Create Segment Snapshot",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateSegmentSnapshotInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateSegmentSnapshotInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segment_snapshots.create: expected *CreateSegmentSnapshotInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.segment_snapshots.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateSegmentSnapshot(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.segment_snapshots.get",
			Command:     "crm segment-snapshots get",
			Summary:     "Get Segment Snapshot",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "snapshot-id", WireName: "snapshot_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetSegmentSnapshotInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.segment_snapshots.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"snapshot-id": {value: &input.SnapshotID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetSegmentSnapshotInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segment_snapshots.get: expected *GetSegmentSnapshotInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.segment_snapshots.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetSegmentSnapshotOutput
				err := client.callGetSegmentSnapshot(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.segment_snapshots.list",
			Command:     "crm segment-snapshots list",
			Summary:     "Fetch Segment Snapshots",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "segment-id", WireName: "segment_id", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchSegmentSnapshotsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.segment_snapshots.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":       {value: &input.Page, required: false},
					"limit":      {value: &input.PageSize, required: false},
					"after":      {value: &input.After, required: false},
					"before":     {value: &input.Before, required: false},
					"total":      {value: &input.Total, required: false},
					"segment-id": {value: &input.SegmentID, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchSegmentSnapshotsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segment_snapshots.list: expected *FetchSegmentSnapshotsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.segment_snapshots.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchSegmentSnapshotsOutput
				err := client.callFetchSegmentSnapshots(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.segments.create",
			Command:     "crm segments create",
			Summary:     "Create Segment",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateSegmentInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateSegmentInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segments.create: expected *CreateSegmentInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.segments.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateSegment(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.segments.delete",
			Command:     "crm segments delete",
			Summary:     "Delete Segment",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "segment-id", WireName: "segment_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(DeleteSegmentInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.segments.delete: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"segment-id": {value: &input.SegmentID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*DeleteSegmentInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segments.delete: expected *DeleteSegmentInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.segments.delete: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callDeleteSegment(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.segments.get",
			Command:     "crm segments get",
			Summary:     "Get Segment",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "segment-id", WireName: "segment_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetSegmentInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.segments.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"segment-id": {value: &input.SegmentID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetSegmentInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segments.get: expected *GetSegmentInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.segments.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetSegmentOutput
				err := client.callGetSegment(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.segments.list",
			Command:     "crm segments list",
			Summary:     "Fetch Segments",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchSegmentsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.segments.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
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
				request, ok := input.(*FetchSegmentsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segments.list: expected *FetchSegmentsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.segments.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchSegmentsOutput
				err := client.callFetchSegments(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.segments.update",
			Command:     "crm segments update",
			Summary:     "Update Segment",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "none",
			Arguments: []CLIArgument{
				{Name: "segment-id", WireName: "segment_id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UpdateSegmentInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"segment-id": {value: &input.SegmentID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*UpdateSegmentInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.segments.update: expected *UpdateSegmentInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.segments.update: unexpected idempotency key")
				}
				var raw jsontext.Value
				err := client.callUpdateSegment(ctx, request, nil, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.tasks.cancel",
			Command:     "crm tasks cancel",
			Summary:     "Cancel Task",
			HasBody:     false,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CancelTaskInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.tasks.cancel: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CancelTaskInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.tasks.cancel: expected *CancelTaskInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.tasks.cancel: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCancelTask(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.tasks.complete",
			Command:     "crm tasks complete",
			Summary:     "Complete Task",
			HasBody:     false,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CompleteTaskInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.tasks.complete: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CompleteTaskInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.tasks.complete: expected *CompleteTaskInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.tasks.complete: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCompleteTask(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.tasks.create",
			Command:     "crm tasks create",
			Summary:     "Create Task",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateTaskInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateTaskInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.tasks.create: expected *CreateTaskInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.tasks.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callCreateTask(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.tasks.get",
			Command:     "crm tasks get",
			Summary:     "Task ID",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(TaskIDInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.tasks.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*TaskIDInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.tasks.get: expected *TaskIDInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.tasks.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetTaskOutput
				err := client.callTaskID(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.tasks.list",
			Command:     "crm tasks list",
			Summary:     "Fetch Tasks",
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
				{Name: "due-at[lt]", WireName: "due_at[lt]", In: "query", Required: false},
				{Name: "due-at[gt]", WireName: "due_at[gt]", In: "query", Required: false},
				{Name: "assignee-user-id", WireName: "assignee_user_id", In: "query", Required: false},
				{Name: "contact-id", WireName: "contact_id", In: "query", Required: false},
				{Name: "deal-id", WireName: "deal_id", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchTasksInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.tasks.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"page":             {value: &input.Page, required: false},
					"limit":            {value: &input.PageSize, required: false},
					"after":            {value: &input.After, required: false},
					"before":           {value: &input.Before, required: false},
					"total":            {value: &input.Total, required: false},
					"sort":             {value: &input.SortBy, required: false},
					"status":           {value: &input.Status, required: false},
					"due-at[lt]":       {value: &input.DueAtLT, required: false},
					"due-at[gt]":       {value: &input.DueAtGT, required: false},
					"assignee-user-id": {value: &input.AssigneeUserID, required: false},
					"contact-id":       {value: &input.ContactID, required: false},
					"deal-id":          {value: &input.DealID, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchTasksInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.tasks.list: expected *FetchTasksInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("crm.tasks.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchTasksOutput
				err := client.callFetchTasks(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.tasks.reopen",
			Command:     "crm tasks reopen",
			Summary:     "Reopen Task",
			HasBody:     false,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ReopenTaskInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("crm.tasks.reopen: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ReopenTaskInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.tasks.reopen: expected *ReopenTaskInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.tasks.reopen: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callReopenTask(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "crm.tasks.update",
			Command:     "crm tasks update",
			Summary:     "Update Task",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(UpdateTaskInput)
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
				request, ok := input.(*UpdateTaskInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("crm.tasks.update: expected *UpdateTaskInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("crm.tasks.update: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output KeyedAcknowledgment
				err := client.callUpdateTask(ctx, request, &output, &raw, opts)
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
