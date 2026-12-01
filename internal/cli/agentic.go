package cli

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"net/http"
	"strings"

	"github.com/gatherdeal/cli/contracts"
	agenticv1 "github.com/gatherdeal/cli/internal/generated/agentic/v1"
	"github.com/gatherdeal/cli/internal/httpx"
	"github.com/gatherdeal/cli/internal/output"
)

func agenticCommands() []*Command {
	var commands []*Command
	for _, b := range agenticv1.CLIBindings() {
		switch b.PublicID {
		case "agentic.agent_changesets.discard", "agentic.agent_changesets.publish",
			"agentic.agent_changesets.resume_publish", "agentic.agent_changesets.rollback":
		default:
			continue
		}
		op := contracts.MustOperation(b.PublicID)
		c := generatedCommand(op, b.Summary, b.HasBody, b.Arguments, nil, b.Bind, (*agenticv1.Client)(nil),
			func(inv *Invocation) (invokeInput, error) { return inv.agenticInvoker(b) })
		if c != nil {
			commands = append(commands, c)
		}
	}
	return commands
}

func (inv *Invocation) agenticInvoker(binding agenticv1.CLIBinding) (invokeInput, error) {
	t, err := inv.resolveTarget(false)
	if err != nil {
		return nil, err
	}
	cred, err := inv.loadCredential(t)
	if err != nil {
		return nil, err
	}
	base, ok := t.disc.ServiceURL(agenticv1.Service)
	if !ok {
		return nil, output.Errorf(output.ExitUnclassified, output.CodeServiceMissing, "%s does not advertise the Agentic API", t.origin)
	}
	root, ok := strings.CutSuffix(base, "/"+agenticv1.Version)
	if !ok {
		return nil, output.Errorf(output.ExitUnclassified, output.CodeDiscoveryInvalid, "unsupported Agentic base URL %s", base)
	}
	doer := &httpx.ResponseDoer{Next: inv.httpClient(t, cred.token)}
	client, err := agenticv1.NewClient(root, doer)
	if err != nil {
		return nil, output.Errorf(output.ExitUnclassified, output.CodeDiscoveryInvalid, "invalid Agentic base URL").WithCause(err)
	}
	return func(ctx context.Context, input any, key string) (jsontext.Value, string, error) {
		raw, err := binding.Invoke(ctx, client, input, key, httpx.AcceptConditionalDenial)
		if err == nil {
			return raw, doer.CorrelationID, nil
		}
		var problem *agenticv1.Problem
		var status *agenticv1.StatusError
		switch {
		case errors.As(err, &problem):
			err = httpx.ProblemError(&httpx.Problem{
				Type: problem.Type, Title: problem.Title, Status: problem.Status, Detail: problem.Detail,
				Instance: problem.Instance, Code: problem.Code, Retryable: problem.Retryable, RetryAfterMS: problem.RetryAfterMS,
				CorrelationID: problem.CorrelationID, Details: problem.Details, Errors: problem.Errors, ContentLanguage: problem.ContentLanguage,
			}, doer.Problem).WithCause(err)
		case errors.As(err, &status) && status.HTTPStatus >= http.StatusBadRequest && status.HTTPStatus < http.StatusInternalServerError:
			err = httpx.StatusError(status.HTTPStatus, status.CorrelationID).WithCause(err)
		default:
			err = output.UnknownWriteOutcome(err)
		}
		return raw, doer.CorrelationID, err
	}, nil
}
