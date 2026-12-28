package cli

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"strings"
	"time"

	"github.com/gatherdeal/cli/internal/auth"
	wa "github.com/gatherdeal/cli/internal/generated/whatsapp/v1"
	"github.com/gatherdeal/cli/internal/httpx"
	"github.com/gatherdeal/cli/internal/output"
)

const (
	groupCreate  = "whatsapp.group_requests.create"
	groupPreview = "whatsapp.group_requests.preview_create"
	groupGet     = "whatsapp.group_requests.get"
	groupWarning = "The group may already exist or the change may be complete. Check the WhatsApp app before trying again."
)

var groupFlags = []FlagSpec{
	{Name: "agent", Kind: kindString, Usage: "Agent ID for a new group. Supply --name and --member."},
	{Name: "chat", Kind: kindString, Usage: "Group chat ID. Supply --member to add members or --name to rename."},
	{Name: "name", Kind: kindString, Usage: "New group name (1 to 25 characters)."},
	{Name: "member", Kind: kindStrings, Usage: "Member phone number in E.164 with leading + (repeat for up to 20 numbers)."},
}

func (inv *Invocation) groupBody() (jsontext.Value, error) {
	agent, chat, name, members := inv.str("agent"), inv.str("chat"), inv.str("name"), inv.list("member")
	for _, phone := range members {
		if !e164RE.MatchString(phone) {
			return nil, usageError("--member must be E.164 with a leading +")
		}
	}
	var in wa.PreviewCreateGroupRequestInput
	switch {
	case uuidRE.MatchString(agent) && !inv.isSet("chat") && len(members) > 0:
		in.Type = wa.GroupRequestTypeCreate
		in.Create = &wa.GroupCreate{AgentID: agent, Name: name, Members: members}
	case !inv.isSet("agent") && uuidRE.MatchString(chat) && !inv.isSet("name") && len(members) > 0:
		in.Type = wa.GroupRequestTypeAddMembers
		in.AddMembers = &wa.GroupAddMembers{ChatID: chat, Members: members}
	case !inv.isSet("agent") && uuidRE.MatchString(chat) && len(members) == 0:
		in.Type = wa.GroupRequestTypeRename
		in.Rename = &wa.GroupRename{ChatID: chat, Name: name}
	default:
		return nil, usageError("use --agent --name --member, --chat --member, or --chat --name")
	}
	if err := validateGroupInput(&in); err != nil {
		return nil, err
	}
	return json.Marshal(in)
}

func validateGroupInput(in *wa.PreviewCreateGroupRequestInput) error {
	if in.Type == wa.GroupRequestTypeCreate && (in.Create == nil || strings.TrimSpace(in.Create.Name) == "") ||
		in.Type == wa.GroupRequestTypeRename && (in.Rename == nil || strings.TrimSpace(in.Rename.Name) == "") {
		return usageError("Enter a group name.")
	}
	if in.Create != nil && len(in.Create.Members) > 20 || in.AddMembers != nil && len(in.AddMembers.Members) > 20 {
		return usageError("Supply at most 20 members per request.")
	}
	return nil
}

func (inv *Invocation) printGroupPreview(raw jsontext.Value) bool {
	var p wa.PreviewCreateGroupRequestOutput
	if json.Unmarshal(raw, &p) != nil {
		return false
	}
	r, l := p.Review, p.Labels
	if r.Type.Validate() != nil || r.AgentID == "" || (r.Type != wa.GroupRequestTypeCreate && r.ChatID == "") ||
		(r.Type != wa.GroupRequestTypeAddMembers && l.RequestedName == "") || (r.Type != wa.GroupRequestTypeRename && len(r.Members) == 0) {
		return false
	}
	inv.Env.stderrf("Preview:\n  Operation: %s\n  Agent: %s (%s)\n", r.Type, l.AgentName, r.AgentID)
	if r.ChatID != "" {
		inv.Env.stderrf("  Current group: %s (%s)\n", l.ChatName, r.ChatID)
	}
	if l.RequestedName != "" {
		inv.Env.stderrf("  Requested name: %s\n", l.RequestedName)
	}
	for _, m := range r.Members {
		if m.Phone == "" {
			return false
		}
		suffix := ""
		if m.IsSuppressed {
			suffix = " (skipped: opted out)"
		}
		inv.Env.stderrf("  Member: %s%s\n", m.Phone, suffix)
	}
	return true
}

func groupFailure(r wa.GroupRequest) string {
	if r.Error != nil && r.Error.Code != "" {
		return "WhatsApp group request failed: " + r.Error.Code
	}
	return "WhatsApp group request failed"
}

func groupResult(raw jsontext.Value, correlation string) (json.RawMessage, wa.GroupRequest, error) {
	var receipt wa.GroupRequest
	record, err := httpx.ResultMember(raw, "group_request", correlation)
	if err != nil {
		return nil, receipt, err
	}
	if json.Unmarshal(record, &receipt) != nil || receipt.ID == "" || receipt.Status.Validate() != nil {
		return nil, receipt, output.Errorf(output.ExitUnclassified, output.CodeProtocol, "invalid group request result")
	}
	return record, receipt, nil
}

func (inv *Invocation) awaitGroupRequest(ctx context.Context, raw jsontext.Value) (any, error) {
	data, receipt, err := groupResult(raw, inv.Meta.CorrelationID)
	if err != nil {
		return nil, err
	}
	id := receipt.ID
	hint := "Check the request with gatherdeal whatsapp group-requests get " + id
	if !inv.boolean("no-wait") {
		get, err := waOperation(groupGet).connect(inv)
		if err != nil {
			return data, err
		}
		deadline := inv.Env.now().Add(5 * time.Minute)
		for i := 0; i < 150 && inv.Env.now().Before(deadline); i++ {
			if i > 0 {
				if err := inv.sleep(ctx, 2*time.Second); err != nil {
					return data, output.Errorf(output.ExitInterrupted, output.CodeInterrupted, "interrupted").WithCause(err).WithHint(hint)
				}
			}
			answer, corr, err := get(ctx, &wa.GetGroupRequestInput{GroupRequestID: id}, "")
			inv.Meta.CorrelationID = corr
			if err != nil {
				if receipt.Status == wa.GroupRequestStatusUnknown {
					hint = groupWarning + " " + hint
				}
				return data, output.AsError(auth.Explain(err)).WithHint(hint)
			}
			record, next, err := groupResult(answer, corr)
			if err != nil {
				return data, err
			}
			data, receipt = record, next
			if receipt.Status != wa.GroupRequestStatusPending {
				break
			}
		}
	}
	switch receipt.Status {
	case wa.GroupRequestStatusPending:
		return data, output.Errorf(output.ExitActionRequired, "CLI_GROUP_REQUEST_PENDING", "request pending. Check with gatherdeal whatsapp group-requests get %s", id)
	case wa.GroupRequestStatusFailed:
		return data, output.Errorf(output.ExitConflict, "CLI_GROUP_REQUEST_FAILED", "%s", groupFailure(receipt))
	case wa.GroupRequestStatusUnknown:
		return data, output.Errorf(output.ExitUnavailable, output.CodeWriteOutcomeUnknown, groupWarning)
	}
	return data, nil
}
