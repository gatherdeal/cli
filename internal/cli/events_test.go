package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gatherdeal/cli/internal/output"
	"github.com/gatherdeal/cli/internal/server"
)

const contactEventTypes = "crm.contact.created,crm.contact.updated,crm.contact.deleted"

func crmStreamEnv(t *testing.T, handle http.HandlerFunc) (*Env, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	fake := newFake(t, server.ProductionOrigin)
	te := newTestEnv(t, fake)
	token := server.TokenPrefix + strings.Repeat("a1", 25)
	te.vars[EnvToken] = token
	fake.crm = func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/crm/v1/events" ||
			r.Header.Get("Accept") != "text/event-stream" || r.Header.Get("Authorization") != "Bearer "+token {
			t.Errorf("unexpected feed request %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		handle(w, r)
	}
	stdout, stderr := new(bytes.Buffer), new(bytes.Buffer)
	return &Env{
		Stdout: stdout, Stderr: stderr, HTTPBase: fake.transport(),
		Getenv: func(k string) string { return te.vars[k] },
	}, stdout, stderr
}

func runCRMStreamTest(ctx context.Context, env *Env, flags ...string) int {
	return Run(ctx, env, append([]string{"crm", "events", "subscribe"}, flags...))
}

func TestCRMEventStreamResumesAndCountsData(t *testing.T) {
	const firstEvent = `{"id":"event-1","type":"crm.contact.deleted","timestamp":"2026-11-30T00:00:00Z","organization_id":"11111111-1111-4111-8111-111111111111","data":{"id":"22222222-2222-4222-8222-222222222222","revision":2}}`
	const secondEvent = `{"id":"event-2","type":"crm.contact.deleted","timestamp":"2026-11-30T00:00:01Z","organization_id":"11111111-1111-4111-8111-111111111111","data":{"id":"22222222-2222-4222-8222-222222222222","revision":3}}`
	env, stdout, stderr := crmStreamEnv(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query()["types"]; !slices.Equal(got, strings.Split(contactEventTypes, ",")) {
			t.Errorf("types = %v", got)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		switch cursor := r.Header.Get("Last-Event-ID"); cursor {
		case "prior":
			fmt.Fprintf(w, ": keepalive\n\nevent: checkpoint\nid: opening\ndata: {}\n\nevent: data\nid: first\ndata: %s\n\n", firstEvent)
		case "first":
			fmt.Fprintf(w, "event: checkpoint\nid: caught-up\ndata: {}\n\nevent: data\nid: second\ndata: %s\n\n", secondEvent)
		default:
			t.Errorf("unexpected resume cursor %q", cursor)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	exit := runCRMStreamTest(ctx, env, "--types", "crm.contact.created,crm.contact.updated", "--types", "crm.contact.deleted", "--cursor", "prior", "--max-events", "2")
	want := "{\"cursor\":\"opening\",\"event\":null,\"frame\":\"checkpoint\"}\n" +
		"{\"cursor\":\"first\",\"event\":{\"data\":{\"id\":\"22222222-2222-4222-8222-222222222222\",\"revision\":2},\"id\":\"event-1\",\"organization_id\":\"11111111-1111-4111-8111-111111111111\",\"timestamp\":\"2026-11-30T00:00:00Z\",\"type\":\"crm.contact.deleted\"},\"frame\":\"data\"}\n" +
		"{\"cursor\":\"caught-up\",\"event\":null,\"frame\":\"checkpoint\"}\n" +
		"{\"cursor\":\"second\",\"event\":{\"data\":{\"id\":\"22222222-2222-4222-8222-222222222222\",\"revision\":3},\"id\":\"event-2\",\"organization_id\":\"11111111-1111-4111-8111-111111111111\",\"timestamp\":\"2026-11-30T00:00:01Z\",\"type\":\"crm.contact.deleted\"},\"frame\":\"data\"}\n"
	if exit != 0 || stdout.String() != want || stderr.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, stdout, stderr)
	}
}

func TestCRMEventStreamTerminalProblem(t *testing.T) {
	for _, tc := range []struct {
		code   string
		status int
		exit   output.ExitCode
	}{
		{"FEED_RESYNC_REQUIRED", http.StatusGone, output.ExitConflict},
		{"FORBIDDEN", http.StatusForbidden, output.ExitDenied},
	} {
		for _, inStream := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/inStream=%t", tc.code, inStream), func(t *testing.T) {
				env, stdout, stderr := crmStreamEnv(t, func(w http.ResponseWriter, _ *http.Request) {
					if inStream {
						w.Header().Set("Content-Type", "text/event-stream")
						fmt.Fprint(w, "event: checkpoint\nid: opening\ndata: {}\n\nevent: error\ndata: ")
					} else {
						w.Header().Set("Content-Type", "application/problem+json")
						w.WriteHeader(tc.status)
					}
					fmt.Fprintf(w, "{\"type\":\"https://example.org/problem\",\"title\":\"Stream ended\",\"status\":%d,\"code\":%q,\"retryable\":false}\n\n", tc.status, tc.code)
				})
				ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
				defer cancel()
				exit := runCRMStreamTest(ctx, env, "--types", contactEventTypes)
				want := ""
				if inStream {
					want = "{\"cursor\":\"opening\",\"event\":null,\"frame\":\"checkpoint\"}\n"
				}
				if exit != int(tc.exit) || stdout.String() != want || !strings.Contains(stderr.String(), tc.code) {
					t.Fatalf("exit %d, stdout %q, stderr %q", exit, stdout, stderr)
				}
			})
		}
	}
}

func TestCRMEventStreamTypeGuidance(t *testing.T) {
	requests := 0
	env, _, stderr := crmStreamEnv(t, func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"type":"https://example.org/problem","title":"The request is invalid.","status":400,"code":"BAD_REQUEST","retryable":false}`)
	})
	exit := runCRMStreamTest(t.Context(), env, "--types", "contact.created")
	if exit != int(output.ExitUsage) || requests != 0 || !strings.Contains(stderr.String(), "crm.contact.merged") {
		t.Fatalf("unknown type: exit %d, requests %d, stderr %q", exit, requests, stderr)
	}
	stderr.Reset()
	exit = runCRMStreamTest(t.Context(), env, "--types", contactEventTypes)
	if exit != int(output.ExitUsage) || requests != 1 || !strings.Contains(stderr.String(), "hint: Select all lifecycle types of an entity; contacts include crm.contact.merged.") {
		t.Fatalf("rejected selection: exit %d, requests %d, stderr %q", exit, requests, stderr)
	}
}

type streamWriterFunc func([]byte) (int, error)

func (w streamWriterFunc) Write(p []byte) (int, error) { return w(p) }

func TestCRMEventStreamStop(t *testing.T) {
	for _, failWrite := range []bool{false, true} {
		t.Run(fmt.Sprintf("writeFailure=%t", failWrite), func(t *testing.T) {
			env, stdout, stderr := crmStreamEnv(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprint(w, "event: checkpoint\nid: opening\ndata: {}\n\n")
				if err := http.NewResponseController(w).Flush(); err != nil {
					t.Errorf("flush: %v", err)
					return
				}
				<-r.Context().Done()
			})
			deadline, stop := context.WithTimeout(t.Context(), 3*time.Second)
			defer stop()
			ctx, cancel := context.WithCancel(deadline)
			defer cancel()
			env.Stdout = streamWriterFunc(func(p []byte) (int, error) {
				if failWrite {
					return 0, io.ErrClosedPipe
				}
				n, err := stdout.Write(p)
				cancel()
				return n, err
			})
			exit := runCRMStreamTest(ctx, env, "--types", contactEventTypes)
			if failWrite {
				if exit != int(output.ExitUnclassified) || stdout.Len() != 0 || !strings.Contains(stderr.String(), "cannot write CRM event stream") {
					t.Fatalf("exit %d, stdout %q, stderr %q", exit, stdout, stderr)
				}
			} else if exit != 0 || !json.Valid(stdout.Bytes()) || stderr.Len() != 0 {
				t.Fatalf("exit %d, stdout %q, stderr %q", exit, stdout, stderr)
			}
		})
	}
}
