package cli

import (
	"net/http"
	"testing"
)

const openingDaysBody = `{"status":"success","opening_days":{"timezone":"Asia/Kuala_Lumpur","days":[]}}`

func TestOpeningDaysGet(t *testing.T) {
	const organizationID = "44444444-4444-4444-4444-444444444444"
	for _, tc := range []struct{ command, path, id string }{
		{"outlets", "/identity/v1/outlets/" + waOutletID + "/opening-days", waOutletID},
		{"organizations", "/identity/v1/organizations/" + organizationID + "/opening-days", organizationID},
	} {
		t.Run(tc.command, func(t *testing.T) {
			f, te := loggedIn(t)
			f.outlets = func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if r.Method != http.MethodGet || r.URL.Path != tc.path || q.Get("from") != "2027-01-01" || q.Get("to") != "2027-01-31" {
					t.Errorf("request %s %s", r.Method, r.URL)
				}
				writeJSON(w, 200, openingDaysBody)
			}
			res := te.run(tc.command, "opening-days", "get", tc.id, "--from", "2027-01-01", "--to", "2027-01-31")
			if res.exit != 0 || res.data()["timezone"] != "Asia/Kuala_Lumpur" {
				t.Fatal(res.stdout)
			}
		})
	}
}
