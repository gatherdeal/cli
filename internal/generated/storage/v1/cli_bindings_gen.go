// Code generated automatically. DO NOT EDIT.
// Contract: storage v1, bundle digest sha256:9646886aca3fbddaab247796ed1c8261deb4616e82fa514984d8ff3228fcd98e.
package storagev1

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
			PublicID:    "storage.files.read",
			Command:     "storage files read",
			Summary:     "Read Public Files",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "safe",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(ReadPublicFilesInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*ReadPublicFilesInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("storage.files.read: expected *ReadPublicFilesInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("storage.files.read: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ReadFilesOutput
				err := client.callReadPublicFiles(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "storage.files.upload",
			Command:     "storage files upload",
			Summary:     "Create File Upload",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateFileUploadInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateFileUploadInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("storage.files.upload: expected *CreateFileUploadInput input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("storage.files.upload: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output CreateFileUploadOutput
				err := client.callCreateFileUpload(ctx, request, &output, &raw, opts)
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
