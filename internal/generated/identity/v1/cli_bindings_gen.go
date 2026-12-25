// Code generated automatically. DO NOT EDIT.
// Contract: identity v1, bundle digest sha256:70c381b90ad218179e6ff3c9dfeedd8579ac380342aa13079488b50465781c48.
package identityv1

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
			PublicID:    "identity.organizations.opening_days.get",
			Command:     "identity organizations opening-days get",
			Summary:     "Fetch Organization Opening Days",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "from", WireName: "from", In: "query", Required: true},
				{Name: "to", WireName: "to", In: "query", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchOrganizationOpeningDaysInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("identity.organizations.opening_days.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":   {value: &input.OrganizationID, required: true},
					"from": {value: &input.From, required: true},
					"to":   {value: &input.To, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchOrganizationOpeningDaysInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("identity.organizations.opening_days.get: expected *FetchOrganizationOpeningDaysInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("identity.organizations.opening_days.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchOpeningDaysOutput
				err := client.callFetchOrganizationOpeningDays(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "identity.outlets.get",
			Command:     "identity outlets get",
			Summary:     "Fetch Outlet By ID",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "with-owner", WireName: "with_owner", In: "query", Required: false},
				{Name: "with-organization", WireName: "with_organization", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchOutletByIDInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("identity.outlets.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":                {value: &input.IDOrCode, required: true},
					"with-owner":        {value: &input.WithOwner, required: false},
					"with-organization": {value: &input.WithOrganization, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchOutletByIDInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("identity.outlets.get: expected *FetchOutletByIDInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("identity.outlets.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchOutletByIDOutput
				err := client.callFetchOutletByID(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "identity.outlets.list",
			Command:     "identity outlets list",
			Summary:     "Fetch Outlets",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "organization-id", WireName: "organization_id", In: "query", Required: false},
				{Name: "id", WireName: "id", In: "query", Required: false},
				{Name: "name", WireName: "name", In: "query", Required: false},
				{Name: "code", WireName: "code", In: "query", Required: false},
				{Name: "is-master", WireName: "is_master", In: "query", Required: false},
				{Name: "with-owner", WireName: "with_owner", In: "query", Required: false},
				{Name: "with-organization", WireName: "with_organization", In: "query", Required: false},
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
				input := new(FetchOutletsInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("identity.outlets.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"organization-id":   {value: &input.OrganizationID, required: false},
					"id":                {value: &input.IDs, required: false},
					"name":              {value: &input.Name, required: false},
					"code":              {value: &input.Codes, required: false},
					"is-master":         {value: &input.IsMaster, required: false},
					"with-owner":        {value: &input.WithOwner, required: false},
					"with-organization": {value: &input.WithOrganization, required: false},
					"q":                 {value: &input.SearchTerm, required: false},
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
				request, ok := input.(*FetchOutletsInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("identity.outlets.list: expected *FetchOutletsInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("identity.outlets.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchOutletsOutput
				err := client.callFetchOutlets(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "identity.outlets.opening_days.get",
			Command:     "identity outlets opening-days get",
			Summary:     "Fetch Outlet Opening Days",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "from", WireName: "from", In: "query", Required: true},
				{Name: "to", WireName: "to", In: "query", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchOutletOpeningDaysInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("identity.outlets.opening_days.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":   {value: &input.OutletID, required: true},
					"from": {value: &input.From, required: true},
					"to":   {value: &input.To, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchOutletOpeningDaysInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("identity.outlets.opening_days.get: expected *FetchOutletOpeningDaysInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("identity.outlets.opening_days.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output FetchOpeningDaysOutput
				err := client.callFetchOutletOpeningDays(ctx, request, &output, &raw, opts)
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
