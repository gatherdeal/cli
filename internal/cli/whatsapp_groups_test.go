package cli

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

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

func TestGroupUnknown(t *testing.T) {
	f, te := loggedIn(t)
	calls := 0
	f.whatsapp = func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path == groupPath+"/preview" {
			writeJSON(w, 200, `{"status":"success","review":{"type":"rename","agent_id":"`+waAgentID+`","chat_id":"`+waOutletID+`","members":[]},"labels":{"agent_name":"Sales","chat_name":"Old","requested_name":"Team"},"write_inputs":{"expected_review_digest":"facts"}}`)
			return
		}
		writeJSON(w, 201, `{"status":"success","group_request":{"id":"`+waAgentID+`","status":"unknown"}}`)
	}
	r := te.run("whatsapp", "group-requests", "create", "--input", `{"type":"rename","rename":{"chat_id":"`+waOutletID+`","name":"Team"}}`, "--yes", "--no-wait")
	if r.exit != 8 || calls != 2 || r.data()["status"] != "unknown" || !strings.Contains(r.stderr, "Check the WhatsApp app") {
		t.Fatal(r.stderr, r.stdout)
	}
}
