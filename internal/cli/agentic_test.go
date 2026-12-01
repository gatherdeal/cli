package cli

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

const changesetID = "55555555-5555-5555-5555-555555555555"

func TestAgenticChangesetWrites(t *testing.T) {
	for _, tc := range []struct {
		command, body string
		keyed         bool
	}{
		{"discard", `{"expected_revision":3}`, false},
		{"publish", `{"expected_revision":3}`, true},
		{"resume-publish", `{"expected_revision":3}`, true},
		{"rollback", "", true},
	} {
		t.Run(tc.command, func(t *testing.T) {
			f, te := loggedIn(t)
			var keys []string
			f.agentic = func(w http.ResponseWriter, r *http.Request) {
				keys = append(keys, r.Header.Get("Idempotency-Key"))
				body, err := io.ReadAll(r.Body)
				if err != nil || string(body) != tc.body || r.Method != http.MethodPost ||
					r.URL.Path != "/agentic/v1/agent-config-changesets/"+changesetID+"/"+tc.command ||
					r.Header.Get("Authorization") == "" || r.Header.Get("GatherDeal-Problem-Details") != "conditional-actions-v1" {
					t.Errorf("unexpected write %s %s with body %s (%v)", r.Method, r.URL, body, err)
				}
				if tc.keyed && len(keys) == 1 {
					w.WriteHeader(http.StatusBadGateway)
					return
				}
				writeJSON(w, http.StatusOK, fmt.Sprintf(`{"status":"success","id":%q,"revision":4,"state":"open"}`, changesetID))
			}
			args := []string{"agentic", "agent-changesets", tc.command, changesetID}
			if tc.body != "" {
				args = append(args, "--input", tc.body)
			}
			requests := f.requests.Load()
			if r := te.run(args...); r.errorCode() != "CLI_WRITE_CONFIRMATION_REQUIRED" {
				t.Fatal(r.stdout)
			}
			if r := te.run(append(slices.Clone(args), "--dry-run")...); r.exit != 0 {
				t.Fatal(r.stdout)
			}
			if f.requests.Load() != requests {
				t.Fatal("confirmation check or preview made a request")
			}
			args = append(args, "--yes")
			r := te.run(args...)
			if !tc.keyed {
				if r.exit != 0 || !slices.Equal(keys, []string{""}) {
					t.Fatal(r.stdout, keys)
				}
				return
			}
			if r.errorCode() != "CLI_WRITE_OUTCOME_UNKNOWN" || len(keys) != 1 || keys[0] == "" {
				t.Fatal(r.stdout, keys)
			}
			key := r.env["meta"].(map[string]any)["write"].(map[string]any)["idempotency_key"]
			if key != keys[0] {
				t.Fatal(r.stdout, keys)
			}
			r = te.run(append(args, "--idempotency-key", keys[0])...)
			if r.exit != 0 || !slices.Equal(keys, []string{keys[0], keys[0]}) {
				t.Fatal(r.stdout, keys)
			}
		})
	}
}

func TestAgenticConditionalDenials(t *testing.T) {
	f, te := loggedIn(t)
	for _, tc := range []struct {
		name, extension, hint string
	}{
		{"legacy", "", ""},
		{"missing", `,"conditional_denial":{"action_id":"changeset.config.delete","reason":"missing_permission","permission":"agentic.config.delete"}`, "grant the permission agentic.config.delete"},
		{"reach", `,"conditional_denial":{"action_id":"changeset.knowledge.write","reason":"insufficient_reach","permission":"agentic.knowledge.write"}`, "agentic.knowledge.write covering the affected records"},
		{"feature", `,"conditional_denial":{"action_id":"changeset.knowledge.write","reason":"entitlement_lost","feature":"knowledge.access"}`, "feature knowledge.access"},
		{"malformed", `,"conditional_denial":{"reason":"missing_permission","permission":true}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.agentic = func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, http.StatusForbidden, `{"type":"https://docs.gatherdeal.ai/errors/FORBIDDEN","title":"Access denied","status":403,"code":"FORBIDDEN","details":{"reason":"denied"}`+tc.extension+"}")
			}
			r := te.run("agentic", "agent-changesets", "rollback", changesetID, "--yes", "--idempotency-key", "same-key")
			if r.exit != 4 || r.errorCode() != "FORBIDDEN" || !strings.Contains(r.stdout, "Access denied") || !strings.Contains(r.stdout, `"reason":"denied"`) {
				t.Fatal(r.stdout)
			}
			hint, _ := r.env["hint"].(string)
			if (tc.hint == "" && hint != "") || !strings.Contains(hint, tc.hint) {
				t.Fatal(r.stdout)
			}
		})
	}
}

func TestAgenticConditionalHelp(t *testing.T) {
	te := newTestEnv(t, nil)
	publish := te.run("agentic", "agent-changesets", "publish", "--help")
	discard := te.run("agentic", "agent-changesets", "discard", "--help")
	for _, r := range []result{publish, discard} {
		if r.exit != 0 || !strings.Contains(r.stdout, "may also require") ||
			!strings.Contains(r.stdout, "agentic.config.delete") || !strings.Contains(r.stdout, "--yes") {
			t.Fatal(r.stdout)
		}
	}
	if !strings.Contains(publish.stdout, "agentic.knowledge.publish") || !strings.Contains(publish.stdout, "--idempotency-key") ||
		strings.Contains(discard.stdout, "agentic.knowledge.publish") || strings.Contains(discard.stdout, "--idempotency-key") {
		t.Fatal(publish.stdout, discard.stdout)
	}
}
