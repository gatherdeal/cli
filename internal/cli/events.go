package cli

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode"

	"github.com/gatherdeal/cli/internal/crm"
	crmv1 "github.com/gatherdeal/cli/internal/generated/crm/v1"
	"github.com/gatherdeal/cli/internal/output"
)

// crmEventTypes returns the event names the contract declares.
func crmEventTypes() []string {
	return parameterIndex()["crm.events.subscribe"]["query/types"].Schema.Items.Enum
}

func crmEventsCommand() *Command {
	return &Command{
		Operation: "crm.events.subscribe",
		Summary:   "Stream CRM events as newline-delimited JSON.",
		Output:    "ndjson",
		Network:   true,
		Flags: append(append([]FlagSpec{}, targetFlags...),
			FlagSpec{Name: "types", Kind: kindStrings, Required: true, Usage: "Event names, comma-separated or repeated: " + strings.Join(crmEventTypes(), ", ") + ". Select together: contact = created, updated, deleted, merged; deal = created, updated, deleted; segment_membership = created, updated, deleted."},
			FlagSpec{Name: "cursor", Kind: kindString, Usage: "Resume after the last processed data or checkpoint frame cursor."},
			FlagSpec{Name: "max-events", Kind: kindInt, Usage: "Stop after this many data frames (0 streams until interrupted)."},
			flagOutlet,
		),
		Run: runCRMEvents,
	}
}

type crmEventFrame struct {
	Frame  string         `json:"frame"`
	Cursor string         `json:"cursor"`
	Event  crmv1.CRMEvent `json:"event"`
}

var errEventLimit = errors.New("event limit reached")

func runCRMEvents(ctx context.Context, inv *Invocation) (any, error) {
	input := &crmv1.FeedParams{}
	valid := crmEventTypes()
	for _, arg := range inv.list("types") {
		for name := range strings.SplitSeq(arg, ",") {
			if name = strings.TrimSpace(name); name != "" {
				if !slices.Contains(valid, name) {
					return nil, usageError("unknown event type %q; valid types: %s", name, strings.Join(valid, ", "))
				}
				input.Types = append(input.Types, name)
			}
		}
	}
	if len(input.Types) == 0 {
		return nil, usageError("--types requires at least one event name")
	}
	cursor := inv.str("cursor")
	if strings.ContainsFunc(cursor, unicode.IsControl) {
		return nil, usageError("--cursor contains a control character")
	}
	limit := inv.integer("max-events")
	if limit < 0 {
		return nil, usageError("--max-events must be zero or greater")
	}
	if err := validateOutlet(inv); err != nil {
		return nil, err
	}
	deps, err := inv.contactsDeps()
	if err != nil {
		return nil, err
	}
	client, err := crm.New(deps.HTTP, deps.BaseURL)
	if err != nil {
		return nil, err
	}
	var writeErr error
	writeFrame := func(frame crmEventFrame) error {
		writeErr = output.WriteLine(inv.Env.Stdout, frame, inv.Env.redact())
		return writeErr
	}
	count := 0
	err = client.SubscribeEvents(ctx, input, inv.str("outlet"), crmv1.Feed[crmv1.CRMEvent]{
		Cursor: cursor,
		OnCheckpoint: func(_ context.Context, cursor string) error {
			return writeFrame(crmEventFrame{Frame: "checkpoint", Cursor: cursor})
		},
		OnEvent: func(_ context.Context, event crmv1.CRMEvent, cursor string) error {
			if err := writeFrame(crmEventFrame{Frame: "data", Cursor: cursor, Event: event}); err != nil {
				return err
			}
			if limit > 0 {
				count++
				if count == limit {
					return errEventLimit
				}
			}
			return nil
		},
	})
	if writeErr != nil {
		return nil, output.Errorf(output.ExitUnclassified, output.CodeInternal, "cannot write CRM event stream: %v", writeErr).WithCause(writeErr)
	}
	if errors.Is(err, errEventLimit) || errors.Is(err, context.Canceled) {
		return nil, nil
	}
	var apiErr *output.Error
	if errors.As(err, &apiErr) && apiErr.Code == "BAD_REQUEST" {
		apiErr.Hint = "Select all lifecycle types of an entity; contacts include crm.contact.merged."
	}
	return nil, err
}
