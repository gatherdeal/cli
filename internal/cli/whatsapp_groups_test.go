package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	wa "github.com/gatherdeal/cli/internal/generated/whatsapp/v1"
)

const groupPath = "/whatsapp/v1/group-requests"
const groupPending = `{"status":"success","group_request":{"id":"` + waAgentID + `","status":"pending"}}`

func TestGroupCreate(t *testing.T) {
	f, te := loggedIn(t)
	te.interactive, te.stdin = true, "y\n"
	writes, reads := 0, 0
	f.whatsapp = func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == groupPath+"/"+waAgentID {
			reads++
			if reads == 1 {
				writeJSON(w, 200, groupPending)
				return
			}
			writeJSON(w, 200, `{"status":"success","group_request":{"id":"`+waAgentID+`","status":"completed","members":[{"phone":"+60123456789","status":"added"},{"phone":"+60123456780","status":"not_added"}]}}`)
			return
		}
		var in wa.CreateGroupRequestInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Create == nil || in.Create.AgentID != waAgentID || in.Create.Name != "Team" || strings.Join(in.Create.Members, ",") != "+60123456789,+60123456780" {
			t.Errorf("input: %+v %v", in, err)
		}
		if r.URL.Path == groupPath+"/preview" {
			writeJSON(w, 200, `{"status":"success","review":{"type":"create","agent_id":"`+waAgentID+`","members":[{"phone":"+60123456789","is_suppressed":false},{"phone":"+60123456780","is_suppressed":true}]},"labels":{"agent_name":"Sales","requested_name":"Team"},"write_inputs":{"expected_review_digest":"facts"}}`)
			return
		}
		writes++
		if r.URL.Path != groupPath || in.ExpectedReviewDigest != "facts" || r.Header.Get("Idempotency-Key") != "group-key" {
			t.Errorf("write: %s %+v", r.URL, in)
		}
		writeJSON(w, 201, groupPending)
	}
	r := te.run("whatsapp", "group-requests", "create", "--agent", waAgentID, "--name", "Team", "--member", "+60123456789", "--member", "+60123456780", "--idempotency-key", "group-key")
	const prompt = "Preview:\n  Operation: create\n  Agent: Sales (" + waAgentID + ")\n  Requested name: Team\n  Member: +60123456789\n  Member: +60123456780 (skipped: opted out)\nContinue? [y/N] "
	if r.exit != 0 || !strings.Contains(r.stderr, prompt) || writes != 1 || reads != 2 || r.data()["status"] != "completed" || !strings.Contains(r.stdout, "not_added") {
		t.Fatalf("%q %s writes=%d reads=%d", r.stderr, r.stdout, writes, reads)
	}
}

func TestGroupRenameConfirmation(t *testing.T) {
	f, te := loggedIn(t)
	previews, writes := 0, 0
	f.whatsapp = func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == groupPath+"/preview" {
			previews++
			writeJSON(w, 200, `{"status":"success","review":{"type":"rename","agent_id":"`+waAgentID+`","chat_id":"`+waOutletID+`","members":[]},"labels":{"agent_name":"Sales","chat_name":"Old\u001b[2J","requested_name":"Team"},"write_inputs":{"expected_review_digest":"facts"}}`)
			return
		}
		writes++
		writeJSON(w, 409, problemJSON(409, "REVIEW_CHANGED", "The group changed.", nil))
	}
	args := []string{"whatsapp", "group-requests", "create", "--chat", waOutletID, "--name", "Team"}
	if r := te.run(args...); r.exit != 9 || writes != 0 || !strings.Contains(r.stderr, `Old\x1b[2J`) || !strings.Contains(r.stderr, "Requested name: Team") {
		t.Fatal(r.stderr, r.stdout)
	}
	if r := te.run(append(args, "--dry-run")...); r.exit != 0 || writes != 0 {
		t.Fatal(r.stdout)
	}
	if r := te.run(append(args, "--yes")...); r.errorCode() != "REVIEW_CHANGED" || writes != 1 || previews != 3 {
		t.Fatal(r.stdout)
	}
}

func TestGroupAddNoWait(t *testing.T) {
	f, te := loggedIn(t)
	calls := 0
	f.whatsapp = func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch r.URL.Path {
		case groupPath + "/preview":
			writeJSON(w, 200, `{"status":"success","review":{"type":"add_members","agent_id":"`+waAgentID+`","chat_id":"`+waOutletID+`","members":[{"phone":"+60123456789","is_suppressed":false}]},"labels":{"agent_name":"Sales","chat_name":"Team"},"write_inputs":{"expected_review_digest":"facts"}}`)
		case groupPath:
			writeJSON(w, 201, groupPending)
		default:
			writeJSON(w, 200, `{"status":"success","group_request":{"id":"`+waAgentID+`","status":"unknown","members":[]}}`)
		}
	}
	r := te.run("whatsapp", "group-requests", "create", "--chat", waOutletID, "--member", "+60123456789", "--yes", "--no-wait")
	if r.exit != 9 || calls != 2 || r.data()["status"] != "pending" || !strings.Contains(r.stderr, "group-requests get "+waAgentID) {
		t.Fatal(r.stderr, r.stdout)
	}
	r = te.run("whatsapp", "group-requests", "get", waAgentID, "--fields", "status")
	if r.exit != 0 || calls != 3 || r.data()["status"] != "unknown" || !strings.Contains(r.stderr, "Check the WhatsApp app") {
		t.Fatal(r.stderr, r.stdout)
	}
}

const renamePreview = `{"status":"success","review":{"type":"rename","agent_id":"` + waAgentID + `","chat_id":"` + waOutletID + `","members":[]},"labels":{"agent_name":"Sales","chat_name":"Old","requested_name":"Team"},"write_inputs":{"expected_review_digest":"facts"}}`

func TestGroupUnknown(t *testing.T) {
	f, te := loggedIn(t)
	calls := 0
	f.whatsapp = func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path == groupPath+"/preview" {
			writeJSON(w, 200, renamePreview)
			return
		}
		writeJSON(w, 201, `{"status":"success","group_request":{"id":"`+waAgentID+`","status":"unknown"}}`)
	}
	r := te.run("whatsapp", "group-requests", "create", "--input", `{"type":"rename","rename":{"chat_id":"`+waOutletID+`","name":"Team"}}`, "--yes", "--no-wait")
	if r.exit != 8 || calls != 2 || r.data()["status"] != "unknown" || !strings.Contains(r.stderr, "Check the WhatsApp app") {
		t.Fatal(r.stderr, r.stdout)
	}
}

func TestGroupLostAnswer(t *testing.T) {
	f, te := loggedIn(t)
	f.whatsapp = func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == groupPath+"/preview" {
			writeJSON(w, 200, renamePreview)
			return
		}
		w.WriteHeader(http.StatusBadGateway)
	}
	r := te.run("whatsapp", "group-requests", "create", "--chat", waOutletID, "--name", "Team", "--yes", "--idempotency-key", "rename-key")
	if r.exit != 8 || !strings.Contains(r.stderr, groupWarning) || !strings.Contains(r.stderr, "safe to repeat the same request with --idempotency-key rename-key") {
		t.Fatal(r.stderr, r.stdout)
	}
}

func TestGroupInterruptedWait(t *testing.T) {
	f, te := loggedIn(t)
	f.whatsapp = func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case groupPath + "/preview":
			writeJSON(w, 200, renamePreview)
		case groupPath:
			writeJSON(w, 201, groupPending)
		default:
			writeJSON(w, 200, groupPending)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var stdout, stderr bytes.Buffer
	env := &Env{
		Stdout: &stdout, Stderr: &stderr, Keyring: te.keyring, HTTPBase: f.transport(),
		Getenv: func(k string) string { return te.vars[k] }, Now: te.now,
		Sleep: func(ctx context.Context, _ time.Duration) error { cancel(); return ctx.Err() },
	}
	exit := Run(ctx, env, []string{"whatsapp", "group-requests", "create", "--chat", waOutletID, "--name", "Team", "--yes"})
	if exit != 130 || !strings.Contains(stderr.String(), "Check the request with gatherdeal whatsapp group-requests get "+waAgentID) {
		t.Fatal(stderr.String(), stdout.String())
	}
}

func TestGroupInputBeforePreview(t *testing.T) {
	f, te := loggedIn(t)
	before := f.requests.Load()
	flags := []string{"--chat", waOutletID}
	var phones []string
	for i := range 21 {
		phone := fmt.Sprintf("+601234567%02d", i)
		flags = append(flags, "--member", phone)
		phones = append(phones, phone)
	}
	members, _ := json.Marshal(phones)
	for _, tc := range []struct {
		args    []string
		message string
	}{
		{flags, "Supply at most 20 members per request."},
		{[]string{"--input", `{"type":"create","create":{"agent_id":"` + waAgentID + `","name":"Team","members":` + string(members) + `}}`}, "Supply at most 20 members per request."},
		{[]string{"--agent", waAgentID, "--member", phones[0]}, "Enter a group name."},
		{[]string{"--input", `{"type":"rename","rename":{"chat_id":"` + waOutletID + `","name":"  "}}`}, "Enter a group name."},
	} {
		r := te.run(append([]string{"whatsapp", "group-requests", "create", "--yes"}, tc.args...)...)
		if r.exit != 2 || !strings.Contains(r.stderr, tc.message) || f.requests.Load() != before {
			t.Fatal(r.stderr, r.stdout)
		}
	}
}
