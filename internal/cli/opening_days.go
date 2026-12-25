package cli

import (
	"context"
	"encoding/json/jsontext"

	"github.com/gatherdeal/cli/contracts"
	identityv1 "github.com/gatherdeal/cli/internal/generated/identity/v1"
	"github.com/gatherdeal/cli/internal/identity"
)

// openingDaysCommands read the hours that apply on each date. They sit beside
// the other outlet commands, without the app name.
var openingDaysCommands = map[string]struct {
	path    []string
	summary string
}{
	identity.OrganizationOpeningDaysOperation: {[]string{"organizations", "opening-days", "get"}, "Show the organization's opening hours on each date of a range."},
	identity.OutletOpeningDaysOperation:       {[]string{"outlets", "opening-days", "get"}, "Show the opening hours that apply to an outlet on each date of a range."},
}

func identityCommands() []*Command {
	var commands []*Command
	for _, b := range identityv1.CLIBindings() {
		presentation, ok := openingDaysCommands[b.PublicID]
		if !ok {
			continue // outlets list and get are written by hand.
		}
		op := contracts.MustOperation(b.PublicID)
		c := generatedCommand(op, presentation.summary, b.HasBody, b.Arguments, nil, b.Bind, (*identityv1.Client)(nil), identityConnect(b))
		c.Presentation = &CommandPresentation{Path: presentation.path}
		commands = append(commands, c)
	}
	return commands
}

func identityConnect(b identityv1.CLIBinding) func(*Invocation) (invokeInput, error) {
	return func(inv *Invocation) (invokeInput, error) {
		client, err := inv.identityClient()
		if err != nil {
			return nil, err
		}
		outlet := selectedOutlet(inv)
		return func(ctx context.Context, input any, _ string) (jsontext.Value, string, error) {
			return client.Invoke(ctx, b, input, outlet)
		}, nil
	}
}
