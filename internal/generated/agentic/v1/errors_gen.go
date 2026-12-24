// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:c77ef93c75a022673f7703451051434e9d0f57ad2427c289699882b4b5afdae0.
package agenticv1

// The problem runtime of this package: RFC 9457 problem documents with the
// GatherDeal extension members, the header-aware response decoder every
// GatherDeal client shares, typed violations and item problems, the retry
// policy and the Accept-Language request option. The per-code constants and
// accessors of the published operations follow at the end of the file.

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ProblemMediaType is the media type of every error response.
const ProblemMediaType = "application/problem+json"

// Problem is an RFC 9457 problem document answered by the service: the error
// a call returns for every declared failure. Branch on Code (the Code*
// constants; a code this package does not list is still a valid Problem).
// Title and Detail are human-readable text in the language requested with
// [AcceptLanguage] and are never parsed. Read typed details with the
// As<Code>Details accessors, field violations with [Problem.Violations] and
// batch item problems with the As<Operation>ItemProblems accessors.
type Problem struct {
	// Type is https://docs.gatherdeal.ai/errors/<CODE>, one-to-one with Code.
	Type string `json:"type"`
	// Title is the code's constant summary, localized.
	Title string `json:"title"`
	// Status equals the HTTP status line.
	Status int `json:"status"`
	// Detail is occurrence-specific text, localized; empty when absent.
	Detail string `json:"detail,omitempty"`
	// Instance identifies the occurrence (urn:gatherdeal:request:<id>).
	Instance string `json:"instance,omitempty"`
	// Code is the discriminant.
	Code string `json:"code"`
	// Retryable reports a transient condition (429 and 503); see [ShouldRetry].
	Retryable bool `json:"retryable"`
	// RetryAfterMS is the server's retry hint in milliseconds, 0 when none.
	RetryAfterMS int64 `json:"retry_after_ms,omitempty"`
	// NotStarted reports that the API limiter refused the request before its
	// handler, so no business write of that request happened or will happen.
	// False means unknown.
	NotStarted bool `json:"not_started,omitempty"`
	// CorrelationID is the support lookup key of the occurrence (the
	// response's X-Correlation-Id header when the body carries none).
	CorrelationID string `json:"correlation_id,omitempty"`
	// Record names the durable record created by the failed call;
	// nil when absent or malformed.
	Record *ProblemRecord `json:"record,omitempty"`
	// Details is the code's raw details object, nil when absent. The
	// As<Code>Details accessors decode the declared shapes; the raw form
	// serves codes this package does not know.
	Details json.RawMessage `json:"details,omitempty"`
	// Errors is the raw "errors" member, nil when absent: violations for
	// VALIDATION_FAILED, item problems for batch codes. Read it with
	// [Problem.Violations] or the As<Operation>ItemProblems accessors.
	Errors json.RawMessage `json:"errors,omitempty"`
	// ContentLanguage is the response's Content-Language header: the
	// languages Title and Detail are written in.
	ContentLanguage string `json:"-"`
}

func (p *Problem) Error() string {
	return "agentic: " + p.Code + " (HTTP " + strconv.Itoa(p.Status) + "): " + p.Title
}

// Violations returns the field violations of a VALIDATION_FAILED problem.
// It returns false when the problem carries no violations or they do not
// decode.
func (p *Problem) Violations() ([]Violation, bool) {
	return decodeViolations(p.Errors)
}

// ProblemRecordKind is the kind of record the problem refers to.
// It names the read operation that resolves the id.
// Unknown values are kept as sent.
type ProblemRecordKind string

// Problem record kinds.
const (
	ProblemRecordKindInferenceRequest ProblemRecordKind = "inference_request"
)

// ProblemRecord names the durable record the failed call created.
type ProblemRecord struct {
	Kind ProblemRecordKind `json:"kind"`
	// ID is the record id, canonical lowercase UUID text.
	ID string `json:"id"`
}

// UnmarshalJSON reads the record leniently, so a problem never fails to
// decode because of it: anything other than an object with a snake_case
// kind and a canonical lowercase UUID id decodes as the zero value, which
// the response decoder reports as a nil [Problem.Record].
func (r *ProblemRecord) UnmarshalJSON(data []byte) error {
	type wire ProblemRecord
	var w wire
	*r = ProblemRecord{}
	if json.Unmarshal(data, &w) != nil || !validProblemRecordKind(string(w.Kind)) || !canonicalProblemRecordID(w.ID) {
		return nil
	}
	*r = ProblemRecord(w)
	return nil
}

func validProblemRecordKind(s string) bool {
	if s == "" || len(s) > 64 || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return false
		}
	}
	return true
}

func canonicalProblemRecordID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
				return false
			}
		}
	}
	return true
}

// ItemProblem is one rejected element of an atomic batch rejection: a
// problem without instance, correlation id or record, located by Index in the
// submitted array. Its Errors member holds violations only.
type ItemProblem struct {
	Index     int             `json:"index"`
	Type      string          `json:"type"`
	Title     string          `json:"title"`
	Status    int             `json:"status"`
	Detail    string          `json:"detail,omitempty"`
	Code      string          `json:"code"`
	Retryable bool            `json:"retryable"`
	Details   json.RawMessage `json:"details,omitempty"`
	Errors    json.RawMessage `json:"errors,omitempty"`
}

// Violations returns the field violations of a VALIDATION_FAILED item
// problem; their pointers are relative to the item ("#" is the item).
func (p ItemProblem) Violations() ([]Violation, bool) {
	return decodeViolations(p.Errors)
}

// ViolationRule is the rule a violation broke. Unknown values are kept as
// sent.
type ViolationRule string

// Violation rules.
const (
	ViolationRuleRequired     ViolationRule = "required"
	ViolationRuleType         ViolationRule = "type"
	ViolationRuleFormat       ViolationRule = "format"
	ViolationRuleMin          ViolationRule = "min"
	ViolationRuleMax          ViolationRule = "max"
	ViolationRuleMinLength    ViolationRule = "min_length"
	ViolationRuleMaxLength    ViolationRule = "max_length"
	ViolationRuleMinItems     ViolationRule = "min_items"
	ViolationRuleMaxItems     ViolationRule = "max_items"
	ViolationRuleEnum         ViolationRule = "enum"
	ViolationRulePattern      ViolationRule = "pattern"
	ViolationRuleUnique       ViolationRule = "unique"
	ViolationRuleUnknownField ViolationRule = "unknown_field"
	ViolationRuleInvalid      ViolationRule = "invalid"

	ViolationRuleNonCanonicalLanguage ViolationRule = "non_canonical_language"
	ViolationRuleDuplicateLanguage    ViolationRule = "duplicate_language"
	ViolationRuleNullValue            ViolationRule = "null_value"
	ViolationRuleBlankValue           ViolationRule = "blank_value"
	ViolationRuleNullMap              ViolationRule = "null_map"
)

// ViolationParams are the parameters of the broken rule.
type ViolationParams struct {
	Min       *float64 `json:"min,omitempty"`
	Max       *float64 `json:"max,omitempty"`
	MinLength *int     `json:"min_length,omitempty"`
	MaxLength *int     `json:"max_length,omitempty"`
	Allowed   []string `json:"allowed,omitempty"`
	Format    string   `json:"format,omitempty"`
}

// ParameterIn is the location of a request parameter.
type ParameterIn string

// Parameter locations.
const (
	ParameterInQuery  ParameterIn = "query"
	ParameterInPath   ParameterIn = "path"
	ParameterInHeader ParameterIn = "header"
)

// ViolationLocation locates a violation. It is sealed: the value is either
// a [PointerLocation] or a [ParameterLocation].
type ViolationLocation interface {
	violationLocation()
}

// PointerLocation locates a violation in the request body by a
// fragment-form JSON pointer ("#/phones/0/number"; "#" is the whole body).
type PointerLocation struct {
	Pointer string
}

// ParameterLocation locates a violation in a query, path or header
// parameter.
type ParameterLocation struct {
	In   ParameterIn
	Name string
}

func (PointerLocation) violationLocation()   {}
func (ParameterLocation) violationLocation() {}

// Violation is one field violation: exactly one location, the broken rule
// with its parameters, and a localized Detail.
type Violation struct {
	location ViolationLocation
	Rule     ViolationRule
	Params   ViolationParams
	Detail   string
}

// Location returns the violation's location: a [PointerLocation] or a
// [ParameterLocation].
func (v Violation) Location() ViolationLocation { return v.location }

type violationParameter struct {
	In   ParameterIn `json:"in"`
	Name string      `json:"name"`
}

type violationWire struct {
	Pointer   *string             `json:"pointer,omitempty"`
	Parameter *violationParameter `json:"parameter,omitempty"`
	Rule      ViolationRule       `json:"rule"`
	Params    *ViolationParams    `json:"params,omitempty"`
	Detail    string              `json:"detail"`
}

// UnmarshalJSON reads a violation entry, rejecting zero or two locations.
func (v *Violation) UnmarshalJSON(data []byte) error {
	var wire violationWire
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	out := Violation{
		Rule:   wire.Rule,
		Detail: wire.Detail,
	}
	if wire.Params != nil {
		out.Params = *wire.Params
	}
	switch {
	case (wire.Pointer == nil) == (wire.Parameter == nil):
		return errors.New("agentic: violation must carry exactly one of pointer and parameter")
	case wire.Pointer != nil:
		out.location = PointerLocation{Pointer: *wire.Pointer}
	default:
		out.location = ParameterLocation{In: wire.Parameter.In, Name: wire.Parameter.Name}
	}
	*v = out
	return nil
}

// MarshalJSON writes the violation entry with its single location.
func (v Violation) MarshalJSON() ([]byte, error) {
	wire := violationWire{
		Rule:   v.Rule,
		Detail: v.Detail,
	}
	if v.Params.Min != nil || v.Params.Max != nil || v.Params.MinLength != nil || v.Params.MaxLength != nil ||
		len(v.Params.Allowed) > 0 || v.Params.Format != "" {
		params := v.Params
		wire.Params = &params
	}
	switch loc := v.location.(type) {
	case PointerLocation:
		wire.Pointer = &loc.Pointer
	case ParameterLocation:
		wire.Parameter = &violationParameter{In: loc.In, Name: loc.Name}
	default:
		return nil, errors.New("agentic: violation without a location")
	}
	return json.Marshal(wire)
}

func decodeViolations(raw json.RawMessage) ([]Violation, bool) {
	if len(raw) == 0 {
		return nil, false
	}
	var out []Violation
	if err := json.Unmarshal(raw, &out); err != nil || len(out) == 0 {
		return nil, false
	}
	return out, true
}

// itemProblems decodes the item problems of p's errors member.
func (p *Problem) itemProblems() ([]ItemProblem, bool) {
	if len(p.Errors) == 0 {
		return nil, false
	}
	var raw []json.RawMessage
	if err := json.Unmarshal(p.Errors, &raw); err != nil || len(raw) == 0 {
		return nil, false
	}
	out := make([]ItemProblem, len(raw))
	for i, entry := range raw {
		var probe struct {
			Index *int `json:"index"`
		}
		if err := json.Unmarshal(entry, &probe); err != nil || probe.Index == nil {
			return nil, false
		}
		if err := json.Unmarshal(entry, &out[i]); err != nil || out[i].Code == "" {
			return nil, false
		}
	}
	return out, true
}

// decodeDetails decodes raw details into T. Absent details decode to the
// zero value only when every field of T is optional.
func decodeDetails[T any](raw json.RawMessage, optional bool) (T, bool) {
	var zero T
	if len(raw) == 0 || string(raw) == "null" {
		return zero, optional
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return zero, false
	}
	return out, true
}

// asProblem returns the *Problem in err's chain.
func asProblem(err error) (*Problem, bool) {
	var p *Problem
	if !errors.As(err, &p) || p == nil {
		return nil, false
	}
	return p, true
}

// StatusError is a non-2xx response without a problem document (a gateway
// HTML page, text/plain, an empty body). The status is the whole signal;
// the body is never surfaced.
type StatusError struct {
	HTTPStatus    int
	CorrelationID string
}

func (e *StatusError) Error() string {
	return "agentic: unexpected HTTP status " + strconv.Itoa(e.HTTPStatus)
}

// ProtocolError is a response that violates the success/problem contract: a
// problem document with a 2xx status, a malformed problem, a problem without
// a code or whose status differs from the status line, a 2xx response that is
// not a success envelope, or a body larger than [MaxResponseBytes]. Treat it
// as a server fault (5xx class). The body is never retained.
type ProtocolError struct {
	HTTPStatus    int
	CorrelationID string
	Reason        string
	Err           error
}

func (e *ProtocolError) Error() string {
	msg := "agentic: protocol error (HTTP " + strconv.Itoa(e.HTTPStatus) + "): " + e.Reason
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

func (e *ProtocolError) Unwrap() error {
	return e.Err
}

// decodeResponse applies the header-aware decode contract every GatherDeal
// client shares, decode(status, headers, body):
//
//  1. Content-Type is parsed structurally (case-insensitive type/subtype,
//     parameters such as charset ignored).
//  2. 2xx + application/problem+json is a [*ProtocolError]; any other 2xx
//     must be an application/json success envelope ({"status":"success"}),
//     decoded into out (an empty body is accepted when out is nil).
//  3. Non-2xx + application/problem+json is decoded into a [*Problem];
//     malformed JSON, a missing code, or a status different from the status
//     line is a [*ProtocolError].
//  4. Non-2xx + anything else is a [*StatusError].
func decodeResponse(status int, header http.Header, data []byte, out any) error {
	correlationID := header.Get(CorrelationHeader)
	fail := func(reason string, err error) error {
		return &ProtocolError{
			HTTPStatus:    status,
			CorrelationID: correlationID,
			Reason:        reason,
			Err:           err,
		}
	}
	media := mediaType(header.Get("Content-Type"))
	if status >= http.StatusOK && status < http.StatusMultipleChoices {
		switch {
		case media == ProblemMediaType:
			return fail("problem document with a success status", nil)
		case len(data) > MaxResponseBytes:
			return fail("response body exceeds MaxResponseBytes", nil)
		case len(data) == 0 && out == nil:
			return nil
		case media != "application/json":
			return fail("success response is not application/json", nil)
		}
		var env struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal(data, &env); err != nil {
			return fail("malformed success envelope", err)
		}
		if env.Status != "success" {
			return fail("2xx response is not a success envelope", nil)
		}
		if out == nil {
			return nil
		}
		if err := json.Unmarshal(data, out); err != nil {
			return fail("decode success payload", err)
		}
		return nil
	}
	if media != ProblemMediaType {
		return &StatusError{
			HTTPStatus:    status,
			CorrelationID: correlationID,
		}
	}
	if len(data) > MaxResponseBytes {
		return fail("response body exceeds MaxResponseBytes", nil)
	}
	var p Problem
	if err := json.Unmarshal(data, &p); err != nil {
		return fail("malformed problem document", err)
	}
	if p.Code == "" {
		return fail("problem document without a code", nil)
	}
	if p.Status != status {
		return fail("problem status differs from the status line", nil)
	}
	if p.Record != nil && p.Record.Kind == "" {
		p.Record = nil
	}
	if p.CorrelationID == "" {
		p.CorrelationID = correlationID
	}
	p.ContentLanguage = header.Get("Content-Language")
	return &p
}

// mediaType returns the lower-cased type/subtype of a Content-Type value.
func mediaType(contentType string) string {
	if contentType == "" {
		return ""
	}
	mt, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mt, _, _ = strings.Cut(contentType, ";")
		mt = strings.ToLower(strings.TrimSpace(mt))
	}
	return mt
}

// RequestOption adjusts one outgoing request.
type RequestOption func(*http.Request)

// AcceptLanguage asks the service for problem text (Title, Detail, violation
// details) in tag, a BCP 47 language tag or an Accept-Language list ("ms",
// "zh-Hant", "fr, ms;q=0.9"). The service serves en, ms, zh-Hans and
// zh-Hant and falls back to English; codes and details never change.
func AcceptLanguage(tag string) RequestOption {
	return func(req *http.Request) {
		if tag != "" {
			req.Header.Set("Accept-Language", tag)
		}
	}
}

// Retry limits of the shared retry policy.
const (
	RetryMaxAttempts = 3
	RetryBudget      = 15 * time.Second
	RetryBaseDelay   = 200 * time.Millisecond
	RetryMaxDelay    = 10 * time.Second
)

// RetryInput describes one finished attempt.
type RetryInput struct {
	// Method is the HTTP method.
	Method string
	// Idempotency is the operation's declared mode (safe, keyed, none or empty).
	Idempotency string
	// Keyed reports whether the request sent an Idempotency-Key.
	Keyed bool
	// Attempt is the 1-based number of the attempt that just finished.
	Attempt int
	// Elapsed is the time spent since the first attempt started.
	Elapsed time.Duration
	// Err is the attempt's result: nil, a transport error (no response), a
	// [*StatusError], a [*ProtocolError] or a [*Problem].
	Err error
}

// ShouldRetry applies the one problem-aware retry policy every GatherDeal
// client shares:
//
//	| Response                                   | Retry?                  |
//	| network error or timeout (no response)     | idempotent only         |
//	| 502, 503, 504 without a problem document   | idempotent only         |
//	| problem with retryable:true (429, 503)     | idempotent only         |
//	| the API limiter's 429 with not_started     | yes, whatever the call  |
//	| any other problem (incl. 500), protocol    | never                   |
//
// Idempotent: GET, HEAD, declared safe, or keyed and sent with a key; never a
// declared none. The limiter's mark speaks for its own attempt only.
//
// The delay is max(retry_after_ms, backoff) + random(0, 250 ms +
// retry_after_ms/4), backoff being 200 ms × 2ⁿ, jittered: never before the
// hint.
//
// Limits: RetryMaxAttempts attempts and no attempt started later than
// RetryBudget after the first. A server's retry_after_ms is never shortened:
// above RetryMaxDelay, or with a delay beyond the budget, the refusal is
// returned at once. It returns whether to retry and the delay.
func ShouldRetry(in RetryInput) (bool, time.Duration) {
	if in.Err == nil || in.Attempt >= RetryMaxAttempts {
		return false, 0
	}
	idempotent := retryEligible(in.Method, in.Idempotency, in.Keyed)
	backoff := retryJitter(RetryBaseDelay << max(in.Attempt-1, 0))
	var retry bool
	var hint time.Duration
	var statusErr *StatusError
	var protocolErr *ProtocolError
	switch problem, isProblem := asProblem(in.Err); {
	case errors.As(in.Err, &protocolErr):
		return false, 0
	case errors.As(in.Err, &statusErr):
		switch statusErr.HTTPStatus {
		case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			retry = idempotent
		}
	case isProblem:
		if !problem.Retryable {
			return false, 0
		}
		retry = idempotent || problem.NotStarted && problem.Status == http.StatusTooManyRequests &&
			problem.Code == "RATE_LIMITED"
		hint = time.Duration(problem.RetryAfterMS) * time.Millisecond
	default:
		// A transport error before any response.
		retry = idempotent
	}
	if !retry || hint > RetryMaxDelay {
		return false, 0
	}
	delay := max(backoff, hint) + rand.N(250*time.Millisecond+hint/4)
	if in.Elapsed+delay > RetryBudget {
		return false, 0
	}
	return true, delay
}

// retryEligible is shared with the standalone public Go SDK.
func retryEligible(method, idempotency string, keyed bool) bool {
	return idempotency != "none" && (method == "GET" || method == "HEAD" || idempotency == "safe" ||
		(idempotency == "keyed" && keyed))
}

// retryJitter returns d/2 + rand[0, d/2).
func retryJitter(d time.Duration) time.Duration {
	half := d / 2
	if half <= 0 {
		return d
	}
	return half + rand.N(half)
}

// Codes the published operations declare (their top-level and item-error
// sets, platform codes included).
const (
	CodeAgenticAgentNotFound                      = "AGENTIC_AGENT_NOT_FOUND"
	CodeAgenticBindingDisabled                    = "AGENTIC_BINDING_DISABLED"
	CodeAgenticBindingNotFound                    = "AGENTIC_BINDING_NOT_FOUND"
	CodeAgenticBundleUnavailable                  = "AGENTIC_BUNDLE_UNAVAILABLE"
	CodeAgenticChangesetItemKindUnsupported       = "AGENTIC_CHANGESET_ITEM_KIND_UNSUPPORTED"
	CodeAgenticChangesetItemNotFound              = "AGENTIC_CHANGESET_ITEM_NOT_FOUND"
	CodeAgenticChangesetLimitReached              = "AGENTIC_CHANGESET_LIMIT_REACHED"
	CodeAgenticChangesetNotFound                  = "AGENTIC_CHANGESET_NOT_FOUND"
	CodeAgenticChangesetNotOpen                   = "AGENTIC_CHANGESET_NOT_OPEN"
	CodeAgenticChangesetNotPublished              = "AGENTIC_CHANGESET_NOT_PUBLISHED"
	CodeAgenticChangesetNotPublishing             = "AGENTIC_CHANGESET_NOT_PUBLISHING"
	CodeAgenticChangesetPolicyCheckIncomplete     = "AGENTIC_CHANGESET_POLICY_CHECK_INCOMPLETE"
	CodeAgenticChangesetPreviewNotReady           = "AGENTIC_CHANGESET_PREVIEW_NOT_READY"
	CodeAgenticChangesetRevisionMismatch          = "AGENTIC_CHANGESET_REVISION_MISMATCH"
	CodeAgenticChangesetStale                     = "AGENTIC_CHANGESET_STALE"
	CodeAgenticChangesetTargetForbidden           = "AGENTIC_CHANGESET_TARGET_FORBIDDEN"
	CodeAgenticChangesetTargetReserved            = "AGENTIC_CHANGESET_TARGET_RESERVED"
	CodeAgenticDailyBudgetExhausted               = "AGENTIC_DAILY_BUDGET_EXHAUSTED"
	CodeAgenticEventPositionConflict              = "AGENTIC_EVENT_POSITION_CONFLICT"
	CodeAgenticExecutionClosed                    = "AGENTIC_EXECUTION_CLOSED"
	CodeAgenticExecutionConflict                  = "AGENTIC_EXECUTION_CONFLICT"
	CodeAgenticExecutionMismatch                  = "AGENTIC_EXECUTION_MISMATCH"
	CodeAgenticExecutionNotFound                  = "AGENTIC_EXECUTION_NOT_FOUND"
	CodeAgenticExecutionNotOperator               = "AGENTIC_EXECUTION_NOT_OPERATOR"
	CodeAgenticIdempotencyConflict                = "AGENTIC_IDEMPOTENCY_CONFLICT"
	CodeAgenticIdempotencyKeyReserved             = "AGENTIC_IDEMPOTENCY_KEY_RESERVED"
	CodeAgenticInputEmpty                         = "AGENTIC_INPUT_EMPTY"
	CodeAgenticInstructionNotFound                = "AGENTIC_INSTRUCTION_NOT_FOUND"
	CodeAgenticInstructionStale                   = "AGENTIC_INSTRUCTION_STALE"
	CodeAgenticInvocationExpired                  = "AGENTIC_INVOCATION_EXPIRED"
	CodeAgenticKnowledgeCuratorDisabled           = "AGENTIC_KNOWLEDGE_CURATOR_DISABLED"
	CodeAgenticKnowledgeCutoverInProgress         = "AGENTIC_KNOWLEDGE_CUTOVER_IN_PROGRESS"
	CodeAgenticKnowledgeDraftStale                = "AGENTIC_KNOWLEDGE_DRAFT_STALE"
	CodeAgenticKnowledgePublicationInProgress     = "AGENTIC_KNOWLEDGE_PUBLICATION_IN_PROGRESS"
	CodeAgenticKnowledgePublicationUnsettled      = "AGENTIC_KNOWLEDGE_PUBLICATION_UNSETTLED"
	CodeAgenticKnowledgePublishInProgress         = "AGENTIC_KNOWLEDGE_PUBLISH_IN_PROGRESS"
	CodeAgenticKnowledgeTopicInUse                = "AGENTIC_KNOWLEDGE_TOPIC_IN_USE"
	CodeAgenticKnowledgeUnavailable               = "AGENTIC_KNOWLEDGE_UNAVAILABLE"
	CodeAgenticLayerAgentUnknown                  = "AGENTIC_LAYER_AGENT_UNKNOWN"
	CodeAgenticMemberSimulationReplayRefused      = "AGENTIC_MEMBER_SIMULATION_REPLAY_REFUSED"
	CodeAgenticPolicyConflict                     = "AGENTIC_POLICY_CONFLICT"
	CodeAgenticPrereleaseForbidden                = "AGENTIC_PRERELEASE_FORBIDDEN"
	CodeAgenticProfileUnavailable                 = "AGENTIC_PROFILE_UNAVAILABLE"
	CodeAgenticSessionSourceMismatch              = "AGENTIC_SESSION_SOURCE_MISMATCH"
	CodeAgenticSessionSourceReserved              = "AGENTIC_SESSION_SOURCE_RESERVED"
	CodeAgenticSimulationAllowanceExhausted       = "AGENTIC_SIMULATION_ALLOWANCE_EXHAUSTED"
	CodeAgenticSimulationOutletMismatch           = "AGENTIC_SIMULATION_OUTLET_MISMATCH"
	CodeAgenticSimulationOutletRequired           = "AGENTIC_SIMULATION_OUTLET_REQUIRED"
	CodeAgenticSkillInvalid                       = "AGENTIC_SKILL_INVALID"
	CodeAgenticSkillNameOccupied                  = "AGENTIC_SKILL_NAME_OCCUPIED"
	CodeAgenticSkillNameReserved                  = "AGENTIC_SKILL_NAME_RESERVED"
	CodeAgenticSkillNotFound                      = "AGENTIC_SKILL_NOT_FOUND"
	CodeAgenticSkillStale                         = "AGENTIC_SKILL_STALE"
	CodeAgenticStaffDutyOccupied                  = "AGENTIC_STAFF_DUTY_OCCUPIED"
	CodeAgenticStaffNameOccupied                  = "AGENTIC_STAFF_NAME_OCCUPIED"
	CodeAgenticStaffNotFound                      = "AGENTIC_STAFF_NOT_FOUND"
	CodeAgenticStaffTunerDisabled                 = "AGENTIC_STAFF_TUNER_DISABLED"
	CodeAgenticStepNotFound                       = "AGENTIC_STEP_NOT_FOUND"
	CodeAgenticTriggerNotAllowed                  = "AGENTIC_TRIGGER_NOT_ALLOWED"
	CodeAgenticTurnNotFound                       = "AGENTIC_TURN_NOT_FOUND"
	CodeAgenticTurnTerminal                       = "AGENTIC_TURN_TERMINAL"
	CodeAgenticVersionNotAdmitted                 = "AGENTIC_VERSION_NOT_ADMITTED"
	CodeAgenticVersionNotFound                    = "AGENTIC_VERSION_NOT_FOUND"
	CodeBadRequest                                = "BAD_REQUEST"
	CodeClientUpgradeRequired                     = "CLIENT_UPGRADE_REQUIRED"
	CodeConflict                                  = "CONFLICT"
	CodeDelegatedAccessAudienceMismatch           = "DELEGATED_ACCESS_AUDIENCE_MISMATCH"
	CodeDelegatedAccessCredentialLocation         = "DELEGATED_ACCESS_CREDENTIAL_LOCATION"
	CodeDelegatedAccessEffectNotAllowed           = "DELEGATED_ACCESS_EFFECT_NOT_ALLOWED"
	CodeDelegatedAccessExpansionNotAllowed        = "DELEGATED_ACCESS_EXPANSION_NOT_ALLOWED"
	CodeDelegatedAccessFeatureNotEntitled         = "DELEGATED_ACCESS_FEATURE_NOT_ENTITLED"
	CodeDelegatedAccessFilterNotAllowed           = "DELEGATED_ACCESS_FILTER_NOT_ALLOWED"
	CodeDelegatedAccessImpersonationNotAllowed    = "DELEGATED_ACCESS_IMPERSONATION_NOT_ALLOWED"
	CodeDelegatedAccessInactive                   = "DELEGATED_ACCESS_INACTIVE"
	CodeDelegatedAccessKindNotAllowed             = "DELEGATED_ACCESS_KIND_NOT_ALLOWED"
	CodeDelegatedAccessOrganizationKeyNotAdmitted = "DELEGATED_ACCESS_ORGANIZATION_KEY_NOT_ADMITTED"
	CodeDelegatedAccessOrganizationMismatch       = "DELEGATED_ACCESS_ORGANIZATION_MISMATCH"
	CodeDelegatedAccessOutletNotAllowed           = "DELEGATED_ACCESS_OUTLET_NOT_ALLOWED"
	CodeDelegatedAccessPermissionDenied           = "DELEGATED_ACCESS_PERMISSION_DENIED"
	CodeDelegatedAccessPrincipalInactive          = "DELEGATED_ACCESS_PRINCIPAL_INACTIVE"
	CodeDelegatedAccessRouteNotAllowed            = "DELEGATED_ACCESS_ROUTE_NOT_ALLOWED"
	CodeDelegatedAccessTargetMismatch             = "DELEGATED_ACCESS_TARGET_MISMATCH"
	CodeDelegatedAccessUnsupported                = "DELEGATED_ACCESS_UNSUPPORTED"
	CodeFeatureNotEntitled                        = "FEATURE_NOT_ENTITLED"
	CodeForbidden                                 = "FORBIDDEN"
	CodeIdempotencyKeyConflict                    = "IDEMPOTENCY_KEY_CONFLICT"
	CodeIdempotencyKeyRequired                    = "IDEMPOTENCY_KEY_REQUIRED"
	CodeImpersonationNotAllowed                   = "IMPERSONATION_NOT_ALLOWED"
	CodeInternalError                             = "INTERNAL_ERROR"
	CodeNotFound                                  = "NOT_FOUND"
	CodePaginationCursorInvalid                   = "PAGINATION_CURSOR_INVALID"
	CodePaginationParamsInvalid                   = "PAGINATION_PARAMS_INVALID"
	CodePreconditionFailed                        = "PRECONDITION_FAILED"
	CodePreconditionRequired                      = "PRECONDITION_REQUIRED"
	CodeRateLimited                               = "RATE_LIMITED"
	CodeScopeErased                               = "SCOPE_ERASED"
	CodeUnauthorized                              = "UNAUTHORIZED"
	CodeUnavailable                               = "UNAVAILABLE"
	CodeValidationFailed                          = "VALIDATION_FAILED"
)

// AsAgenticChangesetStaleDetails returns the typed details of the AGENTIC_CHANGESET_STALE problem in err's chain.
// Missing or incompatible details return false.
func AsAgenticChangesetStaleDetails(err error) (ChangesetTargetConflict, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAgenticChangesetStale {
		var zero ChangesetTargetConflict
		return zero, false
	}
	return decodeDetails[ChangesetTargetConflict](p.Details, false)
}

// AsAgenticChangesetTargetForbiddenDetails returns the typed details of the AGENTIC_CHANGESET_TARGET_FORBIDDEN problem in err's chain.
// Missing or incompatible details return false.
func AsAgenticChangesetTargetForbiddenDetails(err error) (ChangesetTargetConflict, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAgenticChangesetTargetForbidden {
		var zero ChangesetTargetConflict
		return zero, false
	}
	return decodeDetails[ChangesetTargetConflict](p.Details, false)
}

// AsAgenticPolicyConflictDetails returns the typed details of the AGENTIC_POLICY_CONFLICT problem in err's chain.
// Absent details decode to the zero value; incompatible details return false.
func AsAgenticPolicyConflictDetails(err error) (AgentPolicyConflictDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAgenticPolicyConflict {
		var zero AgentPolicyConflictDetails
		return zero, false
	}
	return decodeDetails[AgentPolicyConflictDetails](p.Details, true)
}

// AsAgenticSimulationAllowanceExhaustedDetails returns the typed details of the AGENTIC_SIMULATION_ALLOWANCE_EXHAUSTED problem in err's chain.
// Missing or incompatible details return false.
func AsAgenticSimulationAllowanceExhaustedDetails(err error) (SimulationAllowanceDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAgenticSimulationAllowanceExhausted {
		var zero SimulationAllowanceDetails
		return zero, false
	}
	return decodeDetails[SimulationAllowanceDetails](p.Details, false)
}

// AsAgenticSkillInvalidDetails returns the typed details of the AGENTIC_SKILL_INVALID problem in err's chain.
// Missing or incompatible details return false.
func AsAgenticSkillInvalidDetails(err error) (AgentProblemsDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAgenticSkillInvalid {
		var zero AgentProblemsDetails
		return zero, false
	}
	return decodeDetails[AgentProblemsDetails](p.Details, false)
}

// AsAgenticSkillNameReservedDetails returns the typed details of the AGENTIC_SKILL_NAME_RESERVED problem in err's chain.
// Missing or incompatible details return false.
func AsAgenticSkillNameReservedDetails(err error) (AgentSkillNameReservedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAgenticSkillNameReserved {
		var zero AgentSkillNameReservedDetails
		return zero, false
	}
	return decodeDetails[AgentSkillNameReservedDetails](p.Details, false)
}

// AsClientUpgradeRequiredDetails returns the typed details of the CLIENT_UPGRADE_REQUIRED problem in err's chain.
// Missing or incompatible details return false.
func AsClientUpgradeRequiredDetails(err error) (ClientUpgradeRequiredDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeClientUpgradeRequired {
		var zero ClientUpgradeRequiredDetails
		return zero, false
	}
	return decodeDetails[ClientUpgradeRequiredDetails](p.Details, false)
}

// AsDelegatedAccessAudienceMismatchDetails returns the typed details of the DELEGATED_ACCESS_AUDIENCE_MISMATCH problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessAudienceMismatchDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessAudienceMismatch {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessCredentialLocationDetails returns the typed details of the DELEGATED_ACCESS_CREDENTIAL_LOCATION problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessCredentialLocationDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessCredentialLocation {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessEffectNotAllowedDetails returns the typed details of the DELEGATED_ACCESS_EFFECT_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessEffectNotAllowedDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessEffectNotAllowed {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessExpansionNotAllowedDetails returns the typed details of the DELEGATED_ACCESS_EXPANSION_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessExpansionNotAllowedDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessExpansionNotAllowed {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessFeatureNotEntitledDetails returns the typed details of the DELEGATED_ACCESS_FEATURE_NOT_ENTITLED problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessFeatureNotEntitledDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessFeatureNotEntitled {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessFilterNotAllowedDetails returns the typed details of the DELEGATED_ACCESS_FILTER_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessFilterNotAllowedDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessFilterNotAllowed {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessImpersonationNotAllowedDetails returns the typed details of the DELEGATED_ACCESS_IMPERSONATION_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessImpersonationNotAllowedDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessImpersonationNotAllowed {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessInactiveDetails returns the typed details of the DELEGATED_ACCESS_INACTIVE problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessInactiveDetails(err error) (DelegatedAccessInactiveDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessInactive {
		var zero DelegatedAccessInactiveDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessInactiveDetails](p.Details, false)
}

// AsDelegatedAccessKindNotAllowedDetails returns the typed details of the DELEGATED_ACCESS_KIND_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessKindNotAllowedDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessKindNotAllowed {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessOrganizationKeyNotAdmittedDetails returns the typed details of the DELEGATED_ACCESS_ORGANIZATION_KEY_NOT_ADMITTED problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessOrganizationKeyNotAdmittedDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessOrganizationKeyNotAdmitted {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessOrganizationMismatchDetails returns the typed details of the DELEGATED_ACCESS_ORGANIZATION_MISMATCH problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessOrganizationMismatchDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessOrganizationMismatch {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessOutletNotAllowedDetails returns the typed details of the DELEGATED_ACCESS_OUTLET_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessOutletNotAllowedDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessOutletNotAllowed {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessPermissionDeniedDetails returns the typed details of the DELEGATED_ACCESS_PERMISSION_DENIED problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessPermissionDeniedDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessPermissionDenied {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessPrincipalInactiveDetails returns the typed details of the DELEGATED_ACCESS_PRINCIPAL_INACTIVE problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessPrincipalInactiveDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessPrincipalInactive {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessRouteNotAllowedDetails returns the typed details of the DELEGATED_ACCESS_ROUTE_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessRouteNotAllowedDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessRouteNotAllowed {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessTargetMismatchDetails returns the typed details of the DELEGATED_ACCESS_TARGET_MISMATCH problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessTargetMismatchDetails(err error) (DelegatedAccessDeniedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessTargetMismatch {
		var zero DelegatedAccessDeniedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessDeniedDetails](p.Details, false)
}

// AsDelegatedAccessUnsupportedDetails returns the typed details of the DELEGATED_ACCESS_UNSUPPORTED problem in err's chain.
// Missing or incompatible details return false.
func AsDelegatedAccessUnsupportedDetails(err error) (DelegatedAccessUnsupportedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeDelegatedAccessUnsupported {
		var zero DelegatedAccessUnsupportedDetails
		return zero, false
	}
	return decodeDetails[DelegatedAccessUnsupportedDetails](p.Details, false)
}

// AsFeatureNotEntitledDetails returns the typed details of the FEATURE_NOT_ENTITLED problem in err's chain.
// Missing or incompatible details return false.
func AsFeatureNotEntitledDetails(err error) (FeatureNotEntitledDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeFeatureNotEntitled {
		var zero FeatureNotEntitledDetails
		return zero, false
	}
	return decodeDetails[FeatureNotEntitledDetails](p.Details, false)
}

// AsPaginationCursorInvalidDetails returns the typed details of the PAGINATION_CURSOR_INVALID problem in err's chain.
// Missing or incompatible details return false.
func AsPaginationCursorInvalidDetails(err error) (PaginationCursorInvalidDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodePaginationCursorInvalid {
		var zero PaginationCursorInvalidDetails
		return zero, false
	}
	return decodeDetails[PaginationCursorInvalidDetails](p.Details, false)
}

// AsPaginationParamsInvalidDetails returns the typed details of the PAGINATION_PARAMS_INVALID problem in err's chain.
// Missing or incompatible details return false.
func AsPaginationParamsInvalidDetails(err error) (PaginationParamsInvalidDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodePaginationParamsInvalid {
		var zero PaginationParamsInvalidDetails
		return zero, false
	}
	return decodeDetails[PaginationParamsInvalidDetails](p.Details, false)
}

// AsRateLimitedDetails returns the typed details of the RATE_LIMITED problem in err's chain.
// Absent details decode to the zero value; incompatible details return false.
func AsRateLimitedDetails(err error) (RateLimitedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeRateLimited {
		var zero RateLimitedDetails
		return zero, false
	}
	return decodeDetails[RateLimitedDetails](p.Details, true)
}
