package cli

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"net/http"
	"strings"

	"github.com/gatherdeal/cli/contracts"
	appointmentv1 "github.com/gatherdeal/cli/internal/generated/appointment/v1"
	"github.com/gatherdeal/cli/internal/httpx"
	"github.com/gatherdeal/cli/internal/output"
)

// appointmentSummaries say what the writes do beyond their names.
var appointmentSummaries = map[string]string{
	"appointment.bookings.create":     "Create a booking after showing its preview. The customer may be sent a message.",
	"appointment.bookings.reschedule": "Move a booking after showing its preview. The customer may be sent a message.",
	"appointment.bookings.cancel":     "Cancel a booking after showing its preview. The customer may be sent a message.",
	"appointment.bookings.record":     "Record an appointment that already took place. Take accepted_terms from preview-record.",
}

func appointmentCommands() []*Command {
	var commands []*Command
	for _, b := range appointmentv1.CLIBindings() {
		op := contracts.MustOperation(b.PublicID)
		if summary := appointmentSummaries[b.PublicID]; summary != "" {
			b.Summary = summary
		}
		var c *Command
		if op.ConfirmsPreview() {
			c = previewedCommand(b.Summary, appointmentOperation(b.PublicID), appointmentOperation(op.Elicitation.Preview))
		} else {
			c = generatedCommand(op, b.Summary, b.HasBody, b.Arguments, nil, b.Bind, (*appointmentv1.Client)(nil), appointmentConnect(b, op))
		}
		if c != nil {
			c.FilterFields = b.FilterFields
			commands = append(commands, c)
		}
	}
	return commands
}

func appointmentOperation(id string) boundOperation {
	for _, b := range appointmentv1.CLIBindings() {
		if b.PublicID == id {
			op := contracts.MustOperation(id)
			return boundOperation{op, b.HasBody, bindingArguments(b.Arguments), b.Bind, appointmentConnect(b, op), requestSchemas()[id]}
		}
	}
	panic("missing generated binding: " + id)
}

func appointmentConnect(b appointmentv1.CLIBinding, op contracts.Operation) func(*Invocation) (invokeInput, error) {
	return func(inv *Invocation) (invokeInput, error) {
		t, err := inv.resolveTarget(false)
		if err != nil {
			return nil, err
		}
		cred, err := inv.loadCredential(t)
		if err != nil {
			return nil, err
		}
		base, ok := t.disc.ServiceURL(appointmentv1.Service)
		if !ok {
			return nil, output.Errorf(output.ExitUnclassified, output.CodeServiceMissing, "%s does not advertise the Appointment API", t.origin)
		}
		root, ok := strings.CutSuffix(base, "/"+appointmentv1.Version)
		if !ok {
			return nil, output.Errorf(output.ExitUnclassified, output.CodeDiscoveryInvalid, "unsupported Appointment base URL %s", base)
		}
		next := inv.httpClient(t, cred.token)
		outlet := selectedOutlet(inv)
		return func(ctx context.Context, input any, key string) (jsontext.Value, string, error) {
			doer := &httpx.ResponseDoer{Next: next, OutletID: outlet}
			client, err := appointmentv1.NewClient(root, doer)
			if err != nil {
				return nil, "", output.Errorf(output.ExitUnclassified, output.CodeDiscoveryInvalid, "invalid Appointment base URL").WithCause(err)
			}
			raw, err := b.Invoke(ctx, client, input, key)
			if err != nil {
				err = doer.WithRetryAfter(appointmentError(ctx, doer, err, !op.ReadOnly()))
			}
			return raw, doer.CorrelationID, err
		}, nil
	}
}

// appointmentError classifies a failed call. Only a problem or a 4xx status
// tells that a write did not happen.
func appointmentError(ctx context.Context, doer *httpx.ResponseDoer, err error, write bool) error {
	var problem *appointmentv1.Problem
	if errors.As(err, &problem) {
		return httpx.ProblemError(&httpx.Problem{
			Type: problem.Type, Title: problem.Title, Status: problem.Status, Detail: problem.Detail,
			Instance: problem.Instance, Code: problem.Code, Retryable: problem.Retryable, RetryAfterMS: problem.RetryAfterMS,
			CorrelationID: problem.CorrelationID, Details: problem.Details, Errors: problem.Errors, ContentLanguage: problem.ContentLanguage,
		}, doer.Problem).WithCause(err)
	}
	var status *appointmentv1.StatusError
	if errors.As(err, &status) && (!write || status.HTTPStatus >= http.StatusBadRequest && status.HTTPStatus < http.StatusInternalServerError) {
		return httpx.StatusError(status.HTTPStatus, status.CorrelationID).WithCause(err)
	}
	if write {
		return output.UnknownWriteOutcome(err)
	}
	var protocol *appointmentv1.ProtocolError
	if errors.As(err, &protocol) {
		return httpx.ProtocolError(protocol.HTTPStatus, protocol.CorrelationID, protocol.Reason).WithCause(err)
	}
	return httpx.TransportError(ctx, err)
}
