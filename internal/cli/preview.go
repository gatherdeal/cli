package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // Times are shown in the zone the preview names, on every platform.

	"github.com/gatherdeal/cli/contracts"
	"github.com/gatherdeal/cli/internal/auth"
	"github.com/gatherdeal/cli/internal/output"
)

// Members of a preview's answer.
const (
	previewReview      = "review"
	previewWriteInputs = "write_inputs"
	previewTerms       = "terms"
	previewLabels      = "labels"
	previewFindings    = "findings"

	inputDigest = "expected_review_digest"
)

const (
	codePreviewBlocked = "CLI_PREVIEW_BLOCKED"
	codeReviewChanged  = "REVIEW_CHANGED"
)

// boundOperation is one generated binding with its request body schema.
type boundOperation struct {
	op      contracts.Operation
	hasBody bool
	args    []bindingArgument
	bind    bindInput
	connect func(*Invocation) (invokeInput, error)
	schema  map[string]any
}

// previewedCommand is the command of a write that declares a preview. It takes
// the caller's inputs of the preview, shows the preview, asks, and writes those
// inputs with the preview's write_inputs.
func previewedCommand(summary string, write, preview boundOperation) *Command {
	op := write.op
	if requiresIfMatch(op.PublicID) {
		panic(op.PublicID + ": the preview flow has no --if-match")
	}
	caller := op.Elicitation.CallerInputs
	c := &Command{Operation: op.PublicID, Summary: strings.TrimSuffix(summary, ".") + ".", Network: true, Output: "json", Flags: append([]FlagSpec{}, targetFlags...)}
	if op.OutletScope == "filtered" {
		outlet := flagOutlet
		outlet.Usage = "Outlet id (UUID) within this access's approved write scope."
		c.Flags = append(c.Flags, outlet)
	}
	var params []commandParameter
	for _, a := range preview.args {
		if !slices.Contains(caller, a.WireName) {
			continue
		}
		p := parameterFor(preview.op, a)
		params = append(params, p)
		if a.In == "path" {
			c.Args = append(c.Args, ArgSpec{Name: a.Name, Usage: p.flag.Usage})
		} else {
			c.Flags = append(c.Flags, p.flag)
		}
	}
	if preview.hasBody {
		c.inputSchema = preview.schema
	}

	confirmation := ConfirmConfig
	if requiresSend(op) {
		confirmation = ConfirmSend
	}
	policy := &WritePolicy{Confirmation: confirmation}
	policy.reviewed = func(ctx context.Context, inv *Invocation) (any, error) {
		opts := inv.writeOptions(*policy)
		// Check the write flags before any request. The confirmation itself
		// may still come from the question below.
		var required *output.Error
		if err := PrepareWrite(op, *policy, opts, &inv.Meta, inv.Env.redact()); err != nil &&
			(!errors.As(err, &required) || required.Code != output.CodeWriteConfirmationRequired) {
			return nil, err
		}
		values, err := inv.bindingArguments(params)
		if err != nil {
			return nil, err
		}
		if inv.isSet("outlet") {
			if err := validateOutlet(inv); err != nil {
				return nil, err
			}
		}
		body := map[string]jsontext.Value{}
		if preview.hasBody {
			raw, err := inv.commandBody(preview.op.PublicID)
			if err != nil {
				return nil, err
			}
			if err := json.Unmarshal(raw, &body); err != nil {
				return nil, usageError("--input must be a JSON object")
			}
			for name := range body {
				if !slices.Contains(caller, name) {
					return nil, usageError("invalid --input: member %q is not accepted by this command", name)
				}
			}
		}

		var previewBody jsontext.Value
		if preview.hasBody {
			previewBody, _ = json.Marshal(body)
		}
		previewInput, err := preview.bind(values, previewBody)
		if err != nil {
			return nil, bindError(params, err)
		}
		ask, err := preview.connect(inv)
		if err != nil {
			return nil, err
		}
		answer, correlation, err := ask(ctx, previewInput, "")
		inv.Meta.CorrelationID = correlation
		if err != nil {
			return nil, auth.Explain(err)
		}
		protocol := func(reason string) error {
			return output.Errorf(output.ExitUnclassified, output.CodeProtocol, "the preview %s; nothing was changed", reason)
		}
		var shown map[string]jsontext.Value
		var findings []struct {
			Code        string `json:"code"`
			Enforcement string `json:"enforcement"`
		}
		if json.Unmarshal(answer, &shown) != nil ||
			shown[previewFindings] != nil && json.Unmarshal(shown[previewFindings], &findings) != nil {
			return nil, protocol("answer cannot be read")
		}
		if op.PublicID == groupCreate {
			if !inv.printGroupPreview(answer) {
				return nil, protocol("has an incomplete group review")
			}
		} else {
			inv.printPreview(shown)
		}
		var stopped []string
		for _, f := range findings {
			if f.Enforcement != "notify" && f.Enforcement != "allow" {
				stopped = append(stopped, f.Code+" ("+f.Enforcement+")")
			}
		}
		result := answer
		if len(stopped) > 0 {
			return result, output.Errorf(output.ExitConflict, codePreviewBlocked,
				"this cannot be done from the CLI: %s; nothing was changed", strings.Join(stopped, ", "))
		}
		if len(objectMembers(shown[previewReview])) == 0 {
			return nil, protocol("has no review")
		}

		// The write is the caller's inputs and the preview's write_inputs.
		given := maps.Clone(body)
		writeValues := map[string]jsontext.Value{}
		for _, p := range params {
			value := values[p.Name]
			if value == nil {
				continue
			}
			given[p.WireName] = value
			for _, a := range write.args {
				if a.In == p.In && a.WireName == p.WireName {
					writeValues[a.Name] = value
				}
			}
		}
		members, reason := writeMembers(shown[previewWriteInputs], write, given)
		if reason != "" {
			return nil, protocol(reason)
		}
		maps.Copy(members, body)
		writeBody, _ := json.Marshal(members)
		input, err := write.bind(writeValues, writeBody)
		if err != nil {
			return nil, protocol("does not fit the write: " + err.Error())
		}
		if schema := writeContracts()[op.PublicID].request; schema != nil {
			encoded, err := json.Marshal(input)
			if err == nil {
				err = validateJSON(encoded, schema)
			}
			if err != nil {
				return nil, protocol("does not fit the write: " + err.Error())
			}
		}
		if opts.DryRun {
			return result, nil
		}
		if !opts.Confirmed {
			refused := output.Errorf(output.ExitActionRequired, output.CodeWriteConfirmationRequired,
				"execution requires --%s; nothing was changed", policy.Confirmation)
			if !inv.Env.Interactive {
				return result, refused
			}
			// An interrupt must not wait for the answer.
			answered := make(chan bool, 1)
			go func() { answered <- inv.Env.confirm("Continue? [y/N] ") }()
			var yes bool
			select {
			case <-ctx.Done():
			case yes = <-answered:
			}
			if ctx.Err() != nil {
				return result, output.Errorf(output.ExitInterrupted, output.CodeInterrupted, "interrupted; nothing was changed")
			}
			if !yes {
				refused.Message = "not confirmed; nothing was changed"
				return result, refused
			}
			opts.Confirmed = true
		}
		if err := PrepareWrite(op, *policy, opts, &inv.Meta, inv.Env.redact()); err != nil {
			return nil, err
		}
		send, err := write.connect(inv)
		if err != nil {
			return nil, err
		}
		key, err := inv.generatedWriteKey(op)
		if err != nil {
			return nil, err
		}
		raw, correlation, err := send(ctx, input, key)
		inv.Meta.CorrelationID = correlation
		if err == nil {
			if receipt := writeContracts()[op.PublicID].receipt; receipt != nil {
				if invalid := validateJSON(raw, receipt); invalid != nil {
					err = output.UnknownWriteOutcome(invalid)
				}
			}
		}
		if err != nil {
			return nil, previewedWriteError(auth.Explain(err), key, op.PublicID)
		}
		if op.PublicID == groupCreate {
			return inv.awaitGroupRequest(ctx, raw)
		}
		if len(raw) == 0 {
			return nil, nil
		}
		return raw, nil
	}
	c.Write = policy
	c.Run = policy.reviewed
	c.Flags = append(c.Flags, policy.flags(op)...)
	if preview.hasBody {
		c.addBodyFlags(preview.op.PublicID)
	}
	if op.PublicID == groupCreate {
		c.Flags = append(c.Flags,
			FlagSpec{Name: "no-wait", Kind: kindBool, Usage: "Return the receipt immediately. Check later with whatsapp group-requests get."})
	}
	return c
}

// previewedWriteError adds what to do next to a failed write. The CLI never
// previews and writes again by itself.
func previewedWriteError(err error, key, operation string) error {
	var e *output.Error
	if !errors.As(err, &e) {
		return err
	}
	switch {
	case e.Code == codeReviewChanged:
		e.Hint = "The details changed since the preview, so nothing was written. Run the command again to see the new preview."
	case key != "" && (e.Code == output.CodeWriteOutcomeUnknown || e.Exit == output.ExitUnavailable):
		if operation == groupCreate {
			e.Hint = groupWarning + " It is safe to repeat the same request with --idempotency-key " + key + "."
			break
		}
		e.Hint = "Read the record before doing anything else. A repeat with --idempotency-key " + key +
			" never acts twice, but may answer with a conflict because the preview has changed."
	}
	return err
}

// writeMembers checks the preview's write_inputs against the declaration and
// the caller's inputs; reason says why they cannot be used.
func writeMembers(raw jsontext.Value, write boundOperation, given map[string]jsontext.Value) (members map[string]jsontext.Value, reason string) {
	if raw.Kind() != '{' || json.Unmarshal(raw, &members) != nil {
		return nil, "has no write_inputs"
	}
	declared := write.op.Elicitation.WriteInputs
	for _, name := range slices.Sorted(maps.Keys(members)) {
		switch {
		case !slices.Contains(declared, name):
			return nil, "adds the undeclared write input " + strconv.Quote(name)
		case given[name] != nil:
			return nil, "repeats your input " + strconv.Quote(name)
		case members[name].Kind() == 'n':
			return nil, "has a null write input " + strconv.Quote(name)
		}
	}
	required, _ := write.schema["required"].([]any)
	for _, name := range declared {
		if _, ok := members[name]; !ok && (name == inputDigest || slices.Contains(required, any(name))) {
			return nil, "lacks the write input " + strconv.Quote(name)
		}
	}
	var digest string
	if json.Unmarshal(members[inputDigest], &digest) != nil || digest == "" {
		return nil, "has no " + inputDigest
	}
	return members, ""
}

type jsonMember struct {
	name  string
	value jsontext.Value
}

// objectMembers lists the members of a JSON object in wire order; nil for any
// other value.
func objectMembers(raw jsontext.Value) []jsonMember {
	if raw.Kind() != '{' {
		return nil
	}
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	if _, err := decoder.ReadToken(); err != nil {
		return nil
	}
	var out []jsonMember
	for decoder.PeekKind() == '"' {
		token, err := decoder.ReadToken()
		if err != nil {
			return nil
		}
		name := token.String()
		value, err := decoder.ReadValue()
		if err != nil {
			return nil
		}
		out = append(out, jsonMember{name, value.Clone()})
	}
	return out
}

// printPreview writes the preview to stderr as readable lines. Times are shown
// in the review's time_zone, when it names one.
func (inv *Invocation) printPreview(shown map[string]jsontext.Value) {
	p := previewPrinter{inv: inv, names: map[string]string{}}
	// Labels are either facts of their own or names of ids in the review.
	var names []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if json.Unmarshal(shown[previewLabels], &names) == nil {
		for _, n := range names {
			p.names[n.ID] = n.Name
		}
	}
	for _, m := range objectMembers(shown[previewReview]) {
		var name string
		if m.name == "time_zone" && json.Unmarshal(m.value, &name) == nil && name != "" && name != "Local" {
			p.zone, _ = time.LoadLocation(name)
		}
	}
	inv.Env.stderrf("Preview:\n")
	for _, m := range append(objectMembers(shown[previewLabels]), objectMembers(shown[previewReview])...) {
		p.print("  ", factName(m.name), m.value)
	}
	if terms := shown[previewTerms]; terms != nil && terms.Kind() != 'n' {
		p.print("  ", "Terms", terms)
	}
	var findings []jsontext.Value
	_ = json.Unmarshal(shown[previewFindings], &findings)
	for _, finding := range findings {
		p.print("  ", "Finding", finding)
	}
}

type previewPrinter struct {
	inv   *Invocation
	zone  *time.Location
	names map[string]string // by id
}

func factName(name string) string {
	name = strings.ReplaceAll(name, "_", " ")
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

func (p previewPrinter) print(indent, label string, value jsontext.Value) {
	switch value.Kind() {
	case '{':
		if members := objectMembers(value); len(members) > 0 {
			p.inv.Env.stderrf("%s%s:\n", indent, p.line(label))
			for _, m := range members {
				p.print(indent+"  ", factName(m.name), m.value)
			}
			return
		}
	case '[':
		var items []jsontext.Value
		if json.Unmarshal(value, &items) == nil && len(items) > 0 {
			p.inv.Env.stderrf("%s%s:\n", indent, p.line(label))
			for i, item := range items {
				p.print(indent+"  ", strconv.Itoa(i+1), item)
			}
			return
		}
	}
	p.inv.Env.stderrf("%s%s: %s\n", indent, p.line(label), p.line(p.scalar(value)))
}

// line keeps a server value on one line, so that it cannot pose as another.
func (p previewPrinter) line(s string) string { return strings.Join(strings.Fields(s), " ") }

func (p previewPrinter) scalar(value jsontext.Value) string {
	switch value.Kind() {
	case 'n', '{', '[':
		return "none"
	case 't':
		return "yes"
	case 'f':
		return "no"
	case '"':
		var s string
		_ = json.Unmarshal(value, &s)
		if name := p.names[s]; name != "" {
			return name + " (" + s + ")"
		}
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return s
		}
		if p.zone != nil {
			return t.In(p.zone).Format("2006-01-02 15:04 -07:00") + " (" + p.zone.String() + ")"
		}
		return t.Format("2006-01-02 15:04 Z07:00")
	}
	return string(value)
}
