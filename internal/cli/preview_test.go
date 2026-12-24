package cli

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"strings"
	"testing"

	"github.com/gatherdeal/cli/contracts"
	"github.com/gatherdeal/cli/internal/httpx"
	"github.com/gatherdeal/cli/internal/output"
	"github.com/gatherdeal/cli/internal/server"
)

func TestPreviewedWrite(t *testing.T) {
	unclear := output.UnknownWriteOutcome(errors.New("timeout"))
	changed := httpx.ProblemError(&httpx.Problem{Status: 409, Code: codeReviewChanged, Title: "The details changed."}, nil)
	for _, tc := range []struct {
		name        string
		flags       []string
		answer      string
		interactive bool
		level       string
		inputs      string // replaces the preview's write_inputs
		review      string // replaces the preview's review
		writeErr    *output.Error
		exit        output.ExitCode
		writes      int
		stderr      string
	}{
		{name: "yes", interactive: true, answer: "y\n", level: "notify", writes: 1, stderr: "Send at: 2026-01-02 15:00 +08:00 (Asia/Kuala_Lumpur)"},
		{name: "no", interactive: true, answer: "\n", level: "notify", exit: output.ExitActionRequired, stderr: "Continue? [y/N]"},
		{name: "no terminal", level: "notify", exit: output.ExitActionRequired, stderr: "Recipient: Amina"},
		{name: "send", flags: []string{"--send"}, level: "notify", writes: 1},
		{name: "dry run", flags: []string{"--dry-run"}, interactive: true, level: "notify"},
		{name: "blocked", flags: []string{"--send"}, level: "confirm", inputs: `null`, exit: output.ExitConflict, stderr: "NOTE_TOO_LONG (confirm)"},
		{name: "undeclared input", flags: []string{"--send"}, level: "notify", inputs: `{"expected_review_digest":"sha256:facts","urgent":true}`, exit: output.ExitUnclassified, stderr: `undeclared write input "urgent"`},
		{name: "empty review", flags: []string{"--send"}, level: "notify", review: `{}`, exit: output.ExitUnclassified, stderr: "has no review"},
		{name: "review changed", flags: []string{"--send"}, level: "notify", writeErr: changed, exit: output.ExitConflict, writes: 1, stderr: "Run the command again"},
		{name: "unclear result", flags: []string{"--send"}, level: "notify", writeErr: unclear, exit: output.ExitUnavailable, writes: 1, stderr: "--idempotency-key "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			previews := 0
			var writes []string
			var key string
			schema := func(names ...string) map[string]any {
				properties := map[string]any{}
				for _, name := range names {
					properties[name] = map[string]any{}
				}
				return map[string]any{"type": "object", "properties": properties}
			}
			bind := func(_ map[string]jsontext.Value, body jsontext.Value) (any, error) { return body, nil }
			operation := func(id string, answer func(input any, key string) (jsontext.Value, error), names ...string) boundOperation {
				return boundOperation{
					op: contracts.Operation{PublicID: id}, hasBody: true, bind: bind, schema: schema(names...),
					connect: func(inv *Invocation) (invokeInput, error) {
						if _, err := inv.resolveTarget(false); err != nil {
							return nil, err
						}
						return func(_ context.Context, input any, key string) (jsontext.Value, string, error) {
							raw, err := answer(input, key)
							return raw, "", err
						}, nil
					},
				}
			}
			preview := operation("notes.preview_send", func(any, string) (jsontext.Value, error) {
				previews++
				inputs := tc.inputs
				if inputs == "" {
					inputs = `{"expected_version":7,"expected_review_digest":"sha256:facts","accepted_cost":{"cost":1}}`
				}
				review := tc.review
				if review == "" {
					review = `{"note_version":7,"time_zone":"Asia/Kuala_Lumpur","send_at":"2026-01-02T07:00:00Z"}`
				}
				return jsontext.Value(`{"review":` + review + `,` +
					`"labels":{"recipient":"Amina"},"terms":{"cost":1},"write_inputs":` + inputs + `,` +
					`"findings":[{"code":"NOTE_TOO_LONG","enforcement":"` + tc.level + `"}]}`), nil
			}, "text")
			write := operation("notes.send", func(input any, got string) (jsontext.Value, error) {
				writes, key = append(writes, string(input.(jsontext.Value))), got
				if tc.writeErr != nil {
					copied := *tc.writeErr
					return nil, &copied
				}
				return jsontext.Value(`{"ok":true}`), nil
			}, "text", "expected_version", "expected_review_digest", "accepted_cost")
			write.op = contracts.Operation{
				PublicID: "notes.send", Idempotency: contracts.IdempotencyKeyed,
				Effect: contracts.Effect{Mutation: "additive", Interaction: "external"},
				Elicitation: &contracts.Elicitation{Kind: contracts.ElicitationConfirmPreview, Preview: "notes.preview_send", CallerInputs: []string{"text"},
					WriteInputs: []string{"accepted_cost", "expected_review_digest", "expected_version"}},
			}

			c := previewedCommand("Send a note", write, preview)
			c.Path = []string{"notes", "send"}
			fake := newFake(t, server.ProductionOrigin)
			te := newTestEnv(t, fake)
			te.vars["GATHERDEAL_TOKEN"] = fake.newToken()
			te.commands, te.stdin, te.interactive = []*Command{c}, tc.answer, tc.interactive

			res := te.run(append([]string{"notes", "send", "--input", `{"text":"Hi"}`}, tc.flags...)...)
			if res.exit != int(tc.exit) || previews != 1 || len(writes) != tc.writes || !strings.Contains(res.stderr, tc.stderr) {
				t.Fatalf("exit %d, previews %d, writes %d\nstdout: %s\nstderr: %s", res.exit, previews, len(writes), res.stdout, res.stderr)
			}
			if tc.writes == 0 {
				return
			}
			var sent map[string]any
			if err := json.Unmarshal([]byte(writes[0]), &sent); err != nil {
				t.Fatal(err)
			}
			if sent["text"] != "Hi" || sent["expected_version"] != float64(7) || sent["expected_review_digest"] != "sha256:facts" || sent["accepted_cost"] == nil {
				t.Fatalf("write input %s", writes[0])
			}
			if key == "" || !strings.Contains(res.stdout, key) {
				t.Fatalf("key %q not reported: %s", key, res.stdout)
			}
		})
	}
}

func TestPreviewNamesLabelledIDs(t *testing.T) {
	var stderr strings.Builder
	inv := &Invocation{Env: &Env{Stderr: &stderr}}
	inv.printPreview(map[string]jsontext.Value{
		"labels": jsontext.Value(`[{"id":"c1","name":"Amina"}]`),
		"review": jsontext.Value(`{"contact_id":"c1"}`),
	})
	if want := "Preview:\n  Contact id: Amina (c1)\n"; stderr.String() != want {
		t.Fatalf("preview %q, want %q", stderr.String(), want)
	}
}
