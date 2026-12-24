package cli

import (
	"testing"

	"github.com/gatherdeal/cli/contracts"
)

func TestOptionalListParameterIsRepeatable(t *testing.T) {
	p := parameterFor(contracts.MustOperation("appointment.bookings.list"), bindingArgument{Name: "status", WireName: "status", In: "query"})
	if p.flag.Kind != kindStrings {
		t.Fatalf("status flag kind %q", p.flag.Kind)
	}
}
