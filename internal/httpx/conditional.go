package httpx

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gatherdeal/cli/contracts"
)

// AcceptConditionalDenial opts in to the v1 conditional_denial problem extension.
func AcceptConditionalDenial(req *http.Request) {
	req.Header.Set("GatherDeal-Problem-Details", "conditional-actions-v1")
}

type conditionalDenialReason string

const (
	missingPermission conditionalDenialReason = "missing_permission"
	insufficientReach conditionalDenialReason = "insufficient_reach"
	entitlementLost   conditionalDenialReason = "entitlement_lost"
)

// conditionalDenialDetails mirrors the public fault.ConditionalDenialDetails wire shape.
type conditionalDenialDetails struct {
	ActionID   string                  `json:"action_id"`
	Reason     conditionalDenialReason `json:"reason"`
	Permission string                  `json:"permission"`
	Feature    string                  `json:"feature"`
}

const featureKeySegment = `[a-z]+(?:_[a-z]+)*`

var featureKeyPattern = regexp.MustCompile(`^` + featureKeySegment + `(?:\.` + featureKeySegment + `)+$`)

func conditionalDenialHint(status int, raw []byte) string {
	if status != http.StatusForbidden {
		return ""
	}
	var extension struct {
		Denial jsontext.Value `json:"conditional_denial"`
	}
	var d conditionalDenialDetails
	if jsonv2.Unmarshal(raw, &extension) != nil || jsonv2.Unmarshal(extension.Denial, &d) != nil ||
		d.ActionID == "" || len(d.ActionID) > 128 || strings.ContainsAny(d.ActionID, " \t\r\n") {
		return ""
	}
	switch d.Reason {
	case missingPermission, insufficientReach:
		if _, err := contracts.AllOf(d.Permission); err != nil || strings.HasPrefix(d.Permission, "platform.") || d.Feature != "" {
			return ""
		}
		if d.Reason == insufficientReach {
			return fmt.Sprintf("Ask your organization administrator for the permission %s covering the affected records.", d.Permission)
		}
		return fmt.Sprintf("Ask your organization administrator to grant the permission %s to this access.", d.Permission)
	case entitlementLost:
		if d.Permission == "" && featureKeyPattern.MatchString(d.Feature) {
			return fmt.Sprintf("Ask your organization administrator to check access to the feature %s.", d.Feature)
		}
	}
	return ""
}
