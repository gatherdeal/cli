package cli

import (
	"encoding/json"
	"encoding/json/jsontext"
	"strings"
	"testing"

	"github.com/gatherdeal/cli/contracts"
	agenticv1 "github.com/gatherdeal/cli/internal/generated/agentic/v1"
	appointmentv1 "github.com/gatherdeal/cli/internal/generated/appointment/v1"
	crmv1 "github.com/gatherdeal/cli/internal/generated/crm/v1"
	identityv1 "github.com/gatherdeal/cli/internal/generated/identity/v1"
	wa "github.com/gatherdeal/cli/internal/generated/whatsapp/v1"
)

// Every generated parameter accepts a value given as a flag.
func TestGeneratedParametersBind(t *testing.T) {
	check := func(id string, args []bindingArgument, bind bindInput) {
		op := contracts.MustOperation(id)
		command := &Command{}
		if op.Pagination != nil {
			command.Flags = pageFlags(id, op.Pagination.ResultField)
		}
		var params []commandParameter
		var line []string
		for _, a := range args {
			p := parameterFor(op, a)
			// The pager sets the other shared parameters itself.
			if p.shared && p.flag.Name != "page" && p.flag.Name != "page-size" {
				continue
			}
			params = append(params, p)
			value := "11111111-1111-4111-8111-111111111111"
			switch format := parameterIndex()[id][a.In+"/"+a.WireName].Schema.Format; {
			case p.flag.Name == "lang":
				value = "en"
			case len(p.flag.Values) > 0:
				value = p.flag.Values[0]
			case p.flag.Kind == kindInt:
				value = "3"
			case p.flag.Kind == kindBool:
				value = "true"
			case p.jsonValue:
				value = "{}"
				if kind, _ := schemaType(parameterIndex()[id][a.In+"/"+a.WireName].Schema.Type); kind == "array" {
					value = "[]"
				}
			case format == "date-time":
				value = "2026-01-02T03:04:05Z"
			case format == "date":
				value = "2026-01-02"
			}
			if a.In == "path" {
				command.Args = append(command.Args, ArgSpec{Name: a.Name})
				line = append(line, value)
				continue
			}
			if !p.shared {
				command.Flags = append(command.Flags, p.flag)
			}
			line = append(line, "--"+p.flag.Name+"="+value)
		}
		inv, err := parse(&Env{}, command, line, false)
		if err != nil {
			t.Errorf("%s: %v", id, err)
			return
		}
		values, err := inv.bindingArguments(params)
		if err != nil {
			t.Errorf("%s: %v", id, err)
			return
		}
		if _, err := bind(values, jsontext.Value(`{}`)); err != nil && strings.HasPrefix(err.Error(), "argument ") {
			t.Errorf("%s: %v", id, err)
		}
	}
	for _, b := range agenticv1.CLIBindings() {
		check(b.PublicID, bindingArguments(b.Arguments), b.Bind)
	}
	for _, b := range appointmentv1.CLIBindings() {
		check(b.PublicID, bindingArguments(b.Arguments), b.Bind)
	}
	for _, b := range crmv1.CLIBindings() {
		check(b.PublicID, bindingArguments(b.Arguments), b.Bind)
	}
	for _, b := range identityv1.CLIBindings() {
		check(b.PublicID, bindingArguments(b.Arguments), b.Bind)
	}
	for _, b := range wa.CLIBindings() {
		check(b.PublicID, bindingArguments(b.Arguments), b.Bind)
	}
}

// A false that the caller typed is sent; an omitted one stays omitted.
func TestBookingConfirmationChoiceIsSent(t *testing.T) {
	for _, id := range []string{"appointment.bookings.preview_create", "appointment.bookings.create"} {
		for body, want := range map[string]string{
			`{"is_confirmed_immediately":true}`:  `"is_confirmed_immediately":true`,
			`{"is_confirmed_immediately":false}`: `"is_confirmed_immediately":false`,
			`{"is_waitlist_accepted":true}`:      "",
		} {
			input, err := appointmentOperation(id).bind(nil, jsontext.Value(`{"destination":{"kind":"on_demand","offering_id":"11111111-1111-4111-8111-111111111111","start_at":"2027-01-05T10:00:00+08:00","duration_minutes":60},`+strings.TrimPrefix(body, "{")))
			if err != nil {
				t.Fatal(err)
			}
			sent, err := json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
			if want == "" && strings.Contains(string(sent), "is_confirmed_immediately") || !strings.Contains(string(sent), want) {
				t.Errorf("%s %s: sent %s", id, body, sent)
			}
		}
	}
}
