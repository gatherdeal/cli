// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:cf2e43e19f083b0ce1bd88c9072cae77bdfdb669c87eeddf8946678b547103ad.
package crmv1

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
	return "crm: " + p.Code + " (HTTP " + strconv.Itoa(p.Status) + "): " + p.Title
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
		return errors.New("crm: violation must carry exactly one of pointer and parameter")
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
		return nil, errors.New("crm: violation without a location")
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
	return "crm: unexpected HTTP status " + strconv.Itoa(e.HTTPStatus)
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
	msg := "crm: protocol error (HTTP " + strconv.Itoa(e.HTTPStatus) + "): " + e.Reason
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
	CodeConfirmationRequired                      = "CONFIRMATION_REQUIRED"
	CodeConflict                                  = "CONFLICT"
	CodeCRMContactAccountNameMissing              = "CRM_CONTACT_ACCOUNT_NAME_MISSING"
	CodeCRMContactChildKindMismatch               = "CRM_CONTACT_CHILD_KIND_MISMATCH"
	CodeCRMContactEmailOccupied                   = "CRM_CONTACT_EMAIL_OCCUPIED"
	CodeCRMContactExpansionLimit                  = "CRM_CONTACT_EXPANSION_LIMIT"
	CodeCRMContactExternalEventConflict           = "CRM_CONTACT_EXTERNAL_EVENT_CONFLICT"
	CodeCRMContactFieldArchived                   = "CRM_CONTACT_FIELD_ARCHIVED"
	CodeCRMContactFieldValueOccupied              = "CRM_CONTACT_FIELD_VALUE_OCCUPIED"
	CodeCRMContactIdentifierNotApplicable         = "CRM_CONTACT_IDENTIFIER_NOT_APPLICABLE"
	CodeCRMContactLogNotFound                     = "CRM_CONTACT_LOG_NOT_FOUND"
	CodeCRMContactMasterOutletMissing             = "CRM_CONTACT_MASTER_OUTLET_MISSING"
	CodeCRMContactMerged                          = "CRM_CONTACT_MERGED"
	CodeCRMContactMergeAccountConflict            = "CRM_CONTACT_MERGE_ACCOUNT_CONFLICT"
	CodeCRMContactMergeAttributeConflict          = "CRM_CONTACT_MERGE_ATTRIBUTE_CONFLICT"
	CodeCRMContactMergeHoldsValue                 = "CRM_CONTACT_MERGE_HOLDS_VALUE"
	CodeCRMContactMergeIdentifierConflict         = "CRM_CONTACT_MERGE_IDENTIFIER_CONFLICT"
	CodeCRMContactMergeInProgress                 = "CRM_CONTACT_MERGE_IN_PROGRESS"
	CodeCRMContactMergeKindMismatch               = "CRM_CONTACT_MERGE_KIND_MISMATCH"
	CodeCRMContactMergeOwnContact                 = "CRM_CONTACT_MERGE_OWN_CONTACT"
	CodeCRMContactMergePreviewStale               = "CRM_CONTACT_MERGE_PREVIEW_STALE"
	CodeCRMContactMergePreviewUnavailable         = "CRM_CONTACT_MERGE_PREVIEW_UNAVAILABLE"
	CodeCRMContactMergeRecordsStay                = "CRM_CONTACT_MERGE_RECORDS_STAY"
	CodeCRMContactMergeSurvivorNotLinked          = "CRM_CONTACT_MERGE_SURVIVOR_NOT_LINKED"
	CodeCRMContactNotFound                        = "CRM_CONTACT_NOT_FOUND"
	CodeCRMContactOutletRequired                  = "CRM_CONTACT_OUTLET_REQUIRED"
	CodeCRMContactPhoneNotFound                   = "CRM_CONTACT_PHONE_NOT_FOUND"
	CodeCRMContactPhoneOccupied                   = "CRM_CONTACT_PHONE_OCCUPIED"
	CodeCRMContactPhoneOccupiedShareAvailable     = "CRM_CONTACT_PHONE_OCCUPIED_SHARE_AVAILABLE"
	CodeCRMContactReferralCircular                = "CRM_CONTACT_REFERRAL_CIRCULAR"
	CodeCRMContactReferrerNotAllowed              = "CRM_CONTACT_REFERRER_NOT_ALLOWED"
	CodeCRMContactTagAlreadyExists                = "CRM_CONTACT_TAG_ALREADY_EXISTS"
	CodeCRMContactTagGroupAlreadyExists           = "CRM_CONTACT_TAG_GROUP_ALREADY_EXISTS"
	CodeCRMContactTagGroupArchived                = "CRM_CONTACT_TAG_GROUP_ARCHIVED"
	CodeCRMContactTagGroupConflict                = "CRM_CONTACT_TAG_GROUP_CONFLICT"
	CodeCRMContactTagGroupNotFound                = "CRM_CONTACT_TAG_GROUP_NOT_FOUND"
	CodeCRMContactTagNotFound                     = "CRM_CONTACT_TAG_NOT_FOUND"
	CodeCRMContactVerifiedImmutable               = "CRM_CONTACT_VERIFIED_IMMUTABLE"
	CodeCRMDealContactNotFound                    = "CRM_DEAL_CONTACT_NOT_FOUND"
	CodeCRMDealCurrencyImmutable                  = "CRM_DEAL_CURRENCY_IMMUTABLE"
	CodeCRMDealCurrencyInvalid                    = "CRM_DEAL_CURRENCY_INVALID"
	CodeCRMDealOutletRequired                     = "CRM_DEAL_OUTLET_REQUIRED"
	CodeCRMFieldDefinitionLimit                   = "CRM_FIELD_DEFINITION_LIMIT"
	CodeCRMFieldDefinitionNotFound                = "CRM_FIELD_DEFINITION_NOT_FOUND"
	CodeCRMFileNotFound                           = "CRM_FILE_NOT_FOUND"
	CodeCRMLeadAlreadyOwned                       = "CRM_LEAD_ALREADY_OWNED"
	CodeCRMLeadContactNotPerson                   = "CRM_LEAD_CONTACT_NOT_PERSON"
	CodeCRMLeadContactNotVisible                  = "CRM_LEAD_CONTACT_NOT_VISIBLE"
	CodeCRMLeadHasDeal                            = "CRM_LEAD_HAS_DEAL"
	CodeCRMLeadNotFound                           = "CRM_LEAD_NOT_FOUND"
	CodeCRMLeadNotQualified                       = "CRM_LEAD_NOT_QUALIFIED"
	CodeCRMLeadTransitionInvalid                  = "CRM_LEAD_TRANSITION_INVALID"
	CodeCRMLeadUnresolved                         = "CRM_LEAD_UNRESOLVED"
	CodeCRMRelatedContactNotAllowed               = "CRM_RELATED_CONTACT_NOT_ALLOWED"
	CodeCRMSalesPipelineDealContactAlreadyExists  = "CRM_SALES_PIPELINE_DEAL_CONTACT_ALREADY_EXISTS"
	CodeCRMSalesPipelineDealNotFound              = "CRM_SALES_PIPELINE_DEAL_NOT_FOUND"
	CodeCRMSalesPipelineNotFound                  = "CRM_SALES_PIPELINE_NOT_FOUND"
	CodeCRMSalesPipelineStageLimit                = "CRM_SALES_PIPELINE_STAGE_LIMIT"
	CodeCRMSalesPipelineStageNotFound             = "CRM_SALES_PIPELINE_STAGE_NOT_FOUND"
	CodeCRMSegmentCriteriaNotAuthorized           = "CRM_SEGMENT_CRITERIA_NOT_AUTHORIZED"
	CodeCRMSegmentInvalid                         = "CRM_SEGMENT_INVALID"
	CodeCRMSegmentKindMismatch                    = "CRM_SEGMENT_KIND_MISMATCH"
	CodeCRMSegmentLimitReached                    = "CRM_SEGMENT_LIMIT_REACHED"
	CodeCRMSegmentNotFound                        = "CRM_SEGMENT_NOT_FOUND"
	CodeCRMSegmentSnapshotNotFound                = "CRM_SEGMENT_SNAPSHOT_NOT_FOUND"
	CodeCRMSegmentSnapshotNotReady                = "CRM_SEGMENT_SNAPSHOT_NOT_READY"
	CodeCRMTaskInvalidState                       = "CRM_TASK_INVALID_STATE"
	CodeCRMTaskNotFound                           = "CRM_TASK_NOT_FOUND"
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
	CodeFeedResyncRequired                        = "FEED_RESYNC_REQUIRED"
	CodeFindingsBlocked                           = "FINDINGS_BLOCKED"
	CodeForbidden                                 = "FORBIDDEN"
	CodeIdempotencyKeyConflict                    = "IDEMPOTENCY_KEY_CONFLICT"
	CodeIdempotencyKeyRequired                    = "IDEMPOTENCY_KEY_REQUIRED"
	CodeInternalError                             = "INTERNAL_ERROR"
	CodeNotFound                                  = "NOT_FOUND"
	CodePaginationCursorInvalid                   = "PAGINATION_CURSOR_INVALID"
	CodePaginationParamsInvalid                   = "PAGINATION_PARAMS_INVALID"
	CodePreconditionFailed                        = "PRECONDITION_FAILED"
	CodePreconditionRequired                      = "PRECONDITION_REQUIRED"
	CodeQuotaExceeded                             = "QUOTA_EXCEEDED"
	CodeRateLimited                               = "RATE_LIMITED"
	CodeUnauthorized                              = "UNAUTHORIZED"
	CodeUnavailable                               = "UNAVAILABLE"
	CodeValidationFailed                          = "VALIDATION_FAILED"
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

// AsCRMContactExpansionLimitDetails returns the typed details of the CRM_CONTACT_EXPANSION_LIMIT problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactExpansionLimitDetails(err error) (ContactExpansionLimitDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactExpansionLimit {
		var zero ContactExpansionLimitDetails
		return zero, false
	}
	return decodeDetails[ContactExpansionLimitDetails](p.Details, false)
}

// AsCRMContactFieldArchivedDetails returns the typed details of the CRM_CONTACT_FIELD_ARCHIVED problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactFieldArchivedDetails(err error) (ContactFieldArchivedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactFieldArchived {
		var zero ContactFieldArchivedDetails
		return zero, false
	}
	return decodeDetails[ContactFieldArchivedDetails](p.Details, false)
}

// AsCRMContactFieldValueOccupiedDetails returns the typed details of the CRM_CONTACT_FIELD_VALUE_OCCUPIED problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactFieldValueOccupiedDetails(err error) (ContactFieldValueOccupiedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactFieldValueOccupied {
		var zero ContactFieldValueOccupiedDetails
		return zero, false
	}
	return decodeDetails[ContactFieldValueOccupiedDetails](p.Details, false)
}

// AsCRMContactIdentifierNotApplicableDetails returns the typed details of the CRM_CONTACT_IDENTIFIER_NOT_APPLICABLE problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactIdentifierNotApplicableDetails(err error) (ContactIdentifierNotApplicableDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactIdentifierNotApplicable {
		var zero ContactIdentifierNotApplicableDetails
		return zero, false
	}
	return decodeDetails[ContactIdentifierNotApplicableDetails](p.Details, false)
}

// AsCRMContactMergedDetails returns the typed details of the CRM_CONTACT_MERGED problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactMergedDetails(err error) (ContactMergedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactMerged {
		var zero ContactMergedDetails
		return zero, false
	}
	return decodeDetails[ContactMergedDetails](p.Details, false)
}

// AsCRMContactMergeAttributeConflictDetails returns the typed details of the CRM_CONTACT_MERGE_ATTRIBUTE_CONFLICT problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactMergeAttributeConflictDetails(err error) (ContactMergeAttributeConflictDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactMergeAttributeConflict {
		var zero ContactMergeAttributeConflictDetails
		return zero, false
	}
	return decodeDetails[ContactMergeAttributeConflictDetails](p.Details, false)
}

// AsCRMContactMergeHoldsValueDetails returns the typed details of the CRM_CONTACT_MERGE_HOLDS_VALUE problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactMergeHoldsValueDetails(err error) (ContactMergeHoldingDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactMergeHoldsValue {
		var zero ContactMergeHoldingDetails
		return zero, false
	}
	return decodeDetails[ContactMergeHoldingDetails](p.Details, false)
}

// AsCRMContactMergeIdentifierConflictDetails returns the typed details of the CRM_CONTACT_MERGE_IDENTIFIER_CONFLICT problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactMergeIdentifierConflictDetails(err error) (ContactMergeIdentifierConflictDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactMergeIdentifierConflict {
		var zero ContactMergeIdentifierConflictDetails
		return zero, false
	}
	return decodeDetails[ContactMergeIdentifierConflictDetails](p.Details, false)
}

// AsCRMContactMergeInProgressDetails returns the typed details of the CRM_CONTACT_MERGE_IN_PROGRESS problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactMergeInProgressDetails(err error) (ContactMergeContactDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactMergeInProgress {
		var zero ContactMergeContactDetails
		return zero, false
	}
	return decodeDetails[ContactMergeContactDetails](p.Details, false)
}

// AsCRMContactMergeOwnContactDetails returns the typed details of the CRM_CONTACT_MERGE_OWN_CONTACT problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactMergeOwnContactDetails(err error) (ContactMergeContactDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactMergeOwnContact {
		var zero ContactMergeContactDetails
		return zero, false
	}
	return decodeDetails[ContactMergeContactDetails](p.Details, false)
}

// AsCRMContactMergePreviewUnavailableDetails returns the typed details of the CRM_CONTACT_MERGE_PREVIEW_UNAVAILABLE problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactMergePreviewUnavailableDetails(err error) (ContactMergeUnavailableDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactMergePreviewUnavailable {
		var zero ContactMergeUnavailableDetails
		return zero, false
	}
	return decodeDetails[ContactMergeUnavailableDetails](p.Details, false)
}

// AsCRMContactMergeRecordsStayDetails returns the typed details of the CRM_CONTACT_MERGE_RECORDS_STAY problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactMergeRecordsStayDetails(err error) (ContactMergeHoldingDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactMergeRecordsStay {
		var zero ContactMergeHoldingDetails
		return zero, false
	}
	return decodeDetails[ContactMergeHoldingDetails](p.Details, false)
}

// AsCRMContactPhoneOccupiedShareAvailableDetails returns the typed details of the CRM_CONTACT_PHONE_OCCUPIED_SHARE_AVAILABLE problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactPhoneOccupiedShareAvailableDetails(err error) (ContactPhoneOccupiedShareAvailableDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactPhoneOccupiedShareAvailable {
		var zero ContactPhoneOccupiedShareAvailableDetails
		return zero, false
	}
	return decodeDetails[ContactPhoneOccupiedShareAvailableDetails](p.Details, false)
}

// AsCRMContactTagGroupConflictDetails returns the typed details of the CRM_CONTACT_TAG_GROUP_CONFLICT problem in err's chain.
// Missing or incompatible details return false.
func AsCRMContactTagGroupConflictDetails(err error) (ContactTagGroupConflictDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMContactTagGroupConflict {
		var zero ContactTagGroupConflictDetails
		return zero, false
	}
	return decodeDetails[ContactTagGroupConflictDetails](p.Details, false)
}

// AsCRMDealContactNotFoundDetails returns the typed details of the CRM_DEAL_CONTACT_NOT_FOUND problem in err's chain.
// Absent details decode to the zero value; incompatible details return false.
func AsCRMDealContactNotFoundDetails(err error) (ReferenceNotFoundDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMDealContactNotFound {
		var zero ReferenceNotFoundDetails
		return zero, false
	}
	return decodeDetails[ReferenceNotFoundDetails](p.Details, true)
}

// AsCRMDealOutletRequiredDetails returns the typed details of the CRM_DEAL_OUTLET_REQUIRED problem in err's chain.
// Absent details decode to the zero value; incompatible details return false.
func AsCRMDealOutletRequiredDetails(err error) (OutletRequiredDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMDealOutletRequired {
		var zero OutletRequiredDetails
		return zero, false
	}
	return decodeDetails[OutletRequiredDetails](p.Details, true)
}

// AsCRMFieldDefinitionLimitDetails returns the typed details of the CRM_FIELD_DEFINITION_LIMIT problem in err's chain.
// Missing or incompatible details return false.
func AsCRMFieldDefinitionLimitDetails(err error) (FieldDefinitionLimitDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMFieldDefinitionLimit {
		var zero FieldDefinitionLimitDetails
		return zero, false
	}
	return decodeDetails[FieldDefinitionLimitDetails](p.Details, false)
}

// AsCRMFileNotFoundDetails returns the typed details of the CRM_FILE_NOT_FOUND problem in err's chain.
// Absent details decode to the zero value; incompatible details return false.
func AsCRMFileNotFoundDetails(err error) (ReferenceNotFoundDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMFileNotFound {
		var zero ReferenceNotFoundDetails
		return zero, false
	}
	return decodeDetails[ReferenceNotFoundDetails](p.Details, true)
}

// AsCRMLeadAlreadyOwnedDetails returns the typed details of the CRM_LEAD_ALREADY_OWNED problem in err's chain.
// Missing or incompatible details return false.
func AsCRMLeadAlreadyOwnedDetails(err error) (LeadAlreadyOwnedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMLeadAlreadyOwned {
		var zero LeadAlreadyOwnedDetails
		return zero, false
	}
	return decodeDetails[LeadAlreadyOwnedDetails](p.Details, false)
}

// AsCRMLeadTransitionInvalidDetails returns the typed details of the CRM_LEAD_TRANSITION_INVALID problem in err's chain.
// Missing or incompatible details return false.
func AsCRMLeadTransitionInvalidDetails(err error) (LeadTransitionInvalidDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMLeadTransitionInvalid {
		var zero LeadTransitionInvalidDetails
		return zero, false
	}
	return decodeDetails[LeadTransitionInvalidDetails](p.Details, false)
}

// AsCRMSalesPipelineStageLimitDetails returns the typed details of the CRM_SALES_PIPELINE_STAGE_LIMIT problem in err's chain.
// Missing or incompatible details return false.
func AsCRMSalesPipelineStageLimitDetails(err error) (SalesPipelineStageLimitDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMSalesPipelineStageLimit {
		var zero SalesPipelineStageLimitDetails
		return zero, false
	}
	return decodeDetails[SalesPipelineStageLimitDetails](p.Details, false)
}

// AsCRMSegmentLimitReachedDetails returns the typed details of the CRM_SEGMENT_LIMIT_REACHED problem in err's chain.
// Missing or incompatible details return false.
func AsCRMSegmentLimitReachedDetails(err error) (SegmentLimitDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeCRMSegmentLimitReached {
		var zero SegmentLimitDetails
		return zero, false
	}
	return decodeDetails[SegmentLimitDetails](p.Details, false)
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

// AsQuotaExceededDetails returns the typed details of the QUOTA_EXCEEDED problem in err's chain.
// Missing or incompatible details return false.
func AsQuotaExceededDetails(err error) (QuotaExceededDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeQuotaExceeded {
		var zero QuotaExceededDetails
		return zero, false
	}
	return decodeDetails[QuotaExceededDetails](p.Details, false)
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

// BatchCreateContactLogsItemProblem is one item problem of BatchCreateContactLogs (crm.contact_logs.batch_create): one variant per code of its
// item-error set, or BatchCreateContactLogsItemOther. Switch on the concrete type.
type BatchCreateContactLogsItemProblem interface {
	// Item returns the item problem's common members.
	Item() ItemProblem
	isBatchCreateContactLogsItemProblem()
}

// BatchCreateContactLogsItemCRMContactNotFound is a CRM_CONTACT_NOT_FOUND item problem of BatchCreateContactLogs.
type BatchCreateContactLogsItemCRMContactNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactLogsItemCRMContactNotFound) Item() ItemProblem                  { return v.ItemProblem }
func (BatchCreateContactLogsItemCRMContactNotFound) isBatchCreateContactLogsItemProblem() {}

// BatchCreateContactLogsItemValidationFailed is a VALIDATION_FAILED item problem of BatchCreateContactLogs.
// Its violations are ItemProblem.Violations().
type BatchCreateContactLogsItemValidationFailed struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactLogsItemValidationFailed) Item() ItemProblem                  { return v.ItemProblem }
func (BatchCreateContactLogsItemValidationFailed) isBatchCreateContactLogsItemProblem() {}

// BatchCreateContactLogsItemForbidden is a FORBIDDEN item problem of BatchCreateContactLogs.
type BatchCreateContactLogsItemForbidden struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactLogsItemForbidden) Item() ItemProblem                  { return v.ItemProblem }
func (BatchCreateContactLogsItemForbidden) isBatchCreateContactLogsItemProblem() {}

// BatchCreateContactLogsItemOther is an item problem of BatchCreateContactLogs whose code this package does not know.
type BatchCreateContactLogsItemOther struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactLogsItemOther) Item() ItemProblem                  { return v.ItemProblem }
func (BatchCreateContactLogsItemOther) isBatchCreateContactLogsItemProblem() {}

// AsBatchCreateContactLogsItemProblems returns the typed item problems of a batch rejection BatchCreateContactLogs answered.
// It returns false when err holds no problem with item problems, or when an
// item's details or violations do not decode.
func AsBatchCreateContactLogsItemProblems(err error) ([]BatchCreateContactLogsItemProblem, bool) {
	p, ok := asProblem(err)
	if !ok {
		return nil, false
	}
	items, ok := p.itemProblems()
	if !ok {
		return nil, false
	}
	out := make([]BatchCreateContactLogsItemProblem, 0, len(items))
	for _, item := range items {
		switch item.Code {
		case CodeCRMContactNotFound:
			out = append(out, BatchCreateContactLogsItemCRMContactNotFound{ItemProblem: item})
		case CodeValidationFailed:
			if _, ok := item.Violations(); !ok {
				return nil, false
			}
			out = append(out, BatchCreateContactLogsItemValidationFailed{ItemProblem: item})
		case CodeForbidden:
			out = append(out, BatchCreateContactLogsItemForbidden{ItemProblem: item})
		default:
			out = append(out, BatchCreateContactLogsItemOther{ItemProblem: item})
		}
	}
	return out, true
}

// BatchAddContactTagAssignmentsItemProblem is one item problem of BatchAddContactTagAssignments (crm.contact_tag_assignments.batch_add): one variant per code of its
// item-error set, or BatchAddContactTagAssignmentsItemOther. Switch on the concrete type.
type BatchAddContactTagAssignmentsItemProblem interface {
	// Item returns the item problem's common members.
	Item() ItemProblem
	isBatchAddContactTagAssignmentsItemProblem()
}

// BatchAddContactTagAssignmentsItemCRMContactNotFound is a CRM_CONTACT_NOT_FOUND item problem of BatchAddContactTagAssignments.
type BatchAddContactTagAssignmentsItemCRMContactNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddContactTagAssignmentsItemCRMContactNotFound) Item() ItemProblem { return v.ItemProblem }
func (BatchAddContactTagAssignmentsItemCRMContactNotFound) isBatchAddContactTagAssignmentsItemProblem() {
}

// BatchAddContactTagAssignmentsItemCRMContactTagNotFound is a CRM_CONTACT_TAG_NOT_FOUND item problem of BatchAddContactTagAssignments.
type BatchAddContactTagAssignmentsItemCRMContactTagNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddContactTagAssignmentsItemCRMContactTagNotFound) Item() ItemProblem {
	return v.ItemProblem
}
func (BatchAddContactTagAssignmentsItemCRMContactTagNotFound) isBatchAddContactTagAssignmentsItemProblem() {
}

// BatchAddContactTagAssignmentsItemCRMContactTagGroupArchived is a CRM_CONTACT_TAG_GROUP_ARCHIVED item problem of BatchAddContactTagAssignments.
type BatchAddContactTagAssignmentsItemCRMContactTagGroupArchived struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddContactTagAssignmentsItemCRMContactTagGroupArchived) Item() ItemProblem {
	return v.ItemProblem
}
func (BatchAddContactTagAssignmentsItemCRMContactTagGroupArchived) isBatchAddContactTagAssignmentsItemProblem() {
}

// BatchAddContactTagAssignmentsItemValidationFailed is a VALIDATION_FAILED item problem of BatchAddContactTagAssignments.
// Its violations are ItemProblem.Violations().
type BatchAddContactTagAssignmentsItemValidationFailed struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddContactTagAssignmentsItemValidationFailed) Item() ItemProblem { return v.ItemProblem }
func (BatchAddContactTagAssignmentsItemValidationFailed) isBatchAddContactTagAssignmentsItemProblem() {
}

// BatchAddContactTagAssignmentsItemForbidden is a FORBIDDEN item problem of BatchAddContactTagAssignments.
type BatchAddContactTagAssignmentsItemForbidden struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddContactTagAssignmentsItemForbidden) Item() ItemProblem                         { return v.ItemProblem }
func (BatchAddContactTagAssignmentsItemForbidden) isBatchAddContactTagAssignmentsItemProblem() {}

// BatchAddContactTagAssignmentsItemOther is an item problem of BatchAddContactTagAssignments whose code this package does not know.
type BatchAddContactTagAssignmentsItemOther struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddContactTagAssignmentsItemOther) Item() ItemProblem                         { return v.ItemProblem }
func (BatchAddContactTagAssignmentsItemOther) isBatchAddContactTagAssignmentsItemProblem() {}

// AsBatchAddContactTagAssignmentsItemProblems returns the typed item problems of a batch rejection BatchAddContactTagAssignments answered.
// It returns false when err holds no problem with item problems, or when an
// item's details or violations do not decode.
func AsBatchAddContactTagAssignmentsItemProblems(err error) ([]BatchAddContactTagAssignmentsItemProblem, bool) {
	p, ok := asProblem(err)
	if !ok {
		return nil, false
	}
	items, ok := p.itemProblems()
	if !ok {
		return nil, false
	}
	out := make([]BatchAddContactTagAssignmentsItemProblem, 0, len(items))
	for _, item := range items {
		switch item.Code {
		case CodeCRMContactNotFound:
			out = append(out, BatchAddContactTagAssignmentsItemCRMContactNotFound{ItemProblem: item})
		case CodeCRMContactTagNotFound:
			out = append(out, BatchAddContactTagAssignmentsItemCRMContactTagNotFound{ItemProblem: item})
		case CodeCRMContactTagGroupArchived:
			out = append(out, BatchAddContactTagAssignmentsItemCRMContactTagGroupArchived{ItemProblem: item})
		case CodeValidationFailed:
			if _, ok := item.Violations(); !ok {
				return nil, false
			}
			out = append(out, BatchAddContactTagAssignmentsItemValidationFailed{ItemProblem: item})
		case CodeForbidden:
			out = append(out, BatchAddContactTagAssignmentsItemForbidden{ItemProblem: item})
		default:
			out = append(out, BatchAddContactTagAssignmentsItemOther{ItemProblem: item})
		}
	}
	return out, true
}

// BatchRemoveContactTagAssignmentsItemProblem is one item problem of BatchRemoveContactTagAssignments (crm.contact_tag_assignments.batch_remove): one variant per code of its
// item-error set, or BatchRemoveContactTagAssignmentsItemOther. Switch on the concrete type.
type BatchRemoveContactTagAssignmentsItemProblem interface {
	// Item returns the item problem's common members.
	Item() ItemProblem
	isBatchRemoveContactTagAssignmentsItemProblem()
}

// BatchRemoveContactTagAssignmentsItemCRMContactNotFound is a CRM_CONTACT_NOT_FOUND item problem of BatchRemoveContactTagAssignments.
type BatchRemoveContactTagAssignmentsItemCRMContactNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchRemoveContactTagAssignmentsItemCRMContactNotFound) Item() ItemProblem {
	return v.ItemProblem
}
func (BatchRemoveContactTagAssignmentsItemCRMContactNotFound) isBatchRemoveContactTagAssignmentsItemProblem() {
}

// BatchRemoveContactTagAssignmentsItemCRMContactTagNotFound is a CRM_CONTACT_TAG_NOT_FOUND item problem of BatchRemoveContactTagAssignments.
type BatchRemoveContactTagAssignmentsItemCRMContactTagNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchRemoveContactTagAssignmentsItemCRMContactTagNotFound) Item() ItemProblem {
	return v.ItemProblem
}
func (BatchRemoveContactTagAssignmentsItemCRMContactTagNotFound) isBatchRemoveContactTagAssignmentsItemProblem() {
}

// BatchRemoveContactTagAssignmentsItemValidationFailed is a VALIDATION_FAILED item problem of BatchRemoveContactTagAssignments.
// Its violations are ItemProblem.Violations().
type BatchRemoveContactTagAssignmentsItemValidationFailed struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchRemoveContactTagAssignmentsItemValidationFailed) Item() ItemProblem {
	return v.ItemProblem
}
func (BatchRemoveContactTagAssignmentsItemValidationFailed) isBatchRemoveContactTagAssignmentsItemProblem() {
}

// BatchRemoveContactTagAssignmentsItemForbidden is a FORBIDDEN item problem of BatchRemoveContactTagAssignments.
type BatchRemoveContactTagAssignmentsItemForbidden struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchRemoveContactTagAssignmentsItemForbidden) Item() ItemProblem { return v.ItemProblem }
func (BatchRemoveContactTagAssignmentsItemForbidden) isBatchRemoveContactTagAssignmentsItemProblem() {
}

// BatchRemoveContactTagAssignmentsItemOther is an item problem of BatchRemoveContactTagAssignments whose code this package does not know.
type BatchRemoveContactTagAssignmentsItemOther struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchRemoveContactTagAssignmentsItemOther) Item() ItemProblem                            { return v.ItemProblem }
func (BatchRemoveContactTagAssignmentsItemOther) isBatchRemoveContactTagAssignmentsItemProblem() {}

// AsBatchRemoveContactTagAssignmentsItemProblems returns the typed item problems of a batch rejection BatchRemoveContactTagAssignments answered.
// It returns false when err holds no problem with item problems, or when an
// item's details or violations do not decode.
func AsBatchRemoveContactTagAssignmentsItemProblems(err error) ([]BatchRemoveContactTagAssignmentsItemProblem, bool) {
	p, ok := asProblem(err)
	if !ok {
		return nil, false
	}
	items, ok := p.itemProblems()
	if !ok {
		return nil, false
	}
	out := make([]BatchRemoveContactTagAssignmentsItemProblem, 0, len(items))
	for _, item := range items {
		switch item.Code {
		case CodeCRMContactNotFound:
			out = append(out, BatchRemoveContactTagAssignmentsItemCRMContactNotFound{ItemProblem: item})
		case CodeCRMContactTagNotFound:
			out = append(out, BatchRemoveContactTagAssignmentsItemCRMContactTagNotFound{ItemProblem: item})
		case CodeValidationFailed:
			if _, ok := item.Violations(); !ok {
				return nil, false
			}
			out = append(out, BatchRemoveContactTagAssignmentsItemValidationFailed{ItemProblem: item})
		case CodeForbidden:
			out = append(out, BatchRemoveContactTagAssignmentsItemForbidden{ItemProblem: item})
		default:
			out = append(out, BatchRemoveContactTagAssignmentsItemOther{ItemProblem: item})
		}
	}
	return out, true
}

// BatchCreateContactTagsItemProblem is one item problem of BatchCreateContactTags (crm.contact_tags.batch_create): one variant per code of its
// item-error set, or BatchCreateContactTagsItemOther. Switch on the concrete type.
type BatchCreateContactTagsItemProblem interface {
	// Item returns the item problem's common members.
	Item() ItemProblem
	isBatchCreateContactTagsItemProblem()
}

// BatchCreateContactTagsItemCRMContactTagAlreadyExists is a CRM_CONTACT_TAG_ALREADY_EXISTS item problem of BatchCreateContactTags.
type BatchCreateContactTagsItemCRMContactTagAlreadyExists struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactTagsItemCRMContactTagAlreadyExists) Item() ItemProblem {
	return v.ItemProblem
}
func (BatchCreateContactTagsItemCRMContactTagAlreadyExists) isBatchCreateContactTagsItemProblem() {}

// BatchCreateContactTagsItemCRMContactTagGroupNotFound is a CRM_CONTACT_TAG_GROUP_NOT_FOUND item problem of BatchCreateContactTags.
type BatchCreateContactTagsItemCRMContactTagGroupNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactTagsItemCRMContactTagGroupNotFound) Item() ItemProblem {
	return v.ItemProblem
}
func (BatchCreateContactTagsItemCRMContactTagGroupNotFound) isBatchCreateContactTagsItemProblem() {}

// BatchCreateContactTagsItemCRMContactTagGroupArchived is a CRM_CONTACT_TAG_GROUP_ARCHIVED item problem of BatchCreateContactTags.
type BatchCreateContactTagsItemCRMContactTagGroupArchived struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactTagsItemCRMContactTagGroupArchived) Item() ItemProblem {
	return v.ItemProblem
}
func (BatchCreateContactTagsItemCRMContactTagGroupArchived) isBatchCreateContactTagsItemProblem() {}

// BatchCreateContactTagsItemValidationFailed is a VALIDATION_FAILED item problem of BatchCreateContactTags.
// Its violations are ItemProblem.Violations().
type BatchCreateContactTagsItemValidationFailed struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactTagsItemValidationFailed) Item() ItemProblem                  { return v.ItemProblem }
func (BatchCreateContactTagsItemValidationFailed) isBatchCreateContactTagsItemProblem() {}

// BatchCreateContactTagsItemForbidden is a FORBIDDEN item problem of BatchCreateContactTags.
type BatchCreateContactTagsItemForbidden struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactTagsItemForbidden) Item() ItemProblem                  { return v.ItemProblem }
func (BatchCreateContactTagsItemForbidden) isBatchCreateContactTagsItemProblem() {}

// BatchCreateContactTagsItemOther is an item problem of BatchCreateContactTags whose code this package does not know.
type BatchCreateContactTagsItemOther struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactTagsItemOther) Item() ItemProblem                  { return v.ItemProblem }
func (BatchCreateContactTagsItemOther) isBatchCreateContactTagsItemProblem() {}

// AsBatchCreateContactTagsItemProblems returns the typed item problems of a batch rejection BatchCreateContactTags answered.
// It returns false when err holds no problem with item problems, or when an
// item's details or violations do not decode.
func AsBatchCreateContactTagsItemProblems(err error) ([]BatchCreateContactTagsItemProblem, bool) {
	p, ok := asProblem(err)
	if !ok {
		return nil, false
	}
	items, ok := p.itemProblems()
	if !ok {
		return nil, false
	}
	out := make([]BatchCreateContactTagsItemProblem, 0, len(items))
	for _, item := range items {
		switch item.Code {
		case CodeCRMContactTagAlreadyExists:
			out = append(out, BatchCreateContactTagsItemCRMContactTagAlreadyExists{ItemProblem: item})
		case CodeCRMContactTagGroupNotFound:
			out = append(out, BatchCreateContactTagsItemCRMContactTagGroupNotFound{ItemProblem: item})
		case CodeCRMContactTagGroupArchived:
			out = append(out, BatchCreateContactTagsItemCRMContactTagGroupArchived{ItemProblem: item})
		case CodeValidationFailed:
			if _, ok := item.Violations(); !ok {
				return nil, false
			}
			out = append(out, BatchCreateContactTagsItemValidationFailed{ItemProblem: item})
		case CodeForbidden:
			out = append(out, BatchCreateContactTagsItemForbidden{ItemProblem: item})
		default:
			out = append(out, BatchCreateContactTagsItemOther{ItemProblem: item})
		}
	}
	return out, true
}

// BatchCreateContactsItemProblem is one item problem of BatchCreateContacts (crm.contacts.batch_create): one variant per code of its
// item-error set, or BatchCreateContactsItemOther. Switch on the concrete type.
type BatchCreateContactsItemProblem interface {
	// Item returns the item problem's common members.
	Item() ItemProblem
	isBatchCreateContactsItemProblem()
}

// BatchCreateContactsItemCRMContactPhoneOccupied is a CRM_CONTACT_PHONE_OCCUPIED item problem of BatchCreateContacts.
type BatchCreateContactsItemCRMContactPhoneOccupied struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactsItemCRMContactPhoneOccupied) Item() ItemProblem               { return v.ItemProblem }
func (BatchCreateContactsItemCRMContactPhoneOccupied) isBatchCreateContactsItemProblem() {}

// BatchCreateContactsItemCRMContactNotFound is a CRM_CONTACT_NOT_FOUND item problem of BatchCreateContacts.
type BatchCreateContactsItemCRMContactNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactsItemCRMContactNotFound) Item() ItemProblem               { return v.ItemProblem }
func (BatchCreateContactsItemCRMContactNotFound) isBatchCreateContactsItemProblem() {}

// BatchCreateContactsItemCRMContactTagNotFound is a CRM_CONTACT_TAG_NOT_FOUND item problem of BatchCreateContacts.
type BatchCreateContactsItemCRMContactTagNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactsItemCRMContactTagNotFound) Item() ItemProblem               { return v.ItemProblem }
func (BatchCreateContactsItemCRMContactTagNotFound) isBatchCreateContactsItemProblem() {}

// BatchCreateContactsItemCRMContactTagGroupArchived is a CRM_CONTACT_TAG_GROUP_ARCHIVED item problem of BatchCreateContacts.
type BatchCreateContactsItemCRMContactTagGroupArchived struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactsItemCRMContactTagGroupArchived) Item() ItemProblem               { return v.ItemProblem }
func (BatchCreateContactsItemCRMContactTagGroupArchived) isBatchCreateContactsItemProblem() {}

// BatchCreateContactsItemCRMContactChildKindMismatch is a CRM_CONTACT_CHILD_KIND_MISMATCH item problem of BatchCreateContacts.
type BatchCreateContactsItemCRMContactChildKindMismatch struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactsItemCRMContactChildKindMismatch) Item() ItemProblem               { return v.ItemProblem }
func (BatchCreateContactsItemCRMContactChildKindMismatch) isBatchCreateContactsItemProblem() {}

// BatchCreateContactsItemCRMContactReferrerNotAllowed is a CRM_CONTACT_REFERRER_NOT_ALLOWED item problem of BatchCreateContacts.
type BatchCreateContactsItemCRMContactReferrerNotAllowed struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactsItemCRMContactReferrerNotAllowed) Item() ItemProblem               { return v.ItemProblem }
func (BatchCreateContactsItemCRMContactReferrerNotAllowed) isBatchCreateContactsItemProblem() {}

// BatchCreateContactsItemCRMContactFieldArchived is a CRM_CONTACT_FIELD_ARCHIVED item problem of BatchCreateContacts.
type BatchCreateContactsItemCRMContactFieldArchived struct {
	ItemProblem
	// Details is the typed form of ItemProblem.Details.
	Details ContactFieldArchivedDetails
}

// Item returns the item problem's common members.
func (v BatchCreateContactsItemCRMContactFieldArchived) Item() ItemProblem               { return v.ItemProblem }
func (BatchCreateContactsItemCRMContactFieldArchived) isBatchCreateContactsItemProblem() {}

// BatchCreateContactsItemCRMContactFieldValueOccupied is a CRM_CONTACT_FIELD_VALUE_OCCUPIED item problem of BatchCreateContacts.
type BatchCreateContactsItemCRMContactFieldValueOccupied struct {
	ItemProblem
	// Details is the typed form of ItemProblem.Details.
	Details ContactFieldValueOccupiedDetails
}

// Item returns the item problem's common members.
func (v BatchCreateContactsItemCRMContactFieldValueOccupied) Item() ItemProblem               { return v.ItemProblem }
func (BatchCreateContactsItemCRMContactFieldValueOccupied) isBatchCreateContactsItemProblem() {}

// BatchCreateContactsItemValidationFailed is a VALIDATION_FAILED item problem of BatchCreateContacts.
// Its violations are ItemProblem.Violations().
type BatchCreateContactsItemValidationFailed struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactsItemValidationFailed) Item() ItemProblem               { return v.ItemProblem }
func (BatchCreateContactsItemValidationFailed) isBatchCreateContactsItemProblem() {}

// BatchCreateContactsItemForbidden is a FORBIDDEN item problem of BatchCreateContacts.
type BatchCreateContactsItemForbidden struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactsItemForbidden) Item() ItemProblem               { return v.ItemProblem }
func (BatchCreateContactsItemForbidden) isBatchCreateContactsItemProblem() {}

// BatchCreateContactsItemOther is an item problem of BatchCreateContacts whose code this package does not know.
type BatchCreateContactsItemOther struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchCreateContactsItemOther) Item() ItemProblem               { return v.ItemProblem }
func (BatchCreateContactsItemOther) isBatchCreateContactsItemProblem() {}

// AsBatchCreateContactsItemProblems returns the typed item problems of a batch rejection BatchCreateContacts answered.
// It returns false when err holds no problem with item problems, or when an
// item's details or violations do not decode.
func AsBatchCreateContactsItemProblems(err error) ([]BatchCreateContactsItemProblem, bool) {
	p, ok := asProblem(err)
	if !ok {
		return nil, false
	}
	items, ok := p.itemProblems()
	if !ok {
		return nil, false
	}
	out := make([]BatchCreateContactsItemProblem, 0, len(items))
	for _, item := range items {
		switch item.Code {
		case CodeCRMContactPhoneOccupied:
			out = append(out, BatchCreateContactsItemCRMContactPhoneOccupied{ItemProblem: item})
		case CodeCRMContactNotFound:
			out = append(out, BatchCreateContactsItemCRMContactNotFound{ItemProblem: item})
		case CodeCRMContactTagNotFound:
			out = append(out, BatchCreateContactsItemCRMContactTagNotFound{ItemProblem: item})
		case CodeCRMContactTagGroupArchived:
			out = append(out, BatchCreateContactsItemCRMContactTagGroupArchived{ItemProblem: item})
		case CodeCRMContactChildKindMismatch:
			out = append(out, BatchCreateContactsItemCRMContactChildKindMismatch{ItemProblem: item})
		case CodeCRMContactReferrerNotAllowed:
			out = append(out, BatchCreateContactsItemCRMContactReferrerNotAllowed{ItemProblem: item})
		case CodeCRMContactFieldArchived:
			details, ok := decodeDetails[ContactFieldArchivedDetails](item.Details, false)
			if !ok {
				return nil, false
			}
			out = append(out, BatchCreateContactsItemCRMContactFieldArchived{ItemProblem: item, Details: details})
		case CodeCRMContactFieldValueOccupied:
			details, ok := decodeDetails[ContactFieldValueOccupiedDetails](item.Details, false)
			if !ok {
				return nil, false
			}
			out = append(out, BatchCreateContactsItemCRMContactFieldValueOccupied{ItemProblem: item, Details: details})
		case CodeValidationFailed:
			if _, ok := item.Violations(); !ok {
				return nil, false
			}
			out = append(out, BatchCreateContactsItemValidationFailed{ItemProblem: item})
		case CodeForbidden:
			out = append(out, BatchCreateContactsItemForbidden{ItemProblem: item})
		default:
			out = append(out, BatchCreateContactsItemOther{ItemProblem: item})
		}
	}
	return out, true
}

// BatchAddSegmentMembershipsItemProblem is one item problem of BatchAddSegmentMemberships (crm.segment_memberships.batch_add): one variant per code of its
// item-error set, or BatchAddSegmentMembershipsItemOther. Switch on the concrete type.
type BatchAddSegmentMembershipsItemProblem interface {
	// Item returns the item problem's common members.
	Item() ItemProblem
	isBatchAddSegmentMembershipsItemProblem()
}

// BatchAddSegmentMembershipsItemCRMSegmentNotFound is a CRM_SEGMENT_NOT_FOUND item problem of BatchAddSegmentMemberships.
type BatchAddSegmentMembershipsItemCRMSegmentNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddSegmentMembershipsItemCRMSegmentNotFound) Item() ItemProblem                      { return v.ItemProblem }
func (BatchAddSegmentMembershipsItemCRMSegmentNotFound) isBatchAddSegmentMembershipsItemProblem() {}

// BatchAddSegmentMembershipsItemCRMSegmentKindMismatch is a CRM_SEGMENT_KIND_MISMATCH item problem of BatchAddSegmentMemberships.
type BatchAddSegmentMembershipsItemCRMSegmentKindMismatch struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddSegmentMembershipsItemCRMSegmentKindMismatch) Item() ItemProblem {
	return v.ItemProblem
}
func (BatchAddSegmentMembershipsItemCRMSegmentKindMismatch) isBatchAddSegmentMembershipsItemProblem() {
}

// BatchAddSegmentMembershipsItemCRMContactNotFound is a CRM_CONTACT_NOT_FOUND item problem of BatchAddSegmentMemberships.
type BatchAddSegmentMembershipsItemCRMContactNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddSegmentMembershipsItemCRMContactNotFound) Item() ItemProblem                      { return v.ItemProblem }
func (BatchAddSegmentMembershipsItemCRMContactNotFound) isBatchAddSegmentMembershipsItemProblem() {}

// BatchAddSegmentMembershipsItemValidationFailed is a VALIDATION_FAILED item problem of BatchAddSegmentMemberships.
// Its violations are ItemProblem.Violations().
type BatchAddSegmentMembershipsItemValidationFailed struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddSegmentMembershipsItemValidationFailed) Item() ItemProblem                      { return v.ItemProblem }
func (BatchAddSegmentMembershipsItemValidationFailed) isBatchAddSegmentMembershipsItemProblem() {}

// BatchAddSegmentMembershipsItemForbidden is a FORBIDDEN item problem of BatchAddSegmentMemberships.
type BatchAddSegmentMembershipsItemForbidden struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddSegmentMembershipsItemForbidden) Item() ItemProblem                      { return v.ItemProblem }
func (BatchAddSegmentMembershipsItemForbidden) isBatchAddSegmentMembershipsItemProblem() {}

// BatchAddSegmentMembershipsItemOther is an item problem of BatchAddSegmentMemberships whose code this package does not know.
type BatchAddSegmentMembershipsItemOther struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchAddSegmentMembershipsItemOther) Item() ItemProblem                      { return v.ItemProblem }
func (BatchAddSegmentMembershipsItemOther) isBatchAddSegmentMembershipsItemProblem() {}

// AsBatchAddSegmentMembershipsItemProblems returns the typed item problems of a batch rejection BatchAddSegmentMemberships answered.
// It returns false when err holds no problem with item problems, or when an
// item's details or violations do not decode.
func AsBatchAddSegmentMembershipsItemProblems(err error) ([]BatchAddSegmentMembershipsItemProblem, bool) {
	p, ok := asProblem(err)
	if !ok {
		return nil, false
	}
	items, ok := p.itemProblems()
	if !ok {
		return nil, false
	}
	out := make([]BatchAddSegmentMembershipsItemProblem, 0, len(items))
	for _, item := range items {
		switch item.Code {
		case CodeCRMSegmentNotFound:
			out = append(out, BatchAddSegmentMembershipsItemCRMSegmentNotFound{ItemProblem: item})
		case CodeCRMSegmentKindMismatch:
			out = append(out, BatchAddSegmentMembershipsItemCRMSegmentKindMismatch{ItemProblem: item})
		case CodeCRMContactNotFound:
			out = append(out, BatchAddSegmentMembershipsItemCRMContactNotFound{ItemProblem: item})
		case CodeValidationFailed:
			if _, ok := item.Violations(); !ok {
				return nil, false
			}
			out = append(out, BatchAddSegmentMembershipsItemValidationFailed{ItemProblem: item})
		case CodeForbidden:
			out = append(out, BatchAddSegmentMembershipsItemForbidden{ItemProblem: item})
		default:
			out = append(out, BatchAddSegmentMembershipsItemOther{ItemProblem: item})
		}
	}
	return out, true
}

// BatchRemoveSegmentMembershipsItemProblem is one item problem of BatchRemoveSegmentMemberships (crm.segment_memberships.batch_remove): one variant per code of its
// item-error set, or BatchRemoveSegmentMembershipsItemOther. Switch on the concrete type.
type BatchRemoveSegmentMembershipsItemProblem interface {
	// Item returns the item problem's common members.
	Item() ItemProblem
	isBatchRemoveSegmentMembershipsItemProblem()
}

// BatchRemoveSegmentMembershipsItemCRMSegmentNotFound is a CRM_SEGMENT_NOT_FOUND item problem of BatchRemoveSegmentMemberships.
type BatchRemoveSegmentMembershipsItemCRMSegmentNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchRemoveSegmentMembershipsItemCRMSegmentNotFound) Item() ItemProblem { return v.ItemProblem }
func (BatchRemoveSegmentMembershipsItemCRMSegmentNotFound) isBatchRemoveSegmentMembershipsItemProblem() {
}

// BatchRemoveSegmentMembershipsItemCRMSegmentKindMismatch is a CRM_SEGMENT_KIND_MISMATCH item problem of BatchRemoveSegmentMemberships.
type BatchRemoveSegmentMembershipsItemCRMSegmentKindMismatch struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchRemoveSegmentMembershipsItemCRMSegmentKindMismatch) Item() ItemProblem {
	return v.ItemProblem
}
func (BatchRemoveSegmentMembershipsItemCRMSegmentKindMismatch) isBatchRemoveSegmentMembershipsItemProblem() {
}

// BatchRemoveSegmentMembershipsItemCRMContactNotFound is a CRM_CONTACT_NOT_FOUND item problem of BatchRemoveSegmentMemberships.
type BatchRemoveSegmentMembershipsItemCRMContactNotFound struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchRemoveSegmentMembershipsItemCRMContactNotFound) Item() ItemProblem { return v.ItemProblem }
func (BatchRemoveSegmentMembershipsItemCRMContactNotFound) isBatchRemoveSegmentMembershipsItemProblem() {
}

// BatchRemoveSegmentMembershipsItemValidationFailed is a VALIDATION_FAILED item problem of BatchRemoveSegmentMemberships.
// Its violations are ItemProblem.Violations().
type BatchRemoveSegmentMembershipsItemValidationFailed struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchRemoveSegmentMembershipsItemValidationFailed) Item() ItemProblem { return v.ItemProblem }
func (BatchRemoveSegmentMembershipsItemValidationFailed) isBatchRemoveSegmentMembershipsItemProblem() {
}

// BatchRemoveSegmentMembershipsItemForbidden is a FORBIDDEN item problem of BatchRemoveSegmentMemberships.
type BatchRemoveSegmentMembershipsItemForbidden struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchRemoveSegmentMembershipsItemForbidden) Item() ItemProblem                         { return v.ItemProblem }
func (BatchRemoveSegmentMembershipsItemForbidden) isBatchRemoveSegmentMembershipsItemProblem() {}

// BatchRemoveSegmentMembershipsItemOther is an item problem of BatchRemoveSegmentMemberships whose code this package does not know.
type BatchRemoveSegmentMembershipsItemOther struct {
	ItemProblem
}

// Item returns the item problem's common members.
func (v BatchRemoveSegmentMembershipsItemOther) Item() ItemProblem                         { return v.ItemProblem }
func (BatchRemoveSegmentMembershipsItemOther) isBatchRemoveSegmentMembershipsItemProblem() {}

// AsBatchRemoveSegmentMembershipsItemProblems returns the typed item problems of a batch rejection BatchRemoveSegmentMemberships answered.
// It returns false when err holds no problem with item problems, or when an
// item's details or violations do not decode.
func AsBatchRemoveSegmentMembershipsItemProblems(err error) ([]BatchRemoveSegmentMembershipsItemProblem, bool) {
	p, ok := asProblem(err)
	if !ok {
		return nil, false
	}
	items, ok := p.itemProblems()
	if !ok {
		return nil, false
	}
	out := make([]BatchRemoveSegmentMembershipsItemProblem, 0, len(items))
	for _, item := range items {
		switch item.Code {
		case CodeCRMSegmentNotFound:
			out = append(out, BatchRemoveSegmentMembershipsItemCRMSegmentNotFound{ItemProblem: item})
		case CodeCRMSegmentKindMismatch:
			out = append(out, BatchRemoveSegmentMembershipsItemCRMSegmentKindMismatch{ItemProblem: item})
		case CodeCRMContactNotFound:
			out = append(out, BatchRemoveSegmentMembershipsItemCRMContactNotFound{ItemProblem: item})
		case CodeValidationFailed:
			if _, ok := item.Violations(); !ok {
				return nil, false
			}
			out = append(out, BatchRemoveSegmentMembershipsItemValidationFailed{ItemProblem: item})
		case CodeForbidden:
			out = append(out, BatchRemoveSegmentMembershipsItemForbidden{ItemProblem: item})
		default:
			out = append(out, BatchRemoveSegmentMembershipsItemOther{ItemProblem: item})
		}
	}
	return out, true
}

// FindingEnforcement is the policy outcome of a finding.
type FindingEnforcement string

// FindingGovernedBy names the setting a finding's rule comes from.
type FindingGovernedBy struct {
	Setting        string `json:"setting"`
	EffectiveScope string `json:"effective_scope"`
	// ScopeID is empty for the default layer.
	ScopeID string `json:"scope_id,omitempty"`
}

// CRMContactMergeNewOutletsFinding is the finding CRM_CONTACT_MERGE_NEW_OUTLETS. Render copy from Code and Details.
type CRMContactMergeNewOutletsFinding struct {
	Code string `json:"code"`
	// Enforcement is block, confirm or notify; a success warning is always notify.
	Enforcement FindingEnforcement         `json:"enforcement"`
	Subject     ContactMergeSubject        `json:"subject"`
	Details     ContactMergeFindingDetails `json:"details"`
	Fingerprint string                     `json:"fingerprint"`
	GovernedBy  *FindingGovernedBy         `json:"governed_by,omitempty"`
}

// CRMContactMergeValuesDroppedFinding is the finding CRM_CONTACT_MERGE_VALUES_DROPPED. Render copy from Code and Details.
type CRMContactMergeValuesDroppedFinding struct {
	Code string `json:"code"`
	// Enforcement is block, confirm or notify; a success warning is always notify.
	Enforcement FindingEnforcement         `json:"enforcement"`
	Subject     ContactMergeSubject        `json:"subject"`
	Details     ContactMergeFindingDetails `json:"details"`
	Fingerprint string                     `json:"fingerprint"`
	GovernedBy  *FindingGovernedBy         `json:"governed_by,omitempty"`
}

// CreateContactMergeFinding is one finding CreateContactMerge reports: exactly one member is set.
type CreateContactMergeFinding struct {
	// CRMContactMergeNewOutlets is the finding CRM_CONTACT_MERGE_NEW_OUTLETS.
	CRMContactMergeNewOutlets *CRMContactMergeNewOutletsFinding
	// CRMContactMergeValuesDropped is the finding CRM_CONTACT_MERGE_VALUES_DROPPED.
	CRMContactMergeValuesDropped *CRMContactMergeValuesDroppedFinding
}

// UnmarshalJSON decodes the variant the element's code names and rejects
// a code the operation does not declare.
func (v *CreateContactMergeFinding) UnmarshalJSON(data []byte) error {
	var probe struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	*v = CreateContactMergeFinding{}
	switch probe.Code {
	case "CRM_CONTACT_MERGE_NEW_OUTLETS":
		v.CRMContactMergeNewOutlets = new(CRMContactMergeNewOutletsFinding)
		return json.Unmarshal(data, v.CRMContactMergeNewOutlets)
	case "CRM_CONTACT_MERGE_VALUES_DROPPED":
		v.CRMContactMergeValuesDropped = new(CRMContactMergeValuesDroppedFinding)
		return json.Unmarshal(data, v.CRMContactMergeValuesDropped)
	}
	return errors.New("CreateContactMergeFinding: undeclared finding " + strconv.Quote(probe.Code))
}

// MarshalJSON encodes the member that is set as the finding element it
// was decoded from.
func (v CreateContactMergeFinding) MarshalJSON() ([]byte, error) {
	switch {
	case v.CRMContactMergeNewOutlets != nil:
		return json.Marshal(v.CRMContactMergeNewOutlets)
	case v.CRMContactMergeValuesDropped != nil:
		return json.Marshal(v.CRMContactMergeValuesDropped)
	}
	return nil, errors.New("CreateContactMergeFinding: no finding set")
}

// AsCreateContactMergeFindings returns the findings of a CONFIRMATION_REQUIRED or
// FINDINGS_BLOCKED problem of CreateContactMerge in err's chain, in answer order. It
// reports false for any other error and for an undeclared finding.
func AsCreateContactMergeFindings(err error) ([]CreateContactMergeFinding, bool) {
	p, ok := asProblem(err)
	if !ok || (p.Code != CodeConfirmationRequired && p.Code != CodeFindingsBlocked) {
		return nil, false
	}
	var details struct {
		Findings []CreateContactMergeFinding `json:"findings"`
	}
	if json.Unmarshal(p.Details, &details) != nil || len(details.Findings) == 0 {
		return nil, false
	}
	return details.Findings, true
}
