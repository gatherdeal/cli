// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:6af3be4a96d07edb2f14b41306ada5664900c628b479302c1810528c0f3f87c3.
package whatsappv1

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
	return "whatsapp: " + p.Code + " (HTTP " + strconv.Itoa(p.Status) + "): " + p.Title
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
	MinDate   string   `json:"min_date,omitempty"`
	MaxDate   string   `json:"max_date,omitempty"`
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
	Params    ViolationParams     `json:"params,omitzero"`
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
		Params: wire.Params,
		Detail: wire.Detail,
	}
	switch {
	case (wire.Pointer == nil) == (wire.Parameter == nil):
		return errors.New("whatsapp: violation must carry exactly one of pointer and parameter")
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
		Params: v.Params,
		Detail: v.Detail,
	}
	switch loc := v.location.(type) {
	case PointerLocation:
		wire.Pointer = &loc.Pointer
	case ParameterLocation:
		wire.Parameter = &violationParameter{In: loc.In, Name: loc.Name}
	default:
		return nil, errors.New("whatsapp: violation without a location")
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
	return "whatsapp: unexpected HTTP status " + strconv.Itoa(e.HTTPStatus)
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
	msg := "whatsapp: protocol error (HTTP " + strconv.Itoa(e.HTTPStatus) + "): " + e.Reason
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
	CodeBadRequest                                = "BAD_REQUEST"
	CodeBatchRejected                             = "BATCH_REJECTED"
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
	CodeForbidden                                 = "FORBIDDEN"
	CodeIdempotencyKeyConflict                    = "IDEMPOTENCY_KEY_CONFLICT"
	CodeIdempotencyKeyRequired                    = "IDEMPOTENCY_KEY_REQUIRED"
	CodeInternalError                             = "INTERNAL_ERROR"
	CodePaginationCursorInvalid                   = "PAGINATION_CURSOR_INVALID"
	CodePaginationParamsInvalid                   = "PAGINATION_PARAMS_INVALID"
	CodePreconditionFailed                        = "PRECONDITION_FAILED"
	CodePreconditionRequired                      = "PRECONDITION_REQUIRED"
	CodeRateLimited                               = "RATE_LIMITED"
	CodeReviewChanged                             = "REVIEW_CHANGED"
	CodeUnauthorized                              = "UNAUTHORIZED"
	CodeUnavailable                               = "UNAVAILABLE"
	CodeValidationFailed                          = "VALIDATION_FAILED"
	CodeWhatsAppAgentsFenced                      = "WHATSAPP_AGENTS_FENCED"
	CodeWhatsAppAgentFileNoOwner                  = "WHATSAPP_AGENT_FILE_NO_OWNER"
	CodeWhatsAppAgentLinked                       = "WHATSAPP_AGENT_LINKED"
	CodeWhatsAppAgentLoggedOut                    = "WHATSAPP_AGENT_LOGGED_OUT"
	CodeWhatsAppAgentNotFound                     = "WHATSAPP_AGENT_NOT_FOUND"
	CodeWhatsAppAgentNotReady                     = "WHATSAPP_AGENT_NOT_READY"
	CodeWhatsAppAgentOutletInvalid                = "WHATSAPP_AGENT_OUTLET_INVALID"
	CodeWhatsAppAgentPendingMessagesLimitReached  = "WHATSAPP_AGENT_PENDING_MESSAGES_LIMIT_REACHED"
	CodeWhatsAppAgentSlotLimitReached             = "WHATSAPP_AGENT_SLOT_LIMIT_REACHED"
	CodeWhatsAppBroadcastActiveLimitReached       = "WHATSAPP_BROADCAST_ACTIVE_LIMIT_REACHED"
	CodeWhatsAppBroadcastNotFound                 = "WHATSAPP_BROADCAST_NOT_FOUND"
	CodeWhatsAppBroadcastRecipientLimitReached    = "WHATSAPP_BROADCAST_RECIPIENT_LIMIT_REACHED"
	CodeWhatsAppBroadcastRecipientNotFound        = "WHATSAPP_BROADCAST_RECIPIENT_NOT_FOUND"
	CodeWhatsAppBroadcastSenderUnavailable        = "WHATSAPP_BROADCAST_SENDER_UNAVAILABLE"
	CodeWhatsAppBroadcastStateConflict            = "WHATSAPP_BROADCAST_STATE_CONFLICT"
	CodeWhatsAppBroadcastSuppressionNotFound      = "WHATSAPP_BROADCAST_SUPPRESSION_NOT_FOUND"
	CodeWhatsAppChatNotFound                      = "WHATSAPP_CHAT_NOT_FOUND"
	CodeWhatsAppChatOperationNotAllowed           = "WHATSAPP_CHAT_OPERATION_NOT_ALLOWED"
	CodeWhatsAppFileNotFound                      = "WHATSAPP_FILE_NOT_FOUND"
	CodeWhatsAppFileNotReady                      = "WHATSAPP_FILE_NOT_READY"
	CodeWhatsAppFileTooLarge                      = "WHATSAPP_FILE_TOO_LARGE"
	CodeWhatsAppFileTypeMismatch                  = "WHATSAPP_FILE_TYPE_MISMATCH"
	CodeWhatsAppFileUnavailable                   = "WHATSAPP_FILE_UNAVAILABLE"
	CodeWhatsAppGroupAdminRequired                = "WHATSAPP_GROUP_ADMIN_REQUIRED"
	CodeWhatsAppGroupInboxOff                     = "WHATSAPP_GROUP_INBOX_OFF"
	CodeWhatsAppGroupRequestsUnsupported          = "WHATSAPP_GROUP_REQUESTS_UNSUPPORTED"
	CodeWhatsAppGroupRequestBusy                  = "WHATSAPP_GROUP_REQUEST_BUSY"
	CodeWhatsAppGroupRequestLimitReached          = "WHATSAPP_GROUP_REQUEST_LIMIT_REACHED"
	CodeWhatsAppGroupRequestNotFound              = "WHATSAPP_GROUP_REQUEST_NOT_FOUND"
	CodeWhatsAppMediaNotFound                     = "WHATSAPP_MEDIA_NOT_FOUND"
	CodeWhatsAppMediaQueueFull                    = "WHATSAPP_MEDIA_QUEUE_FULL"
	CodeWhatsAppMediaUnavailable                  = "WHATSAPP_MEDIA_UNAVAILABLE"
	CodeWhatsAppMessageNotFound                   = "WHATSAPP_MESSAGE_NOT_FOUND"
	CodeWhatsAppMessageOperationNotAllowed        = "WHATSAPP_MESSAGE_OPERATION_NOT_ALLOWED"
	CodeWhatsAppMessagePriorityNotAllowed         = "WHATSAPP_MESSAGE_PRIORITY_NOT_ALLOWED"
	CodeWhatsAppMessageRuntimeUnsupported         = "WHATSAPP_MESSAGE_RUNTIME_UNSUPPORTED"
	CodeWhatsAppMessageTargetNotFound             = "WHATSAPP_MESSAGE_TARGET_NOT_FOUND"
	CodeWhatsAppMessageTargetNotSent              = "WHATSAPP_MESSAGE_TARGET_NOT_SENT"
	CodeWhatsAppRecipientSuppressed               = "WHATSAPP_RECIPIENT_SUPPRESSED"
	CodeWhatsAppRegistrationQueueFull             = "WHATSAPP_REGISTRATION_QUEUE_FULL"
	CodeWhatsAppSenderAgentNotFound               = "WHATSAPP_SENDER_AGENT_NOT_FOUND"
	CodeWhatsAppSystemAgentUnassignable           = "WHATSAPP_SYSTEM_AGENT_UNASSIGNABLE"
	CodeWhatsAppSystemAgentUnavailable            = "WHATSAPP_SYSTEM_AGENT_UNAVAILABLE"
	CodeWhatsAppTemplateLimitReached              = "WHATSAPP_TEMPLATE_LIMIT_REACHED"
	CodeWhatsAppTemplateNameTaken                 = "WHATSAPP_TEMPLATE_NAME_TAKEN"
	CodeWhatsAppTemplateNotFound                  = "WHATSAPP_TEMPLATE_NOT_FOUND"
	CodeWhatsAppTemplateRenderedTooLong           = "WHATSAPP_TEMPLATE_RENDERED_TOO_LONG"
)

// AsBatchRejectedDetails returns the typed details of the BATCH_REJECTED problem in err's chain.
// Missing or incompatible details return false.
func AsBatchRejectedDetails(err error) (BatchRejectedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeBatchRejected {
		var zero BatchRejectedDetails
		return zero, false
	}
	return decodeDetails[BatchRejectedDetails](p.Details, false)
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

// AsWhatsAppAgentNotFoundDetails returns the typed details of the WHATSAPP_AGENT_NOT_FOUND problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppAgentNotFoundDetails(err error) (AgentNotFoundDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppAgentNotFound {
		var zero AgentNotFoundDetails
		return zero, false
	}
	return decodeDetails[AgentNotFoundDetails](p.Details, false)
}

// AsWhatsAppAgentPendingMessagesLimitReachedDetails returns the typed details of the WHATSAPP_AGENT_PENDING_MESSAGES_LIMIT_REACHED problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppAgentPendingMessagesLimitReachedDetails(err error) (AgentPendingMessagesLimitReachedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppAgentPendingMessagesLimitReached {
		var zero AgentPendingMessagesLimitReachedDetails
		return zero, false
	}
	return decodeDetails[AgentPendingMessagesLimitReachedDetails](p.Details, false)
}

// AsWhatsAppBroadcastActiveLimitReachedDetails returns the typed details of the WHATSAPP_BROADCAST_ACTIVE_LIMIT_REACHED problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppBroadcastActiveLimitReachedDetails(err error) (BroadcastLimitReachedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppBroadcastActiveLimitReached {
		var zero BroadcastLimitReachedDetails
		return zero, false
	}
	return decodeDetails[BroadcastLimitReachedDetails](p.Details, false)
}

// AsWhatsAppBroadcastNotFoundDetails returns the typed details of the WHATSAPP_BROADCAST_NOT_FOUND problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppBroadcastNotFoundDetails(err error) (BroadcastNotFoundDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppBroadcastNotFound {
		var zero BroadcastNotFoundDetails
		return zero, false
	}
	return decodeDetails[BroadcastNotFoundDetails](p.Details, false)
}

// AsWhatsAppBroadcastRecipientLimitReachedDetails returns the typed details of the WHATSAPP_BROADCAST_RECIPIENT_LIMIT_REACHED problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppBroadcastRecipientLimitReachedDetails(err error) (BroadcastLimitReachedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppBroadcastRecipientLimitReached {
		var zero BroadcastLimitReachedDetails
		return zero, false
	}
	return decodeDetails[BroadcastLimitReachedDetails](p.Details, false)
}

// AsWhatsAppBroadcastSenderUnavailableDetails returns the typed details of the WHATSAPP_BROADCAST_SENDER_UNAVAILABLE problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppBroadcastSenderUnavailableDetails(err error) (BroadcastSenderUnavailableDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppBroadcastSenderUnavailable {
		var zero BroadcastSenderUnavailableDetails
		return zero, false
	}
	return decodeDetails[BroadcastSenderUnavailableDetails](p.Details, false)
}

// AsWhatsAppBroadcastStateConflictDetails returns the typed details of the WHATSAPP_BROADCAST_STATE_CONFLICT problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppBroadcastStateConflictDetails(err error) (BroadcastStateConflictDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppBroadcastStateConflict {
		var zero BroadcastStateConflictDetails
		return zero, false
	}
	return decodeDetails[BroadcastStateConflictDetails](p.Details, false)
}

// AsWhatsAppChatNotFoundDetails returns the typed details of the WHATSAPP_CHAT_NOT_FOUND problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppChatNotFoundDetails(err error) (ChatNotFoundDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppChatNotFound {
		var zero ChatNotFoundDetails
		return zero, false
	}
	return decodeDetails[ChatNotFoundDetails](p.Details, false)
}

// AsWhatsAppChatOperationNotAllowedDetails returns the typed details of the WHATSAPP_CHAT_OPERATION_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppChatOperationNotAllowedDetails(err error) (ChatOperationNotAllowedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppChatOperationNotAllowed {
		var zero ChatOperationNotAllowedDetails
		return zero, false
	}
	return decodeDetails[ChatOperationNotAllowedDetails](p.Details, false)
}

// AsWhatsAppFileTooLargeDetails returns the typed details of the WHATSAPP_FILE_TOO_LARGE problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppFileTooLargeDetails(err error) (FileTooLargeDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppFileTooLarge {
		var zero FileTooLargeDetails
		return zero, false
	}
	return decodeDetails[FileTooLargeDetails](p.Details, false)
}

// AsWhatsAppGroupInboxOffDetails returns the typed details of the WHATSAPP_GROUP_INBOX_OFF problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppGroupInboxOffDetails(err error) (GroupInboxOffDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppGroupInboxOff {
		var zero GroupInboxOffDetails
		return zero, false
	}
	return decodeDetails[GroupInboxOffDetails](p.Details, false)
}

// AsWhatsAppGroupRequestLimitReachedDetails returns the typed details of the WHATSAPP_GROUP_REQUEST_LIMIT_REACHED problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppGroupRequestLimitReachedDetails(err error) (GroupRequestLimitDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppGroupRequestLimitReached {
		var zero GroupRequestLimitDetails
		return zero, false
	}
	return decodeDetails[GroupRequestLimitDetails](p.Details, false)
}

// AsWhatsAppMessageOperationNotAllowedDetails returns the typed details of the WHATSAPP_MESSAGE_OPERATION_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppMessageOperationNotAllowedDetails(err error) (MessageOperationNotAllowedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppMessageOperationNotAllowed {
		var zero MessageOperationNotAllowedDetails
		return zero, false
	}
	return decodeDetails[MessageOperationNotAllowedDetails](p.Details, false)
}

// AsWhatsAppMessageTargetNotFoundDetails returns the typed details of the WHATSAPP_MESSAGE_TARGET_NOT_FOUND problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppMessageTargetNotFoundDetails(err error) (MessageTargetDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppMessageTargetNotFound {
		var zero MessageTargetDetails
		return zero, false
	}
	return decodeDetails[MessageTargetDetails](p.Details, false)
}

// AsWhatsAppMessageTargetNotSentDetails returns the typed details of the WHATSAPP_MESSAGE_TARGET_NOT_SENT problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppMessageTargetNotSentDetails(err error) (MessageTargetDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppMessageTargetNotSent {
		var zero MessageTargetDetails
		return zero, false
	}
	return decodeDetails[MessageTargetDetails](p.Details, false)
}

// AsWhatsAppTemplateLimitReachedDetails returns the typed details of the WHATSAPP_TEMPLATE_LIMIT_REACHED problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppTemplateLimitReachedDetails(err error) (TemplateLimitReachedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppTemplateLimitReached {
		var zero TemplateLimitReachedDetails
		return zero, false
	}
	return decodeDetails[TemplateLimitReachedDetails](p.Details, false)
}

// AsWhatsAppTemplateNotFoundDetails returns the typed details of the WHATSAPP_TEMPLATE_NOT_FOUND problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppTemplateNotFoundDetails(err error) (TemplateNotFoundDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppTemplateNotFound {
		var zero TemplateNotFoundDetails
		return zero, false
	}
	return decodeDetails[TemplateNotFoundDetails](p.Details, false)
}

// AsWhatsAppTemplateRenderedTooLongDetails returns the typed details of the WHATSAPP_TEMPLATE_RENDERED_TOO_LONG problem in err's chain.
// Missing or incompatible details return false.
func AsWhatsAppTemplateRenderedTooLongDetails(err error) (TemplateRenderedTooLongDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeWhatsAppTemplateRenderedTooLong {
		var zero TemplateRenderedTooLongDetails
		return zero, false
	}
	return decodeDetails[TemplateRenderedTooLongDetails](p.Details, false)
}

// BatchCreateBroadcastSuppressionsItemProblem is one item problem of BatchCreateBroadcastSuppressions (whatsapp.broadcast_suppressions.batch_create): one variant per code of its
// item-error set, or BatchCreateBroadcastSuppressionsItemOther. Switch on the concrete type.
type BatchCreateBroadcastSuppressionsItemProblem interface {
	// Item returns the item problem's common members.
	Item() ItemProblem
	isBatchCreateBroadcastSuppressionsItemProblem()
}

// BatchCreateBroadcastSuppressionsItemValidationFailed is a VALIDATION_FAILED item problem of BatchCreateBroadcastSuppressions.
// Its violations are ItemProblem.Violations().
type BatchCreateBroadcastSuppressionsItemValidationFailed struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateBroadcastSuppressionsItemValidationFailed) Item() ItemProblem {
	return v.ItemProblem
}
func (BatchCreateBroadcastSuppressionsItemValidationFailed) isBatchCreateBroadcastSuppressionsItemProblem() {
}

// BatchCreateBroadcastSuppressionsItemForbidden is a FORBIDDEN item problem of BatchCreateBroadcastSuppressions.
type BatchCreateBroadcastSuppressionsItemForbidden struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateBroadcastSuppressionsItemForbidden) Item() ItemProblem { return v.ItemProblem }
func (BatchCreateBroadcastSuppressionsItemForbidden) isBatchCreateBroadcastSuppressionsItemProblem() {
}

// BatchCreateBroadcastSuppressionsItemOther is an item problem of BatchCreateBroadcastSuppressions whose code this package does not know.
type BatchCreateBroadcastSuppressionsItemOther struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateBroadcastSuppressionsItemOther) Item() ItemProblem                            { return v.ItemProblem }
func (BatchCreateBroadcastSuppressionsItemOther) isBatchCreateBroadcastSuppressionsItemProblem() {}

// AsBatchCreateBroadcastSuppressionsItemProblems returns the typed item problems of a batch rejection BatchCreateBroadcastSuppressions answered.
// It returns false when err holds no problem with item problems, or when an
// item's details or violations do not decode.
func AsBatchCreateBroadcastSuppressionsItemProblems(err error) ([]BatchCreateBroadcastSuppressionsItemProblem, bool) {
	p, ok := asProblem(err)
	if !ok {
		return nil, false
	}
	items, ok := p.itemProblems()
	if !ok {
		return nil, false
	}
	out := make([]BatchCreateBroadcastSuppressionsItemProblem, 0, len(items))
	for _, item := range items {
		switch item.Code {
		case CodeValidationFailed:
			if _, ok := item.Violations(); !ok {
				return nil, false
			}
			out = append(out, BatchCreateBroadcastSuppressionsItemValidationFailed{ItemProblem: item})
		case CodeForbidden:
			out = append(out, BatchCreateBroadcastSuppressionsItemForbidden{ItemProblem: item})
		default:
			out = append(out, BatchCreateBroadcastSuppressionsItemOther{ItemProblem: item})
		}
	}
	return out, true
}
