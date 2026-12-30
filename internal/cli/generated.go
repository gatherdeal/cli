package cli

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/gatherdeal/cli/contracts"
	"github.com/gatherdeal/cli/internal/auth"
	crmv1 "github.com/gatherdeal/cli/internal/generated/crm/v1"
	storagev1 "github.com/gatherdeal/cli/internal/generated/storage/v1"
	wa "github.com/gatherdeal/cli/internal/generated/whatsapp/v1"
	"github.com/gatherdeal/cli/internal/httpx"
	"github.com/gatherdeal/cli/internal/output"
	"github.com/gatherdeal/cli/internal/paging"
)

// RequiresPublishedOperationExclusion applies the CLI release policy to external
// writes: one that declares its preview gets a command. The named exceptions are
// the commands already present when the policy was adopted on 2026-11-21.
func RequiresPublishedOperationExclusion(op contracts.Operation) bool {
	if op.ReadOnly() || op.Effect.Interaction != "external" || op.ConfirmsPreview() {
		return false
	}
	switch op.PublicID {
	case "whatsapp.broadcasts.create",
		"whatsapp.broadcasts.resume",
		"whatsapp.broadcasts.start",
		"whatsapp.broadcasts.update",
		"whatsapp.message_templates.create",
		"whatsapp.message_templates.delete",
		"whatsapp.message_templates.replace",
		"whatsapp.messages.create":
		return false
	default:
		return true
	}
}

// Generated bindings own request encoding and dispatch. Existing presentations
// win by public ID so the same operation never acquires a second command.
func generatedCommands(existing []*Command) []*Command {
	bound := make(map[string]*Command)
	for _, c := range existing {
		if c.Operation != "" && c.Contract().ConfirmsPreview() {
			panic(c.Operation + ": the hand-written command has no preview flow")
		}
		bound[c.Operation] = c
	}
	var commands []*Command
	for _, b := range crmv1.CLIBindings() {
		if b.PublicID == "crm.contact_tag_groups.delete" {
			continue
		}
		if c := bound[b.PublicID]; c != nil {
			c.FilterFields = b.FilterFields
			continue
		}
		op := contracts.MustOperation(b.PublicID)
		var batch *batchSpec
		if b.Batch != nil {
			batch = &batchSpec{MaxItems: b.Batch.MaxItems}
		}
		var c *Command
		if op.ConfirmsPreview() && batch == nil {
			c = previewedCommand(b.Summary, crmOperation(b.PublicID), crmOperation(op.Elicitation.Preview))
		} else {
			c = generatedCommand(op, b.Summary, b.HasBody, b.Arguments, batch, b.Bind, (*crmv1.Client)(nil), crmConnect(b, op))
		}
		if c != nil {
			c.FilterFields = b.FilterFields
			commands = append(commands, c)
		}
	}
	for _, b := range wa.CLIBindings() {
		if bound[b.PublicID] != nil {
			continue
		}
		op := contracts.MustOperation(b.PublicID)
		var batch *batchSpec
		if b.Batch != nil {
			batch = &batchSpec{MaxItems: b.Batch.MaxItems}
		}
		var c *Command
		if op.ConfirmsPreview() && batch == nil {
			c = previewedCommand(b.Summary, waOperation(b.PublicID), waOperation(op.Elicitation.Preview))
		} else {
			c = generatedCommand(op, b.Summary, b.HasBody, b.Arguments, batch, b.Bind, (*wa.Client)(nil), waConnect(b, op))
		}
		if c != nil {
			commands = append(commands, c)
		}
	}
	for _, b := range storagev1.CLIBindings() {
		if bound[b.PublicID] != nil {
			continue
		}
		op := contracts.MustOperation(b.PublicID)
		if c := generatedCommand(op, b.Summary, b.HasBody, b.Arguments, nil, b.Bind, (*storagev1.Client)(nil), storageConnect(b, op)); c != nil {
			commands = append(commands, c)
		}
	}
	return append(append(append(commands, agenticCommands()...), appointmentCommands()...), identityCommands()...)
}

func crmConnect(b crmv1.CLIBinding, op contracts.Operation) func(*Invocation) (invokeInput, error) {
	return func(inv *Invocation) (invokeInput, error) {
		client, err := inv.contactsClient()
		if err != nil {
			return nil, err
		}
		outlet := selectedOutlet(inv)
		var opts []crmv1.RequestOption
		if requiresIfMatch(op.PublicID) {
			opts = append(opts, crmv1.WithIfMatch(inv.str("if-match")))
		}
		return func(ctx context.Context, input any, key string) (jsontext.Value, string, error) {
			return client.Invoke(ctx, b, input, outlet, key, !op.ReadOnly(), opts...)
		}, nil
	}
}

func waConnect(b wa.CLIBinding, op contracts.Operation) func(*Invocation) (invokeInput, error) {
	return func(inv *Invocation) (invokeInput, error) {
		client, err := inv.whatsappClient()
		if err != nil {
			return nil, err
		}
		outlet := selectedOutlet(inv)
		var opts []wa.RequestOption
		if requiresIfMatch(op.PublicID) {
			opts = append(opts, wa.WithIfMatch(inv.str("if-match")))
		}
		return func(ctx context.Context, input any, key string) (jsontext.Value, string, error) {
			return client.Invoke(ctx, b, input, outlet, key, !op.ReadOnly(), opts...)
		}, nil
	}
}

func storageConnect(b storagev1.CLIBinding, op contracts.Operation) func(*Invocation) (invokeInput, error) {
	return func(inv *Invocation) (invokeInput, error) {
		client, err := inv.storageClient()
		if err != nil {
			return nil, err
		}
		outlet := selectedOutlet(inv)
		return func(ctx context.Context, input any, key string) (jsontext.Value, string, error) {
			return client.Invoke(ctx, b, input, outlet, key, !op.ReadOnly())
		}, nil
	}
}

func crmOperation(id string) boundOperation {
	for _, b := range crmv1.CLIBindings() {
		if b.PublicID == id {
			op := contracts.MustOperation(id)
			return boundOperation{op, b.HasBody, bindingArguments(b.Arguments), b.Bind, crmConnect(b, op), requestSchemas()[id]}
		}
	}
	panic("missing generated binding: " + id)
}

func waOperation(id string) boundOperation {
	for _, b := range wa.CLIBindings() {
		if b.PublicID == id {
			op := contracts.MustOperation(id)
			return boundOperation{op, b.HasBody, bindingArguments(b.Arguments), b.Bind, waConnect(b, op), requestSchemas()[id]}
		}
	}
	panic("missing generated binding: " + id)
}

func bindingArguments[A ~struct {
	Name, WireName, In string
	Required           bool
}](args []A) []bindingArgument {
	out := make([]bindingArgument, len(args))
	for i, a := range args {
		out[i] = bindingArgument(a)
	}
	return out
}

func (inv *Invocation) generatedWriteKey(op contracts.Operation) (string, error) {
	if op.ReadOnly() {
		if op.Idempotency != contracts.IdempotencyKeyed {
			return "", nil
		}
		// A keyed read needs a key but no confirmation or recovery file.
		if !inv.isSet("idempotency-key") {
			return rand.Text(), nil
		}
		key := inv.str("idempotency-key")
		if !idempotencyKeyRE.MatchString(key) || inv.Env.redact().ContainsCredential(key) {
			return "", usageError("invalid --idempotency-key")
		}
		return key, nil
	}
	if err := inv.recordWriteKey(); err != nil {
		return "", err
	}
	return inv.Meta.Write.IdempotencyKey, nil
}

type bindingArgument struct {
	Name, WireName, In string
	Required           bool
}
type bindInput func(map[string]jsontext.Value, jsontext.Value) (any, error)

// invokeInput sends one bound request with the given idempotency key ("" for
// an unkeyed operation).
type invokeInput func(ctx context.Context, input any, key string) (jsontext.Value, string, error)

func generatedCommand[A ~struct {
	Name, WireName, In string
	Required           bool
}](op contracts.Operation, summary string, hasBody bool, args []A, batch *batchSpec, bind bindInput, client any, connect func(*Invocation) (invokeInput, error)) *Command {
	if RequiresPublishedOperationExclusion(op) {
		return nil
	}
	// Only previewedCommand may run such a write.
	if op.ConfirmsPreview() {
		panic(op.PublicID + ": no preview flow for this kind of command")
	}
	c := &Command{Operation: op.PublicID, Summary: strings.TrimSuffix(summary, ".") + ".", Network: true, Output: "json", Flags: append([]FlagSpec{}, targetFlags...)}
	// The server needs the sending agent's outlet to preview a sender.
	outletRequired := op.PublicID == "whatsapp.messages.preview_sender"
	if op.OutletScope == "filtered" {
		outlet := flagOutlet
		if !op.ReadOnly() {
			outlet.Usage = "Outlet id (UUID) within this access's approved write scope."
		}
		if outletRequired {
			outlet.Required, outlet.Usage = true, "Outlet id (UUID) of the sending agent."
		}
		c.Flags = append(c.Flags, outlet)
	}
	if op.Pagination != nil {
		c.Flags = append(c.Flags, pageFlags(op.PublicID, op.Pagination.ResultField)...)
	}
	params := make([]commandParameter, 0, len(args))
	for _, item := range args {
		a := bindingArgument(item)
		p := parameterFor(op, a)
		params = append(params, p)
		if a.In == "path" {
			c.Args = append(c.Args, ArgSpec{Name: a.Name, Usage: p.flag.Usage})
		} else if !p.shared {
			c.Flags = append(c.Flags, p.flag)
		}
	}
	if batch != nil {
		return batchCommand(c, op, *batch, params, bind, connect)
	}
	suppressionCreate := op.PublicID == "whatsapp.broadcast_suppressions.create"
	result := generatedResult(op, client, c)
	run := func(ctx context.Context, inv *Invocation) (any, error) {
		values, err := inv.bindingArguments(params)
		if err != nil {
			return nil, err
		}
		if outletRequired && !inv.isSet("outlet") {
			return nil, usageError("flag --outlet is required")
		}
		if inv.isSet("outlet") {
			if err := validateOutlet(inv); err != nil {
				return nil, err
			}
		}
		if op.Pagination != nil {
			if err := validatePaging(inv); err != nil {
				return nil, err
			}
			walk, _ := inv.walk()
			if inv.isSet("before") && (walk || inv.isSet("after") || inv.isSet("page")) {
				return nil, usageError("--before requires a single cursor page and cannot be combined with --after or --page")
			}
		}
		var body jsontext.Value
		var input any
		if suppressionCreate {
			to := inv.str("to")
			if strings.TrimSpace(to) == "" {
				return nil, usageError("flag --to is required")
			}
			input = &wa.CreateBroadcastSuppressionInput{To: to, Note: inv.str("note")}
		} else if hasBody {
			body, err = inv.commandBody(op.PublicID)
			if err != nil {
				return nil, err
			}
			if !op.ReadOnly() {
				if err := validateJSON(body, writeContracts()[op.PublicID].request); err != nil {
					return nil, usageError("invalid --input: %v", err)
				}
			}
		}
		if inv.Meta.Write != nil {
			if input == nil {
				input, err = bind(values, body)
				if err != nil {
					return nil, bindError(params, err)
				}
			}
			if hasBody {
				body, err = json.Marshal(input)
				if err != nil {
					return nil, usageError("cannot encode --input: %v", err)
				}
				if err := validateJSON(body, writeContracts()[op.PublicID].request); err != nil {
					if suppressionCreate {
						return nil, usageError("invalid suppression: %v", err)
					}
					return nil, usageError("invalid encoded --input: %v", err)
				}
			}
		}
		if inv.Meta.Write != nil && inv.Meta.Write.DryRun {
			if _, err := inv.resolveTarget(false); err != nil {
				return nil, err
			}
			return struct {
				Arguments map[string]jsontext.Value `json:"arguments,omitempty"`
				Body      jsontext.Value            `json:"body,omitempty"`
				Outlet    string                    `json:"outlet,omitempty"`
				IfMatch   string                    `json:"if_match,omitempty"`
			}{values, body, selectedOutlet(inv), inv.writeOptions(*c.Write).IfMatch}, nil
		}
		var invoke invokeInput
		call := func() (jsontext.Value, error) {
			bound := input
			if bound == nil {
				bound, err = bind(values, body)
				if err != nil {
					return nil, bindError(params, err)
				}
			}
			if invoke == nil {
				invoke, err = connect(inv)
				if err != nil {
					return nil, err
				}
			}
			key, err := inv.generatedWriteKey(op)
			if err != nil {
				return nil, err
			}
			raw, corr, err := invoke(ctx, bound, key)
			inv.Meta.CorrelationID = corr
			return raw, auth.Explain(err)
		}
		if op.Pagination != nil {
			return generatedList(ctx, inv, op.Pagination, values, call)
		}
		raw, err := call()
		if err != nil {
			return nil, err
		}
		if !op.ReadOnly() {
			if receipt := writeContracts()[op.PublicID].receipt; receipt != nil {
				if err := validateJSON(raw, receipt); err != nil {
					return nil, output.UnknownWriteOutcome(err)
				}
			}
		}
		if len(raw) == 0 {
			return nil, nil
		}
		if op.PublicID == groupGet {
			record, receipt, err := groupResult(raw, inv.Meta.CorrelationID)
			if err == nil && receipt.Status == wa.GroupRequestStatusUnknown {
				inv.Env.stderrf("%s\n", groupWarning)
			}
			if err == nil && receipt.Status == wa.GroupRequestStatusFailed {
				inv.Env.stderrf("%s\n", groupFailure(receipt))
			}
			return record, err
		}
		if result != "" {
			return httpx.ResultMember(raw, result, inv.Meta.CorrelationID)
		}
		return raw, nil
	}
	c.Run = run
	if op.ReadOnly() && op.Idempotency == contracts.IdempotencyKeyed {
		c.Flags = append(c.Flags, FlagSpec{Name: "idempotency-key", Kind: kindString, Usage: "Replay key of the request (default: a new one)."})
	}
	if !op.ReadOnly() {
		confirmation := ConfirmConfig
		if op.Effect.Interaction == "external" {
			confirmation = ConfirmSend
		}
		c.Write = &WritePolicy{Confirmation: confirmation, Preview: run}
		c.Flags = append(c.Flags, c.Write.flags(op)...)
	}
	if suppressionCreate {
		c.Flags = append(c.Flags,
			FlagSpec{Name: "to", Kind: kindString, Required: true, Usage: "Phone number to exclude from broadcast delivery."},
			FlagSpec{Name: "note", Kind: kindString, Usage: "Note recorded when the number is first added."},
		)
	} else if hasBody {
		c.addBodyFlags(op.PublicID)
	}
	return c
}

func (c *Command) addBodyFlags(id string) {
	input := flagInput
	input.Required = id != groupPreview
	c.Flags = append(c.Flags, input)
	if id == groupPreview {
		c.Flags = append(c.Flags, groupFlags...)
	}
}

func (inv *Invocation) commandBody(id string) (jsontext.Value, error) {
	if id == groupPreview {
		for _, f := range groupFlags {
			if inv.isSet(f.Name) {
				if inv.isSet("input") {
					return nil, usageError("use --input or group flags, not both")
				}
				return inv.groupBody()
			}
		}
	}
	raw, err := ReadBody[json.RawMessage](inv.str("input"), inv.Env.Stdin)
	if err != nil {
		return nil, err
	}
	if id == groupPreview {
		var in wa.PreviewCreateGroupRequestInput
		if err := json.Unmarshal(*raw, &in); err != nil {
			return nil, decodeError("--input", err)
		}
		if err := validateGroupInput(&in); err != nil {
			return nil, err
		}
	}
	return *raw, nil
}

func (inv *Invocation) bindingArguments(params []commandParameter) (map[string]jsontext.Value, error) {
	values := make(map[string]jsontext.Value)
	pos := 0
	for _, p := range params {
		var raw jsontext.Value
		if p.In == "path" {
			v := inv.Args[pos]
			pos++
			if p.uuid && !uuidRE.MatchString(v) {
				return nil, usageError("%s must be a UUID", p.Name)
			}
			raw, _ = json.Marshal(v)
		} else {
			if !inv.isSet(p.flag.Name) {
				if p.Required {
					return nil, usageError("flag --%s is required", p.flag.Name)
				}
				continue
			}
			if p.Required && p.uuid && !uuidRE.MatchString(inv.str(p.flag.Name)) {
				return nil, usageError("--%s must be a UUID", p.flag.Name)
			}
			switch {
			case p.flag.Kind == kindStrings:
				raw, _ = json.Marshal(inv.list(p.flag.Name))
			case p.flag.Kind == kindBool:
				raw = jsontext.Value(strconv.FormatBool(inv.boolean(p.flag.Name)))
			case p.flag.Kind == kindInt:
				raw = jsontext.Value(strconv.Itoa(inv.integer(p.flag.Name)))
			case p.jsonValue:
				raw = jsontext.Value(inv.str(p.flag.Name))
			default:
				raw, _ = json.Marshal(inv.str(p.flag.Name))
			}
		}
		values[p.Name] = raw
	}
	return values, nil
}

// bindError names the flag whose JSON a generated binder could not decode.
func bindError(params []commandParameter, err error) error {
	message := err.Error()
	for _, p := range params {
		if p.jsonValue && strings.HasPrefix(message, fmt.Sprintf("argument %q: ", p.Name)) {
			return decodeError("--"+p.flag.Name, err)
		}
	}
	if strings.HasPrefix(message, "JSON body: ") {
		return decodeError("--input", err)
	}
	return usageError("%v", err)
}

func selectedOutlet(inv *Invocation) string {
	if inv.isSet("outlet") {
		return inv.str("outlet")
	}
	return ""
}

// A get with one record or a paginated list supports --fields. Multi-field
// results (such as revision polling) retain their entire response.
func generatedResult(op contracts.Operation, client any, c *Command) string {
	if op.Method != http.MethodGet {
		return ""
	}
	method, ok := reflect.TypeOf(client).MethodByName(op.GoMethod)
	if !ok {
		panic("missing generated client method: " + op.GoMethod)
	}
	out := method.Type.Out(0).Elem()
	if out.NumField() != 1 {
		return ""
	}
	field := out.Field(0)
	t := field.Type
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return ""
	}
	if op.Pagination != nil {
		data, ok := t.FieldByName("Data")
		if !ok {
			panic("missing generated page data in " + op.GoMethod)
		}
		t = data.Type.Elem()
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
	}
	c.Record = reflect.Zero(t).Interface()
	name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
	return name
}

func generatedList(ctx context.Context, inv *Invocation, pg *contracts.Pagination, args map[string]jsontext.Value, call func() (jsontext.Value, error)) (any, error) {
	fetch := func() (items []json.RawMessage, info output.PageInfo, err error) {
		raw, err := call()
		if err != nil {
			return nil, info, err
		}
		member, err := httpx.ResultMember(raw, pg.ResultField, inv.Meta.CorrelationID)
		if err != nil {
			return nil, info, err
		}
		var page struct {
			output.PageInfo
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(member, &page); err != nil || page.Data == nil {
			return nil, info, httpx.ProtocolError(http.StatusOK, inv.Meta.CorrelationID, "invalid "+pg.ResultField+" page")
		}
		return page.Data, page.PageInfo, nil
	}
	walk, limit := inv.walk()
	if !walk {
		items, page, err := fetch()
		if err != nil {
			return nil, err
		}
		inv.Meta.PageInfo = &page
		return items, nil
	}
	size := inv.integer("page-size")
	if size == 0 {
		size = pg.MaxPageSize
	}
	args[pg.TotalParam] = jsontext.Value(`"none"`)
	r, err := paging.Walk(ctx, pg.ResultField, inv.str("after"), size, limit, func(_ context.Context, cursor string, size int) (paging.Page[json.RawMessage], error) {
		args[pg.AfterParam], _ = json.Marshal(cursor)
		args[pg.PageSizeParam] = jsontext.Value(strconv.Itoa(size))
		items, info, err := fetch()
		return paging.Page[json.RawMessage]{Items: items, HasNextPage: info.HasNextPage, NextCursor: info.NextCursor, CorrelationID: inv.Meta.CorrelationID}, err
	})
	if err != nil {
		return nil, err
	}
	inv.Meta.PageInfo = &output.PageInfo{HasNextPage: r.Truncated, NextCursor: r.NextCursor, HasPrevPage: inv.isSet("after")}
	return r.Items, nil
}
