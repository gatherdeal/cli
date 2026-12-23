package contracts

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestMultipleBundlesAndSafety(t *testing.T) {
	raw := []byte(`{"format_version":2,"bundles":[{"service":"crm","version":"v1","operations":[{"public_id":"crm.contacts.list","effect":{"mutation":"none","interaction":"closed","risks":[]},"permissions":{"allOf":["crm.contact.read"]},"outlet_scope":"filtered","idempotency":"safe"}]},{"service":"identity","version":"v1","operations":[{"public_id":"identity.outlets.list","permissions":{"allOf":[]}}]},{"service":"whatsapp","version":"v1","operations":[{"public_id":"whatsapp.messages.create","effect":{"mutation":"additive","interaction":"external","risks":["external_communication"]},"permissions":{"anyOf":["whatsapp.message_template.read","whatsapp.message.send","whatsapp.message_template.read"]},"outlet_scope":"filtered","idempotency":"keyed"}]}]}`)
	m, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	read, ok := m.Operation("crm.contacts.list")
	if !ok || !read.ReadOnly() || len(read.Permissions.Any()) != 0 || !slices.Equal(read.Permissions.All(), []string{"crm.contact.read"}) {
		t.Fatalf("%+v", read)
	}
	write, ok := m.Operation("whatsapp.messages.create")
	if !ok || write.ReadOnly() || write.Idempotency != IdempotencyKeyed || write.OutletScope != "filtered" ||
		len(write.Permissions.All()) != 0 || !slices.Equal(write.Permissions.Any(), []string{"whatsapp.message.send", "whatsapp.message_template.read"}) ||
		write.Effect.Risks[0] != "external_communication" {
		t.Fatalf("%+v", write)
	}
	if outlets, ok := m.Operation("identity.outlets.list"); !ok || outlets.Permissions.Keys() != nil {
		t.Fatal("missing identity")
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := again.Operation("whatsapp.messages.create"); len(got.Permissions.All()) != 0 || !slices.Equal(got.Permissions.Any(), write.Permissions.Any()) {
		t.Fatalf("round trip lost the requirement: %+v", got)
	}
	m.Bundles = append(m.Bundles, m.Bundles[0])
	if data, err = json.Marshal(m); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(data); err == nil {
		t.Fatal("accepted duplicate bundle")
	}
}

func TestParseRejectsUnsupportedVersionsAndPermissions(t *testing.T) {
	for _, raw := range []string{
		`{"format_version":1,"bundles":[]}`,
		`{"format_version":1,"bundles":[{"service":"crm","version":"v1","operations":[{"public_id":"crm.contacts.list","permissions":{"allOf":["crm.contact.read"]}}]}]}`,
		`{"format_version":1,"bundles":[{"service":"crm","version":"v1","operations":[{"public_id":"crm.contacts.list","permissions":["CRM.contact.read"]}]}]}`,
		`{"format_version":2,"bundles":[{"service":"crm","version":"v1","operations":[{"public_id":"crm.contacts.list","permissions":["crm.contact.read"]}]}]}`,
		`{"format_version":2,"bundles":[{"service":"crm","operations":[{"public_id":"crm.contacts.list"}]}]}`,
		`{"format_version":3,"bundles":[]}`,
	} {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestKeyRequirementStrictDecode(t *testing.T) {
	for _, raw := range []string{
		`null`,
		`[]`,
		`["crm.contact.read"]`,
		`{}`,
		`{"allOf":null}`,
		`{"anyOf":null}`,
		`{"allOf":[],"anyOf":null}`,
		`{"allOf":[],"allOf":[]}`,
		`{"anyOf":["crm.contact.export","crm.contact.read"],"anyOf":["crm.contact.export","crm.contact.read"]}`,
		`{"allOf":[],"anyOf":["crm.contact.export","crm.contact.read"]}`,
		`{"allOf":["crm.contact.read"],"anyOf":[]}`,
		`{"allOf":["crm.contact.read"],"anyOf":["crm.contact.export"]}`,
		`{"allOf":["crm.contact.read"],"anyOf":["crm.contact.export","crm.contact.export"]}`,
		`{"AllOf":[]}`,
		`{"allOf":["crm.contact.read"],"anyOf":["crm.contact.read","crm.contact.export"]}`,
		`{"allOf":["crm.contact.read"],"keys":[]}`,
		`{"anyOf":[]}`,
		`{"anyOf":["crm.contact.read"]}`,
		`{"anyOf":["crm.contact.read","crm.contact.read"]}`,
		`{"anyOf":["crm.contact.read","crm.contact"]}`,
		`{"allOf":["crm.contact.read",""]}`,
		`{"allOf":["crm.Contact.read"]}`,
		`{"allOf":[null]}`,
		`{"allOf":[1]}`,
	} {
		var r KeyRequirement
		if err := json.Unmarshal([]byte(raw), &r); err == nil {
			t.Errorf("accepted %s as %+v", raw, r)
		}
	}
}

func TestKeyRequirementConstructors(t *testing.T) {
	for _, c := range []struct {
		req  func() (KeyRequirement, error)
		want string
	}{
		{func() (KeyRequirement, error) { return KeyRequirement{}, nil }, `{"allOf":[]}`},
		{func() (KeyRequirement, error) { return AllOf("crm.contact.read", "crm.contact.export") }, `{"allOf":["crm.contact.export","crm.contact.read"]}`},
		{func() (KeyRequirement, error) { return AnyOf("crm.contact.read", "crm.contact.export") }, `{"anyOf":["crm.contact.export","crm.contact.read"]}`},
	} {
		req, err := c.req()
		if err != nil {
			t.Fatal(err)
		}
		if got, err := json.Marshal(req); err != nil || string(got) != c.want {
			t.Errorf("marshal = %s, %v; want %s", got, err, c.want)
		}
	}
}

func TestKeyRequirementRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		wire string
		all  []string
		any  []string
	}{
		{wire: `{"allOf":[]}`},
		{
			wire: `{"allOf":["crm.contact.export","crm.contact.read"]}`,
			all:  []string{"crm.contact.export", "crm.contact.read"},
		},
		{
			wire: `{"anyOf":["crm.contact.export","crm.contact.read"]}`,
			any:  []string{"crm.contact.export", "crm.contact.read"},
		},
		{
			wire: `{"allOf":["crm.contact.write"],"anyOf":["crm.contact.export","crm.contact.read"]}`,
			all:  []string{"crm.contact.write"},
			any:  []string{"crm.contact.export", "crm.contact.read"},
		},
	} {
		var r KeyRequirement
		if err := json.Unmarshal([]byte(tc.wire), &r); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(r.All(), tc.all) || !slices.Equal(r.Any(), tc.any) {
			t.Errorf("decode %s: all %v, any %v", tc.wire, r.All(), r.Any())
		}
		if got, err := json.Marshal(r); err != nil || string(got) != tc.wire {
			t.Errorf("marshal = %s, %v; want %s", got, err, tc.wire)
		}
	}
}

func TestParseMixedPermissionRequirement(t *testing.T) {
	raw := `{"format_version":2,"bundles":[{"service":"crm","operations":[{"public_id":"crm.contacts.update","permissions":{"anyOf":["crm.contact.read","crm.contact.export","crm.contact.read"],"allOf":["crm.contact.write","crm.contact.write"]}}]}]}`
	m, err := Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	op, ok := m.Operation("crm.contacts.update")
	if !ok || !slices.Equal(op.Permissions.All(), []string{"crm.contact.write"}) ||
		!slices.Equal(op.Permissions.Any(), []string{"crm.contact.export", "crm.contact.read"}) {
		t.Fatalf("unexpected mixed operation: %+v", op)
	}
	for _, tc := range []struct {
		held []string
		want bool
	}{
		{nil, false},
		{[]string{"crm.contact.write"}, false},
		{[]string{"crm.contact.export", "crm.contact.read"}, false},
		{[]string{"crm.contact.write", "crm.contact.export"}, true},
		{[]string{"crm.contact.write", "crm.contact.read"}, true},
		{[]string{"crm.contact.write", "crm.contact.export", "crm.contact.read"}, true},
	} {
		if got := op.Permissions.SatisfiedBy(func(key string) bool {
			return slices.Contains(tc.held, key)
		}); got != tc.want {
			t.Errorf("held %v: satisfied = %t, want %t", tc.held, got, tc.want)
		}
	}
}

func TestEmbeddedManifestLoads(t *testing.T) {
	m, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	op, ok := m.Operation("crm.contacts.list")
	if !ok || !slices.Equal(op.Permissions.All(), []string{"crm.contact.read"}) {
		t.Fatalf("%+v", op)
	}
}

func TestOperationRejectsAmbiguousMembers(t *testing.T) {
	for _, members := range []string{
		`"permissions":{"allOf":["crm.contact.read"]},"permissions":{"allOf":[]}`,
		`"permissions":{"allOf":["crm.contact.read"]},"Permissions":{"allOf":[]}`,
		`"Permissions":{"allOf":[]}`,
		`"permissions":{"allOf":[]},"command":"one","command":"two"`,
	} {
		raw := `{"format_version":2,"bundles":[{"service":"crm","operations":[{"public_id":"crm.contacts.list",` + members + `}]}]}`
		if _, err := Parse([]byte(raw)); err == nil {
			t.Errorf("accepted %s", members)
		}
	}
}

// An elicitation the CLI does not know must never be ignored.
func TestParseRejectsUnsupportedElicitation(t *testing.T) {
	const manifest = `{"format_version":2,"bundles":[{"service":"notes","version":"v1","operations":[
		{"public_id":"notes.send","permissions":{"allOf":[]},"elicitation":%s}]}]}`
	for _, elicitation := range []string{`{"kind":"select"}`, `{"kind":"confirm_preview","preview":"notes.preview_send"}`} {
		_, err := Parse(fmt.Appendf(nil, manifest, elicitation))
		if err == nil || !strings.Contains(err.Error(), "unsupported elicitation") {
			t.Fatalf("Parse(%s) error = %v", elicitation, err)
		}
	}
}
