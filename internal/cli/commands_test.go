package cli

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func commandNames(t *testing.T, res result) []string {
	t.Helper()
	if res.exit != 0 {
		t.Fatal(res.stdout)
	}
	names := []string{}
	for _, c := range res.data()["commands"].([]any) {
		names = append(names, c.(map[string]any)["name"].(string))
	}
	return names
}

// Each command with --input publishes a schema that compiles on its own.
func TestCommandsInputSchema(t *testing.T) {
	res := newTestEnv(t, nil).run("commands")
	for _, c := range res.data()["commands"].([]any) {
		command := c.(map[string]any)
		name := command["name"].(string)
		takesInput := slices.ContainsFunc(command["flags"].([]any), func(f any) bool { return f.(map[string]any)["name"] == "input" })
		schema, published := command["input_schema"]
		if published != takesInput {
			t.Errorf("%s: takes --input %v, publishes input_schema %v", name, takesInput, published)
		}
		if published {
			compiler := jsonschema.NewCompiler()
			if err := compiler.AddResource("mem:///input", schema); err != nil {
				t.Fatal(err)
			}
			if _, err := compiler.Compile("mem:///input"); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
	help := newTestEnv(t, nil).run("crm", "contacts", "create", "--help")
	if want := "input_schema in `gatherdeal commands crm contacts create`"; !strings.Contains(help.stdout, want) {
		t.Errorf("help lacks %q:\n%s", want, help.stdout)
	}
}

func TestCommandsPrefix(t *testing.T) {
	full := newTestEnv(t, nil).run("commands")
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"crm"}, []string{"crm contacts list", "crm contacts get", "crm events subscribe", "crm contact-duplicates dismiss", "crm contact-duplicates get", "crm contact-duplicates list", "crm contact-external-events create", "crm contact-external-events list", "crm contact-link-conflicts list", "crm contact-link-conflicts resolve", "crm contact-logs batch-create", "crm contact-logs create", "crm contact-logs list", "crm contact-merges create", "crm contact-merges get", "crm contact-merges list", "crm contact-outlet-shares grant-access", "crm contact-snapshots list", "crm contact-tag-assignments add", "crm contact-tag-assignments batch-add", "crm contact-tag-assignments batch-remove", "crm contact-tag-assignments remove", "crm contact-tag-groups create", "crm contact-tag-groups get", "crm contact-tag-groups list", "crm contact-tag-groups update", "crm contact-tags batch-create", "crm contact-tags create", "crm contact-tags list", "crm contacts batch-create", "crm contacts create", "crm contacts find-or-create", "crm contacts unlink-account", "crm contacts update", "crm deal-contacts list", "crm deal-snapshots list", "crm deals create", "crm deals get", "crm deals list", "crm deals update", "crm field-definitions archive", "crm field-definitions create", "crm field-definitions unarchive", "crm field-definitions update", "crm field-schemas get", "crm leads claim", "crm leads convert", "crm leads get", "crm leads list", "crm leads resolve-contact", "crm leads update", "crm sales-pipelines list", "crm segment-memberships batch-add", "crm segment-memberships batch-remove", "crm segment-memberships list", "crm segment-snapshot-members list", "crm segment-snapshots create", "crm segment-snapshots get", "crm segment-snapshots list", "crm segments create", "crm segments delete", "crm segments get", "crm segments list", "crm segments update", "crm tasks cancel", "crm tasks complete", "crm tasks create", "crm tasks get", "crm tasks list", "crm tasks reopen", "crm tasks update"}},
		{[]string{"crm", "contacts"}, []string{"crm contacts list", "crm contacts get", "crm contacts batch-create", "crm contacts create", "crm contacts find-or-create", "crm contacts unlink-account", "crm contacts update"}},
		{[]string{"crm", "contact-tags"}, []string{"crm contact-tags batch-create", "crm contact-tags create", "crm contact-tags list"}},
		{[]string{"crm", "contact-tag-assignments"}, []string{"crm contact-tag-assignments add", "crm contact-tag-assignments batch-add", "crm contact-tag-assignments batch-remove", "crm contact-tag-assignments remove"}},
		{[]string{"whatsapp", "messages"}, []string{"whatsapp messages list", "whatsapp messages get", "whatsapp messages create", "whatsapp messages preview-sender"}},
		{[]string{"whatsapp", "agents", "create"}, []string{"whatsapp agents create"}},
		{[]string{"auth"}, []string{"auth profiles list", "auth login", "auth status", "auth logout"}},
		{[]string{"version"}, []string{"version"}},
	} {
		res := newTestEnv(t, nil).run(append([]string{"commands"}, tc.args...)...)
		if got := commandNames(t, res); !slices.Equal(got, tc.want) {
			t.Errorf("%v: got %v, want %v", tc.args, got, tc.want)
		}
		// The global sections stay complete.
		for _, key := range []string{"envelope_schema_version", "exit_codes", "environment"} {
			if !reflect.DeepEqual(res.data()[key], full.data()[key]) {
				t.Errorf("%v: %s differs from the full catalog", tc.args, key)
			}
		}
	}
	// Segments match whole words only.
	for _, args := range [][]string{{"cr"}, {"crm", "contact"}} {
		if res := newTestEnv(t, nil).run(append([]string{"commands"}, args...)...); res.exit != 2 {
			t.Errorf("%v: exit %d", args, res.exit)
		}
	}
}

func TestCommandsUnknownPrefix(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"pos"}, `unknown command path "pos"; valid next segments: agent-context, agentic, appointment, auth, commands, crm, organizations, outlets, skills, storage, uninstall, update, version, whatsapp`},
		{[]string{"crm", "orders"}, `unknown command path "crm orders"; valid next segments: contact-duplicates, contact-external-events, contact-link-conflicts, contact-logs, contact-merges, contact-outlet-shares, contact-snapshots, contact-tag-assignments, contact-tag-groups, contact-tags, contacts, deal-contacts, deal-snapshots, deals, events, field-definitions, field-schemas, leads, sales-pipelines, segment-memberships, segment-snapshot-members, segment-snapshots, segments, tasks`},
		{[]string{"whatsapp", "agents", "send"}, `unknown command path "whatsapp agents send"; valid next segments: create, delete, get, list, pairing, update`},
		{[]string{"version", "extra"}, `"version" is a command and has no subcommands`},
	} {
		res := newTestEnv(t, nil).run(append([]string{"commands"}, tc.args...)...)
		if res.exit != 2 || res.errorCode() != "CLI_USAGE" || res.env["error"].(map[string]any)["message"] != tc.want {
			t.Errorf("%v: exit %d: %s", tc.args, res.exit, res.stdout)
		}
	}
}

func TestCommandsSearch(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want []string
	}{
		// Command path and summary, case-insensitive.
		{[]string{"--search", "PAIRING"}, []string{"whatsapp agents pairing get", "whatsapp agents create"}},
		{[]string{"--search", "auth log"}, []string{"auth login", "auth logout"}},
		// Command summary.
		{[]string{"--search", "unlink its device"}, []string{"whatsapp agents delete"}},
		// Resource summary: "List, show and send WhatsApp messages."
		{[]string{"--search", "show and send"}, []string{"whatsapp messages list", "whatsapp messages get", "whatsapp messages create", "whatsapp messages preview-sender"}},
		// Combined with a prefix.
		{[]string{"whatsapp", "--search", "recipient"}, []string{"whatsapp messages create", "whatsapp broadcasts recipients add", "whatsapp broadcasts recipients list", "whatsapp broadcasts recipients remove"}},
		{[]string{"crm", "--search", "outlet"}, []string{"crm contacts list", "crm contact-outlet-shares grant-access", "crm contacts find-or-create"}},
		// No match is an empty success.
		{[]string{"--search", "no such command"}, []string{}},
		{[]string{"crm", "--search", "whatsapp"}, []string{}},
	} {
		got := commandNames(t, newTestEnv(t, nil).run(append([]string{"commands"}, tc.args...)...))
		if !slices.Equal(got, tc.want) {
			t.Errorf("%v: got %v, want %v", tc.args, got, tc.want)
		}
	}
	res := newTestEnv(t, nil).run("commands", "--search", "no such command")
	if !strings.Contains(res.stdout, `"commands":[]`) {
		t.Fatalf("empty result is not an empty array: %s", res.stdout)
	}
}
