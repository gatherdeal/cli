package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/gatherdeal/cli/contracts"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

const componentPrefix = "#/components/schemas/"

// requestSchemas holds the JSON request body schema of each operation as one
// self-contained document. `commands` publishes it and writes are validated
// against it.
var requestSchemas = sync.OnceValue(func() map[string]map[string]any {
	index := map[string]map[string]any{}
	m, err := contracts.Load()
	if err != nil {
		panic(err)
	}
	for _, bundle := range m.Bundles {
		data, err := bundle.OpenAPI()
		if err != nil {
			panic(err)
		}
		var doc struct {
			Paths map[string]map[string]struct {
				ID          string `json:"x-gd-public-id"`
				RequestBody struct {
					Content map[string]struct{ Schema map[string]any }
				}
			}
			Components struct{ Schemas map[string]any }
		}
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		if err := decoder.Decode(&doc); err != nil {
			panic(err)
		}
		for _, path := range doc.Paths {
			for _, route := range path {
				if schema := route.RequestBody.Content["application/json"].Schema; schema != nil {
					index[route.ID] = standalone(schema, doc.Components.Schemas)
				}
			}
		}
	}
	return index
})

// standalone copies schema with the components it references under $defs, so
// that it reads and validates without the contract document.
func standalone(schema, components map[string]any) map[string]any {
	defs := map[string]any{}
	var local func(any) any
	local = func(v any) any {
		switch v := v.(type) {
		case map[string]any:
			out := make(map[string]any, len(v))
			for key, member := range v {
				out[key] = local(member)
			}
			return out
		case []any:
			out := make([]any, len(v))
			for i, item := range v {
				out[i] = local(item)
			}
			return out
		case string:
			// $ref values and discriminator mappings.
			if name, ok := strings.CutPrefix(v, componentPrefix); ok {
				if _, seen := defs[name]; !seen {
					defs[name] = nil // ends recursive schemas
					defs[name] = local(components[name])
				}
				return "#/$defs/" + name
			}
		}
		return v
	}
	// A body that is one component is that component, not a reference to it.
	if ref, ok := schema["$ref"].(string); ok && len(schema) == 1 {
		schema = components[strings.TrimPrefix(ref, componentPrefix)].(map[string]any)
	}
	root := local(schema).(map[string]any)
	if len(defs) > 0 {
		root["$defs"] = defs
	}
	return root
}

// Use the route's request and success schemas, including envelope allOf
// and nested variant refs. The receipt is the schema of the operation's one
// declared 2xx response (200, 201 or 202); a 204 has no receipt schema.
type writeSchemas struct{ request, receipt *jsonschema.Schema }

var writeContracts = sync.OnceValue(func() map[string]writeSchemas {
	index := map[string]writeSchemas{}
	m, err := contracts.Load()
	if err != nil {
		panic(err)
	}
	for _, bundle := range m.Bundles {
		data, err := bundle.OpenAPI()
		if err != nil {
			panic(err)
		}
		type media struct {
			Schema struct {
				Ref string `json:"$ref"`
			} `json:"schema"`
		}
		type payload struct{ Content map[string]media }
		var routes struct {
			Paths map[string]map[string]struct {
				ID        string `json:"x-gd-public-id"`
				Responses map[string]payload
			}
		}
		if err := json.Unmarshal(data, &routes); err != nil {
			panic(err)
		}
		compiler := jsonschema.NewCompiler()
		compiler.DefaultDraft(jsonschema.Draft2020)
		compiler.AssertFormat()
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			panic(err)
		}
		location := "file:///" + bundle.Contract
		if err := compiler.AddResource(location, doc); err != nil {
			panic(err)
		}
		// A schema is a component reference or, for batch envelopes, written
		// in place; pointer locates the in-place schema in the document.
		compile := func(p payload, pointer string) *jsonschema.Schema {
			m, ok := p.Content["application/json"]
			if !ok {
				return nil
			}
			if m.Schema.Ref != "" {
				return compiler.MustCompile(location + m.Schema.Ref)
			}
			return compiler.MustCompile(location + "#" + pointer + "/content/application~1json/schema")
		}
		for name, path := range routes.Paths {
			for method, route := range path {
				if contracts.MustOperation(route.ID).ReadOnly() {
					continue
				}
				var request *jsonschema.Schema
				if schema := requestSchemas()[route.ID]; schema != nil {
					own := "file:///" + route.ID
					if err := compiler.AddResource(own, schema); err != nil {
						panic(err)
					}
					request = compiler.MustCompile(own)
				}
				at := "/paths/" + strings.NewReplacer("~", "~0", "/", "~1").Replace(name) + "/" + method
				status := successStatus(route.ID, route.Responses)
				index[route.ID] = writeSchemas{request, compile(route.Responses[status], at+"/responses/"+status)}
			}
		}
	}
	return index
})

// successStatus returns the status of the operation's single declared 2xx response.
func successStatus[P any](id string, responses map[string]P) string {
	var found []string
	for status := range responses {
		if len(status) == 3 && status[0] == '2' {
			found = append(found, status)
		}
	}
	if len(found) != 1 {
		panic(fmt.Sprintf("contracts: %s declares %d success responses %v, want 1", id, len(found), found))
	}
	return found[0]
}

// validateJSON reports schema violations on one line, as
// "<location>: <problem>; <location>: <problem>". Alternatives follow their
// "oneOf" or "anyOf" problem in parentheses, separated by "|".
func validateJSON(raw []byte, schema *jsonschema.Schema) error {
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	err = schema.Validate(value)
	var invalid *jsonschema.ValidationError
	if !errors.As(err, &invalid) {
		return err
	}
	return errors.New(describeViolation(invalid))
}

func describeViolation(e *jsonschema.ValidationError) string {
	causes := make([]string, len(e.Causes))
	for i, cause := range e.Causes {
		causes[i] = describeViolation(cause)
	}
	alternatives := false
	switch e.ErrorKind.(type) {
	case *kind.OneOf, *kind.AnyOf:
		alternatives = true
	}
	if len(causes) > 0 && !alternatives {
		return strings.Join(causes, "; ")
	}
	// The library words a problem only for a node without causes.
	alone := *e
	alone.Causes = nil
	problem := "/" + strings.Join(e.InstanceLocation, "/") + ": " + alone.BasicOutput().Error.String()
	if len(causes) > 0 {
		problem += " (" + strings.Join(causes, " | ") + ")"
	}
	return problem
}
