package cli

import (
	"context"
	"errors"
	"strings"
	"unicode"

	"github.com/gatherdeal/cli/internal/crm"
	crmv1 "github.com/gatherdeal/cli/internal/generated/crm/v1"
	"github.com/gatherdeal/cli/internal/output"
)

func crmEventsCommand() *Command {
	return &Command{
		Operation: "crm.events.subscribe",
		Summary:   "Stream CRM contact and deal events as newline-delimited JSON.",
		Output:    "ndjson",
		Network:   true,
		Flags: append(append([]FlagSpec{}, targetFlags...),
			FlagSpec{Name: "types", Kind: kindStrings, Required: true, Usage: "Exact event names, comma-separated or repeated. Select created, updated and deleted together for each entity."},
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
	for _, arg := range inv.list("types") {
		for name := range strings.SplitSeq(arg, ",") {
			if name = strings.TrimSpace(name); name != "" {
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
	return nil, err
}
