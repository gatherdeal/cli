// Code generated automatically. DO NOT EDIT.
// Contract: appointment v1, bundle digest sha256:1baa65d1a7f0b7c2e72330827a89616174860756eef074f05436dd94b2edbdba.
package appointmentv1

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
	return "appointment: " + p.Code + " (HTTP " + strconv.Itoa(p.Status) + "): " + p.Title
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
		return errors.New("appointment: violation must carry exactly one of pointer and parameter")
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
		return nil, errors.New("appointment: violation without a location")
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
	return "appointment: unexpected HTTP status " + strconv.Itoa(e.HTTPStatus)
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
	msg := "appointment: protocol error (HTTP " + strconv.Itoa(e.HTTPStatus) + "): " + e.Reason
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
	CodeAppointmentAdditionalStaffNotAllowed         = "APPOINTMENT_ADDITIONAL_STAFF_NOT_ALLOWED"
	CodeAppointmentAdmissionInProgress               = "APPOINTMENT_ADMISSION_IN_PROGRESS"
	CodeAppointmentAssignedPerformerUnavailable      = "APPOINTMENT_ASSIGNED_PERFORMER_UNAVAILABLE"
	CodeAppointmentAvailabilitySlotUnavailable       = "APPOINTMENT_AVAILABILITY_SLOT_UNAVAILABLE"
	CodeAppointmentBookingAttendeeAlreadyBooked      = "APPOINTMENT_BOOKING_ATTENDEE_ALREADY_BOOKED"
	CodeAppointmentBookingContactNotFound            = "APPOINTMENT_BOOKING_CONTACT_NOT_FOUND"
	CodeAppointmentBookingNotCancellable             = "APPOINTMENT_BOOKING_NOT_CANCELLABLE"
	CodeAppointmentBookingNotFound                   = "APPOINTMENT_BOOKING_NOT_FOUND"
	CodeAppointmentBookingReasonCodeRequired         = "APPOINTMENT_BOOKING_REASON_CODE_REQUIRED"
	CodeAppointmentBookingRescheduleOfferingMismatch = "APPOINTMENT_BOOKING_RESCHEDULE_OFFERING_MISMATCH"
	CodeAppointmentBookingRescheduleSameSession      = "APPOINTMENT_BOOKING_RESCHEDULE_SAME_SESSION"
	CodeAppointmentBookingSeriesIncompatiblePricing  = "APPOINTMENT_BOOKING_SERIES_INCOMPATIBLE_PRICING"
	CodeAppointmentBookingSessionFull                = "APPOINTMENT_BOOKING_SESSION_FULL"
	CodeAppointmentBookingSessionNotJoinable         = "APPOINTMENT_BOOKING_SESSION_NOT_JOINABLE"
	CodeAppointmentBookingTermsChanged               = "APPOINTMENT_BOOKING_TERMS_CHANGED"
	CodeAppointmentCustomerActionNotOffered          = "APPOINTMENT_CUSTOMER_ACTION_NOT_OFFERED"
	CodeAppointmentCustomerUpcomingLimit             = "APPOINTMENT_CUSTOMER_UPCOMING_LIMIT"
	CodeAppointmentMakeupAlreadyUsed                 = "APPOINTMENT_MAKEUP_ALREADY_USED"
	CodeAppointmentMakeupDisabled                    = "APPOINTMENT_MAKEUP_DISABLED"
	CodeAppointmentMakeupExpired                     = "APPOINTMENT_MAKEUP_EXPIRED"
	CodeAppointmentMakeupGuestMismatch               = "APPOINTMENT_MAKEUP_GUEST_MISMATCH"
	CodeAppointmentMakeupIneligible                  = "APPOINTMENT_MAKEUP_INELIGIBLE"
	CodeAppointmentMakeupNotAllowed                  = "APPOINTMENT_MAKEUP_NOT_ALLOWED"
	CodeAppointmentMakeupNotMissed                   = "APPOINTMENT_MAKEUP_NOT_MISSED"
	CodeAppointmentMakeupSameSeriesRequired          = "APPOINTMENT_MAKEUP_SAME_SERIES_REQUIRED"
	CodeAppointmentMakeupSessionMismatch             = "APPOINTMENT_MAKEUP_SESSION_MISMATCH"
	CodeAppointmentMakeupSinglePlaceRequired         = "APPOINTMENT_MAKEUP_SINGLE_PLACE_REQUIRED"
	CodeAppointmentMakeupSourceNotFound              = "APPOINTMENT_MAKEUP_SOURCE_NOT_FOUND"
	CodeAppointmentNotEnded                          = "APPOINTMENT_NOT_ENDED"
	CodeAppointmentOccurrenceNotFound                = "APPOINTMENT_OCCURRENCE_NOT_FOUND"
	CodeAppointmentOfferingCategoryNotFound          = "APPOINTMENT_OFFERING_CATEGORY_NOT_FOUND"
	CodeAppointmentOfferingNotFound                  = "APPOINTMENT_OFFERING_NOT_FOUND"
	CodeAppointmentOfferingTimezoneInvalid           = "APPOINTMENT_OFFERING_TIMEZONE_INVALID"
	CodeAppointmentPendingHoldExpired                = "APPOINTMENT_PENDING_HOLD_EXPIRED"
	CodeAppointmentPlaceClassRequired                = "APPOINTMENT_PLACE_CLASS_REQUIRED"
	CodeAppointmentProviderUserNotStaff              = "APPOINTMENT_PROVIDER_USER_NOT_STAFF"
	CodeAppointmentUnassignedBookingNotAllowed       = "APPOINTMENT_UNASSIGNED_BOOKING_NOT_ALLOWED"
	CodeAppointmentVersionChanged                    = "APPOINTMENT_VERSION_CHANGED"
	CodeAppointmentWaitlistFull                      = "APPOINTMENT_WAITLIST_FULL"
	CodeBadRequest                                   = "BAD_REQUEST"
	CodeClientUpgradeRequired                        = "CLIENT_UPGRADE_REQUIRED"
	CodeConfirmationRequired                         = "CONFIRMATION_REQUIRED"
	CodeConflict                                     = "CONFLICT"
	CodeDelegatedAccessAudienceMismatch              = "DELEGATED_ACCESS_AUDIENCE_MISMATCH"
	CodeDelegatedAccessCredentialLocation            = "DELEGATED_ACCESS_CREDENTIAL_LOCATION"
	CodeDelegatedAccessEffectNotAllowed              = "DELEGATED_ACCESS_EFFECT_NOT_ALLOWED"
	CodeDelegatedAccessExpansionNotAllowed           = "DELEGATED_ACCESS_EXPANSION_NOT_ALLOWED"
	CodeDelegatedAccessFeatureNotEntitled            = "DELEGATED_ACCESS_FEATURE_NOT_ENTITLED"
	CodeDelegatedAccessFilterNotAllowed              = "DELEGATED_ACCESS_FILTER_NOT_ALLOWED"
	CodeDelegatedAccessImpersonationNotAllowed       = "DELEGATED_ACCESS_IMPERSONATION_NOT_ALLOWED"
	CodeDelegatedAccessInactive                      = "DELEGATED_ACCESS_INACTIVE"
	CodeDelegatedAccessKindNotAllowed                = "DELEGATED_ACCESS_KIND_NOT_ALLOWED"
	CodeDelegatedAccessOrganizationKeyNotAdmitted    = "DELEGATED_ACCESS_ORGANIZATION_KEY_NOT_ADMITTED"
	CodeDelegatedAccessOrganizationMismatch          = "DELEGATED_ACCESS_ORGANIZATION_MISMATCH"
	CodeDelegatedAccessOutletNotAllowed              = "DELEGATED_ACCESS_OUTLET_NOT_ALLOWED"
	CodeDelegatedAccessPermissionDenied              = "DELEGATED_ACCESS_PERMISSION_DENIED"
	CodeDelegatedAccessPrincipalInactive             = "DELEGATED_ACCESS_PRINCIPAL_INACTIVE"
	CodeDelegatedAccessRouteNotAllowed               = "DELEGATED_ACCESS_ROUTE_NOT_ALLOWED"
	CodeDelegatedAccessTargetMismatch                = "DELEGATED_ACCESS_TARGET_MISMATCH"
	CodeDelegatedAccessUnsupported                   = "DELEGATED_ACCESS_UNSUPPORTED"
	CodeFeatureNotEntitled                           = "FEATURE_NOT_ENTITLED"
	CodeFindingsBlocked                              = "FINDINGS_BLOCKED"
	CodeForbidden                                    = "FORBIDDEN"
	CodeIdempotencyKeyConflict                       = "IDEMPOTENCY_KEY_CONFLICT"
	CodeIdempotencyKeyRequired                       = "IDEMPOTENCY_KEY_REQUIRED"
	CodeInternalError                                = "INTERNAL_ERROR"
	CodeNotFound                                     = "NOT_FOUND"
	CodePaginationCursorInvalid                      = "PAGINATION_CURSOR_INVALID"
	CodePaginationParamsInvalid                      = "PAGINATION_PARAMS_INVALID"
	CodeRateLimited                                  = "RATE_LIMITED"
	CodeReviewChanged                                = "REVIEW_CHANGED"
	CodeScopeErased                                  = "SCOPE_ERASED"
	CodeUnauthorized                                 = "UNAUTHORIZED"
	CodeUnavailable                                  = "UNAVAILABLE"
	CodeValidationFailed                             = "VALIDATION_FAILED"
)

// AsAppointmentAdditionalStaffNotAllowedDetails returns the typed details of the APPOINTMENT_ADDITIONAL_STAFF_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentAdditionalStaffNotAllowedDetails(err error) (AdditionalStaffNotAllowedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentAdditionalStaffNotAllowed {
		var zero AdditionalStaffNotAllowedDetails
		return zero, false
	}
	return decodeDetails[AdditionalStaffNotAllowedDetails](p.Details, false)
}

// AsAppointmentAssignedPerformerUnavailableDetails returns the typed details of the APPOINTMENT_ASSIGNED_PERFORMER_UNAVAILABLE problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentAssignedPerformerUnavailableDetails(err error) (AssignedPerformerDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentAssignedPerformerUnavailable {
		var zero AssignedPerformerDetails
		return zero, false
	}
	return decodeDetails[AssignedPerformerDetails](p.Details, false)
}

// AsAppointmentAvailabilitySlotUnavailableDetails returns the typed details of the APPOINTMENT_AVAILABILITY_SLOT_UNAVAILABLE problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentAvailabilitySlotUnavailableDetails(err error) (AvailabilitySlotUnavailableDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentAvailabilitySlotUnavailable {
		var zero AvailabilitySlotUnavailableDetails
		return zero, false
	}
	return decodeDetails[AvailabilitySlotUnavailableDetails](p.Details, false)
}

// AsAppointmentBookingNotCancellableDetails returns the typed details of the APPOINTMENT_BOOKING_NOT_CANCELLABLE problem in err's chain.
// Absent details decode to the zero value; incompatible details return false.
func AsAppointmentBookingNotCancellableDetails(err error) (AdmissionRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentBookingNotCancellable {
		var zero AdmissionRefusalDetails
		return zero, false
	}
	return decodeDetails[AdmissionRefusalDetails](p.Details, true)
}

// AsAppointmentBookingTermsChangedDetails returns the typed details of the APPOINTMENT_BOOKING_TERMS_CHANGED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentBookingTermsChangedDetails(err error) (AcceptedTerms, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentBookingTermsChanged {
		var zero AcceptedTerms
		return zero, false
	}
	return decodeDetails[AcceptedTerms](p.Details, false)
}

// AsAppointmentCustomerActionNotOfferedDetails returns the typed details of the APPOINTMENT_CUSTOMER_ACTION_NOT_OFFERED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentCustomerActionNotOfferedDetails(err error) (CustomerActionDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentCustomerActionNotOffered {
		var zero CustomerActionDetails
		return zero, false
	}
	return decodeDetails[CustomerActionDetails](p.Details, false)
}

// AsAppointmentCustomerUpcomingLimitDetails returns the typed details of the APPOINTMENT_CUSTOMER_UPCOMING_LIMIT problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentCustomerUpcomingLimitDetails(err error) (CustomerUpcomingLimitDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentCustomerUpcomingLimit {
		var zero CustomerUpcomingLimitDetails
		return zero, false
	}
	return decodeDetails[CustomerUpcomingLimitDetails](p.Details, false)
}

// AsAppointmentMakeupAlreadyUsedDetails returns the typed details of the APPOINTMENT_MAKEUP_ALREADY_USED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentMakeupAlreadyUsedDetails(err error) (MakeupRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentMakeupAlreadyUsed {
		var zero MakeupRefusalDetails
		return zero, false
	}
	return decodeDetails[MakeupRefusalDetails](p.Details, false)
}

// AsAppointmentMakeupDisabledDetails returns the typed details of the APPOINTMENT_MAKEUP_DISABLED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentMakeupDisabledDetails(err error) (MakeupRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentMakeupDisabled {
		var zero MakeupRefusalDetails
		return zero, false
	}
	return decodeDetails[MakeupRefusalDetails](p.Details, false)
}

// AsAppointmentMakeupExpiredDetails returns the typed details of the APPOINTMENT_MAKEUP_EXPIRED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentMakeupExpiredDetails(err error) (MakeupRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentMakeupExpired {
		var zero MakeupRefusalDetails
		return zero, false
	}
	return decodeDetails[MakeupRefusalDetails](p.Details, false)
}

// AsAppointmentMakeupGuestMismatchDetails returns the typed details of the APPOINTMENT_MAKEUP_GUEST_MISMATCH problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentMakeupGuestMismatchDetails(err error) (MakeupRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentMakeupGuestMismatch {
		var zero MakeupRefusalDetails
		return zero, false
	}
	return decodeDetails[MakeupRefusalDetails](p.Details, false)
}

// AsAppointmentMakeupIneligibleDetails returns the typed details of the APPOINTMENT_MAKEUP_INELIGIBLE problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentMakeupIneligibleDetails(err error) (MakeupRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentMakeupIneligible {
		var zero MakeupRefusalDetails
		return zero, false
	}
	return decodeDetails[MakeupRefusalDetails](p.Details, false)
}

// AsAppointmentMakeupNotAllowedDetails returns the typed details of the APPOINTMENT_MAKEUP_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentMakeupNotAllowedDetails(err error) (MakeupRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentMakeupNotAllowed {
		var zero MakeupRefusalDetails
		return zero, false
	}
	return decodeDetails[MakeupRefusalDetails](p.Details, false)
}

// AsAppointmentMakeupNotMissedDetails returns the typed details of the APPOINTMENT_MAKEUP_NOT_MISSED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentMakeupNotMissedDetails(err error) (MakeupRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentMakeupNotMissed {
		var zero MakeupRefusalDetails
		return zero, false
	}
	return decodeDetails[MakeupRefusalDetails](p.Details, false)
}

// AsAppointmentMakeupSameSeriesRequiredDetails returns the typed details of the APPOINTMENT_MAKEUP_SAME_SERIES_REQUIRED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentMakeupSameSeriesRequiredDetails(err error) (MakeupRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentMakeupSameSeriesRequired {
		var zero MakeupRefusalDetails
		return zero, false
	}
	return decodeDetails[MakeupRefusalDetails](p.Details, false)
}

// AsAppointmentMakeupSessionMismatchDetails returns the typed details of the APPOINTMENT_MAKEUP_SESSION_MISMATCH problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentMakeupSessionMismatchDetails(err error) (MakeupRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentMakeupSessionMismatch {
		var zero MakeupRefusalDetails
		return zero, false
	}
	return decodeDetails[MakeupRefusalDetails](p.Details, false)
}

// AsAppointmentMakeupSinglePlaceRequiredDetails returns the typed details of the APPOINTMENT_MAKEUP_SINGLE_PLACE_REQUIRED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentMakeupSinglePlaceRequiredDetails(err error) (MakeupRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentMakeupSinglePlaceRequired {
		var zero MakeupRefusalDetails
		return zero, false
	}
	return decodeDetails[MakeupRefusalDetails](p.Details, false)
}

// AsAppointmentMakeupSourceNotFoundDetails returns the typed details of the APPOINTMENT_MAKEUP_SOURCE_NOT_FOUND problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentMakeupSourceNotFoundDetails(err error) (MakeupRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentMakeupSourceNotFound {
		var zero MakeupRefusalDetails
		return zero, false
	}
	return decodeDetails[MakeupRefusalDetails](p.Details, false)
}

// AsAppointmentPlaceClassRequiredDetails returns the typed details of the APPOINTMENT_PLACE_CLASS_REQUIRED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentPlaceClassRequiredDetails(err error) (PlaceClassRequiredDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentPlaceClassRequired {
		var zero PlaceClassRequiredDetails
		return zero, false
	}
	return decodeDetails[PlaceClassRequiredDetails](p.Details, false)
}

// AsAppointmentUnassignedBookingNotAllowedDetails returns the typed details of the APPOINTMENT_UNASSIGNED_BOOKING_NOT_ALLOWED problem in err's chain.
// Missing or incompatible details return false.
func AsAppointmentUnassignedBookingNotAllowedDetails(err error) (UnassignedNotAllowedDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentUnassignedBookingNotAllowed {
		var zero UnassignedNotAllowedDetails
		return zero, false
	}
	return decodeDetails[UnassignedNotAllowedDetails](p.Details, false)
}

// AsAppointmentWaitlistFullDetails returns the typed details of the APPOINTMENT_WAITLIST_FULL problem in err's chain.
// Absent details decode to the zero value; incompatible details return false.
func AsAppointmentWaitlistFullDetails(err error) (AdmissionRefusalDetails, bool) {
	p, ok := asProblem(err)
	if !ok || p.Code != CodeAppointmentWaitlistFull {
		var zero AdmissionRefusalDetails
		return zero, false
	}
	return decodeDetails[AdmissionRefusalDetails](p.Details, true)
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

// FindingEnforcement is the policy outcome of a finding.
type FindingEnforcement string

// FindingGovernedBy names the setting a finding's rule comes from.
type FindingGovernedBy struct {
	Setting        string `json:"setting"`
	EffectiveScope string `json:"effective_scope"`
	// ScopeID is empty for the default layer.
	ScopeID string `json:"scope_id,omitempty"`
}

// AppointmentPersonOverlapFinding is the finding APPOINTMENT_PERSON_OVERLAP. Render copy from Code and Details.
type AppointmentPersonOverlapFinding struct {
	Code string `json:"code"`
	// Enforcement is block, confirm or notify; a success warning is always notify.
	Enforcement FindingEnforcement `json:"enforcement"`
	Subject     ConstraintSubject  `json:"subject"`
	Details     ConstraintDetails  `json:"details"`
	Fingerprint string             `json:"fingerprint"`
	GovernedBy  *FindingGovernedBy `json:"governed_by,omitempty"`
}

// AppointmentOutsideHoursFinding is the finding APPOINTMENT_OUTSIDE_HOURS. Render copy from Code and Details.
type AppointmentOutsideHoursFinding struct {
	Code string `json:"code"`
	// Enforcement is block, confirm or notify; a success warning is always notify.
	Enforcement FindingEnforcement `json:"enforcement"`
	Subject     ConstraintSubject  `json:"subject"`
	Details     ConstraintDetails  `json:"details"`
	Fingerprint string             `json:"fingerprint"`
	GovernedBy  *FindingGovernedBy `json:"governed_by,omitempty"`
}

// AppointmentClosedExceptionFinding is the finding APPOINTMENT_CLOSED_EXCEPTION. Render copy from Code and Details.
type AppointmentClosedExceptionFinding struct {
	Code string `json:"code"`
	// Enforcement is block, confirm or notify; a success warning is always notify.
	Enforcement FindingEnforcement `json:"enforcement"`
	Subject     ConstraintSubject  `json:"subject"`
	Details     ConstraintDetails  `json:"details"`
	Fingerprint string             `json:"fingerprint"`
	GovernedBy  *FindingGovernedBy `json:"governed_by,omitempty"`
}

// AppointmentOffGridFinding is the finding APPOINTMENT_OFF_GRID. Render copy from Code and Details.
type AppointmentOffGridFinding struct {
	Code string `json:"code"`
	// Enforcement is block, confirm or notify; a success warning is always notify.
	Enforcement FindingEnforcement `json:"enforcement"`
	Subject     ConstraintSubject  `json:"subject"`
	Details     ConstraintDetails  `json:"details"`
	Fingerprint string             `json:"fingerprint"`
	GovernedBy  *FindingGovernedBy `json:"governed_by,omitempty"`
}

// AppointmentLeadFinding is the finding APPOINTMENT_LEAD. Render copy from Code and Details.
type AppointmentLeadFinding struct {
	Code string `json:"code"`
	// Enforcement is block, confirm or notify; a success warning is always notify.
	Enforcement FindingEnforcement `json:"enforcement"`
	Subject     ConstraintSubject  `json:"subject"`
	Details     ConstraintDetails  `json:"details"`
	Fingerprint string             `json:"fingerprint"`
	GovernedBy  *FindingGovernedBy `json:"governed_by,omitempty"`
}

// AppointmentHorizonFinding is the finding APPOINTMENT_HORIZON. Render copy from Code and Details.
type AppointmentHorizonFinding struct {
	Code string `json:"code"`
	// Enforcement is block, confirm or notify; a success warning is always notify.
	Enforcement FindingEnforcement `json:"enforcement"`
	Subject     ConstraintSubject  `json:"subject"`
	Details     ConstraintDetails  `json:"details"`
	Fingerprint string             `json:"fingerprint"`
	GovernedBy  *FindingGovernedBy `json:"governed_by,omitempty"`
}

// AppointmentStaffCapacityFinding is the finding APPOINTMENT_STAFF_CAPACITY. Render copy from Code and Details.
type AppointmentStaffCapacityFinding struct {
	Code string `json:"code"`
	// Enforcement is block, confirm or notify; a success warning is always notify.
	Enforcement FindingEnforcement `json:"enforcement"`
	Subject     ConstraintSubject  `json:"subject"`
	Details     ConstraintDetails  `json:"details"`
	Fingerprint string             `json:"fingerprint"`
	GovernedBy  *FindingGovernedBy `json:"governed_by,omitempty"`
}

// AppointmentCustomerOverlapFinding is the finding APPOINTMENT_CUSTOMER_OVERLAP. Render copy from Code and Details.
type AppointmentCustomerOverlapFinding struct {
	Code string `json:"code"`
	// Enforcement is block, confirm or notify; a success warning is always notify.
	Enforcement FindingEnforcement `json:"enforcement"`
	Subject     ConstraintSubject  `json:"subject"`
	Details     ConstraintDetails  `json:"details"`
	Fingerprint string             `json:"fingerprint"`
	GovernedBy  *FindingGovernedBy `json:"governed_by,omitempty"`
}

// AppointmentCancelCutoffFinding is the finding APPOINTMENT_CANCEL_CUTOFF. Render copy from Code and Details.
type AppointmentCancelCutoffFinding struct {
	Code string `json:"code"`
	// Enforcement is block, confirm or notify; a success warning is always notify.
	Enforcement FindingEnforcement `json:"enforcement"`
	Subject     ConstraintSubject  `json:"subject"`
	Details     ConstraintDetails  `json:"details"`
	Fingerprint string             `json:"fingerprint"`
	GovernedBy  *FindingGovernedBy `json:"governed_by,omitempty"`
}

// CreateBookingFinding is one finding CreateBooking reports: exactly one member is set.
type CreateBookingFinding struct {
	// AppointmentPersonOverlap is the finding APPOINTMENT_PERSON_OVERLAP.
	AppointmentPersonOverlap *AppointmentPersonOverlapFinding
	// AppointmentOutsideHours is the finding APPOINTMENT_OUTSIDE_HOURS.
	AppointmentOutsideHours *AppointmentOutsideHoursFinding
	// AppointmentClosedException is the finding APPOINTMENT_CLOSED_EXCEPTION.
	AppointmentClosedException *AppointmentClosedExceptionFinding
	// AppointmentOffGrid is the finding APPOINTMENT_OFF_GRID.
	AppointmentOffGrid *AppointmentOffGridFinding
	// AppointmentLead is the finding APPOINTMENT_LEAD.
	AppointmentLead *AppointmentLeadFinding
	// AppointmentHorizon is the finding APPOINTMENT_HORIZON.
	AppointmentHorizon *AppointmentHorizonFinding
	// AppointmentStaffCapacity is the finding APPOINTMENT_STAFF_CAPACITY.
	AppointmentStaffCapacity *AppointmentStaffCapacityFinding
	// AppointmentCustomerOverlap is the finding APPOINTMENT_CUSTOMER_OVERLAP.
	AppointmentCustomerOverlap *AppointmentCustomerOverlapFinding
}

// UnmarshalJSON decodes the variant the element's code names and rejects
// a code the operation does not declare.
func (v *CreateBookingFinding) UnmarshalJSON(data []byte) error {
	var probe struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	*v = CreateBookingFinding{}
	switch probe.Code {
	case "APPOINTMENT_PERSON_OVERLAP":
		v.AppointmentPersonOverlap = new(AppointmentPersonOverlapFinding)
		return json.Unmarshal(data, v.AppointmentPersonOverlap)
	case "APPOINTMENT_OUTSIDE_HOURS":
		v.AppointmentOutsideHours = new(AppointmentOutsideHoursFinding)
		return json.Unmarshal(data, v.AppointmentOutsideHours)
	case "APPOINTMENT_CLOSED_EXCEPTION":
		v.AppointmentClosedException = new(AppointmentClosedExceptionFinding)
		return json.Unmarshal(data, v.AppointmentClosedException)
	case "APPOINTMENT_OFF_GRID":
		v.AppointmentOffGrid = new(AppointmentOffGridFinding)
		return json.Unmarshal(data, v.AppointmentOffGrid)
	case "APPOINTMENT_LEAD":
		v.AppointmentLead = new(AppointmentLeadFinding)
		return json.Unmarshal(data, v.AppointmentLead)
	case "APPOINTMENT_HORIZON":
		v.AppointmentHorizon = new(AppointmentHorizonFinding)
		return json.Unmarshal(data, v.AppointmentHorizon)
	case "APPOINTMENT_STAFF_CAPACITY":
		v.AppointmentStaffCapacity = new(AppointmentStaffCapacityFinding)
		return json.Unmarshal(data, v.AppointmentStaffCapacity)
	case "APPOINTMENT_CUSTOMER_OVERLAP":
		v.AppointmentCustomerOverlap = new(AppointmentCustomerOverlapFinding)
		return json.Unmarshal(data, v.AppointmentCustomerOverlap)
	}
	return errors.New("CreateBookingFinding: undeclared finding " + strconv.Quote(probe.Code))
}

// MarshalJSON encodes the member that is set as the finding element it
// was decoded from.
func (v CreateBookingFinding) MarshalJSON() ([]byte, error) {
	switch {
	case v.AppointmentPersonOverlap != nil:
		return json.Marshal(v.AppointmentPersonOverlap)
	case v.AppointmentOutsideHours != nil:
		return json.Marshal(v.AppointmentOutsideHours)
	case v.AppointmentClosedException != nil:
		return json.Marshal(v.AppointmentClosedException)
	case v.AppointmentOffGrid != nil:
		return json.Marshal(v.AppointmentOffGrid)
	case v.AppointmentLead != nil:
		return json.Marshal(v.AppointmentLead)
	case v.AppointmentHorizon != nil:
		return json.Marshal(v.AppointmentHorizon)
	case v.AppointmentStaffCapacity != nil:
		return json.Marshal(v.AppointmentStaffCapacity)
	case v.AppointmentCustomerOverlap != nil:
		return json.Marshal(v.AppointmentCustomerOverlap)
	}
	return nil, errors.New("CreateBookingFinding: no finding set")
}

// AsCreateBookingFindings returns the findings of a CONFIRMATION_REQUIRED or
// FINDINGS_BLOCKED problem of CreateBooking in err's chain, in answer order. It
// reports false for any other error and for an undeclared finding.
func AsCreateBookingFindings(err error) ([]CreateBookingFinding, bool) {
	p, ok := asProblem(err)
	if !ok || (p.Code != CodeConfirmationRequired && p.Code != CodeFindingsBlocked) {
		return nil, false
	}
	var details struct {
		Findings []CreateBookingFinding `json:"findings"`
	}
	if json.Unmarshal(p.Details, &details) != nil || len(details.Findings) == 0 {
		return nil, false
	}
	return details.Findings, true
}

// CreateBookingWarning is one warning CreateBooking reports on success: exactly one member is set.
type CreateBookingWarning struct {
	// AppointmentPersonOverlap is the finding APPOINTMENT_PERSON_OVERLAP.
	AppointmentPersonOverlap *AppointmentPersonOverlapFinding
	// AppointmentCustomerOverlap is the finding APPOINTMENT_CUSTOMER_OVERLAP.
	AppointmentCustomerOverlap *AppointmentCustomerOverlapFinding
	// AppointmentLead is the finding APPOINTMENT_LEAD.
	AppointmentLead *AppointmentLeadFinding
}

// UnmarshalJSON decodes the variant the element's code names and rejects
// a code the operation does not declare.
func (v *CreateBookingWarning) UnmarshalJSON(data []byte) error {
	var probe struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	*v = CreateBookingWarning{}
	switch probe.Code {
	case "APPOINTMENT_PERSON_OVERLAP":
		v.AppointmentPersonOverlap = new(AppointmentPersonOverlapFinding)
		if err := json.Unmarshal(data, v.AppointmentPersonOverlap); err != nil {
			return err
		}
		if v.AppointmentPersonOverlap.Enforcement != "notify" {
			return errors.New("CreateBookingWarning: warning enforcement must be notify")
		}
		return nil
	case "APPOINTMENT_CUSTOMER_OVERLAP":
		v.AppointmentCustomerOverlap = new(AppointmentCustomerOverlapFinding)
		if err := json.Unmarshal(data, v.AppointmentCustomerOverlap); err != nil {
			return err
		}
		if v.AppointmentCustomerOverlap.Enforcement != "notify" {
			return errors.New("CreateBookingWarning: warning enforcement must be notify")
		}
		return nil
	case "APPOINTMENT_LEAD":
		v.AppointmentLead = new(AppointmentLeadFinding)
		if err := json.Unmarshal(data, v.AppointmentLead); err != nil {
			return err
		}
		if v.AppointmentLead.Enforcement != "notify" {
			return errors.New("CreateBookingWarning: warning enforcement must be notify")
		}
		return nil
	}
	return errors.New("CreateBookingWarning: undeclared finding " + strconv.Quote(probe.Code))
}

// MarshalJSON encodes the member that is set as the finding element it
// was decoded from.
func (v CreateBookingWarning) MarshalJSON() ([]byte, error) {
	switch {
	case v.AppointmentPersonOverlap != nil:
		return json.Marshal(v.AppointmentPersonOverlap)
	case v.AppointmentCustomerOverlap != nil:
		return json.Marshal(v.AppointmentCustomerOverlap)
	case v.AppointmentLead != nil:
		return json.Marshal(v.AppointmentLead)
	}
	return nil, errors.New("CreateBookingWarning: no finding set")
}

// CreateBookingResult is the success answer of CreateBooking: its output and the warnings it
// reports, in answer order.
type CreateBookingResult struct {
	InventoryReceipt
	Warnings []CreateBookingWarning `json:"warnings"`
}

// UnmarshalJSON decodes the output and its warnings from the flat success body.
func (r *CreateBookingResult) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &r.InventoryReceipt); err != nil {
		return err
	}
	var w struct {
		Warnings []CreateBookingWarning `json:"warnings"`
	}
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	r.Warnings = w.Warnings
	return nil
}

// CancelBookingFinding is one finding CancelBooking reports: exactly one member is set.
type CancelBookingFinding struct {
	// AppointmentCancelCutoff is the finding APPOINTMENT_CANCEL_CUTOFF.
	AppointmentCancelCutoff *AppointmentCancelCutoffFinding
}

// UnmarshalJSON decodes the variant the element's code names and rejects
// a code the operation does not declare.
func (v *CancelBookingFinding) UnmarshalJSON(data []byte) error {
	var probe struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	*v = CancelBookingFinding{}
	switch probe.Code {
	case "APPOINTMENT_CANCEL_CUTOFF":
		v.AppointmentCancelCutoff = new(AppointmentCancelCutoffFinding)
		return json.Unmarshal(data, v.AppointmentCancelCutoff)
	}
	return errors.New("CancelBookingFinding: undeclared finding " + strconv.Quote(probe.Code))
}

// MarshalJSON encodes the member that is set as the finding element it
// was decoded from.
func (v CancelBookingFinding) MarshalJSON() ([]byte, error) {
	switch {
	case v.AppointmentCancelCutoff != nil:
		return json.Marshal(v.AppointmentCancelCutoff)
	}
	return nil, errors.New("CancelBookingFinding: no finding set")
}

// AsCancelBookingFindings returns the findings of a CONFIRMATION_REQUIRED or
// FINDINGS_BLOCKED problem of CancelBooking in err's chain, in answer order. It
// reports false for any other error and for an undeclared finding.
func AsCancelBookingFindings(err error) ([]CancelBookingFinding, bool) {
	p, ok := asProblem(err)
	if !ok || (p.Code != CodeConfirmationRequired && p.Code != CodeFindingsBlocked) {
		return nil, false
	}
	var details struct {
		Findings []CancelBookingFinding `json:"findings"`
	}
	if json.Unmarshal(p.Details, &details) != nil || len(details.Findings) == 0 {
		return nil, false
	}
	return details.Findings, true
}

// RescheduleBookingFinding is one finding RescheduleBooking reports: exactly one member is set.
type RescheduleBookingFinding struct {
	// AppointmentPersonOverlap is the finding APPOINTMENT_PERSON_OVERLAP.
	AppointmentPersonOverlap *AppointmentPersonOverlapFinding
	// AppointmentOutsideHours is the finding APPOINTMENT_OUTSIDE_HOURS.
	AppointmentOutsideHours *AppointmentOutsideHoursFinding
	// AppointmentClosedException is the finding APPOINTMENT_CLOSED_EXCEPTION.
	AppointmentClosedException *AppointmentClosedExceptionFinding
	// AppointmentOffGrid is the finding APPOINTMENT_OFF_GRID.
	AppointmentOffGrid *AppointmentOffGridFinding
	// AppointmentLead is the finding APPOINTMENT_LEAD.
	AppointmentLead *AppointmentLeadFinding
	// AppointmentHorizon is the finding APPOINTMENT_HORIZON.
	AppointmentHorizon *AppointmentHorizonFinding
	// AppointmentStaffCapacity is the finding APPOINTMENT_STAFF_CAPACITY.
	AppointmentStaffCapacity *AppointmentStaffCapacityFinding
	// AppointmentCustomerOverlap is the finding APPOINTMENT_CUSTOMER_OVERLAP.
	AppointmentCustomerOverlap *AppointmentCustomerOverlapFinding
	// AppointmentCancelCutoff is the finding APPOINTMENT_CANCEL_CUTOFF.
	AppointmentCancelCutoff *AppointmentCancelCutoffFinding
}

// UnmarshalJSON decodes the variant the element's code names and rejects
// a code the operation does not declare.
func (v *RescheduleBookingFinding) UnmarshalJSON(data []byte) error {
	var probe struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	*v = RescheduleBookingFinding{}
	switch probe.Code {
	case "APPOINTMENT_PERSON_OVERLAP":
		v.AppointmentPersonOverlap = new(AppointmentPersonOverlapFinding)
		return json.Unmarshal(data, v.AppointmentPersonOverlap)
	case "APPOINTMENT_OUTSIDE_HOURS":
		v.AppointmentOutsideHours = new(AppointmentOutsideHoursFinding)
		return json.Unmarshal(data, v.AppointmentOutsideHours)
	case "APPOINTMENT_CLOSED_EXCEPTION":
		v.AppointmentClosedException = new(AppointmentClosedExceptionFinding)
		return json.Unmarshal(data, v.AppointmentClosedException)
	case "APPOINTMENT_OFF_GRID":
		v.AppointmentOffGrid = new(AppointmentOffGridFinding)
		return json.Unmarshal(data, v.AppointmentOffGrid)
	case "APPOINTMENT_LEAD":
		v.AppointmentLead = new(AppointmentLeadFinding)
		return json.Unmarshal(data, v.AppointmentLead)
	case "APPOINTMENT_HORIZON":
		v.AppointmentHorizon = new(AppointmentHorizonFinding)
		return json.Unmarshal(data, v.AppointmentHorizon)
	case "APPOINTMENT_STAFF_CAPACITY":
		v.AppointmentStaffCapacity = new(AppointmentStaffCapacityFinding)
		return json.Unmarshal(data, v.AppointmentStaffCapacity)
	case "APPOINTMENT_CUSTOMER_OVERLAP":
		v.AppointmentCustomerOverlap = new(AppointmentCustomerOverlapFinding)
		return json.Unmarshal(data, v.AppointmentCustomerOverlap)
	case "APPOINTMENT_CANCEL_CUTOFF":
		v.AppointmentCancelCutoff = new(AppointmentCancelCutoffFinding)
		return json.Unmarshal(data, v.AppointmentCancelCutoff)
	}
	return errors.New("RescheduleBookingFinding: undeclared finding " + strconv.Quote(probe.Code))
}

// MarshalJSON encodes the member that is set as the finding element it
// was decoded from.
func (v RescheduleBookingFinding) MarshalJSON() ([]byte, error) {
	switch {
	case v.AppointmentPersonOverlap != nil:
		return json.Marshal(v.AppointmentPersonOverlap)
	case v.AppointmentOutsideHours != nil:
		return json.Marshal(v.AppointmentOutsideHours)
	case v.AppointmentClosedException != nil:
		return json.Marshal(v.AppointmentClosedException)
	case v.AppointmentOffGrid != nil:
		return json.Marshal(v.AppointmentOffGrid)
	case v.AppointmentLead != nil:
		return json.Marshal(v.AppointmentLead)
	case v.AppointmentHorizon != nil:
		return json.Marshal(v.AppointmentHorizon)
	case v.AppointmentStaffCapacity != nil:
		return json.Marshal(v.AppointmentStaffCapacity)
	case v.AppointmentCustomerOverlap != nil:
		return json.Marshal(v.AppointmentCustomerOverlap)
	case v.AppointmentCancelCutoff != nil:
		return json.Marshal(v.AppointmentCancelCutoff)
	}
	return nil, errors.New("RescheduleBookingFinding: no finding set")
}

// AsRescheduleBookingFindings returns the findings of a CONFIRMATION_REQUIRED or
// FINDINGS_BLOCKED problem of RescheduleBooking in err's chain, in answer order. It
// reports false for any other error and for an undeclared finding.
func AsRescheduleBookingFindings(err error) ([]RescheduleBookingFinding, bool) {
	p, ok := asProblem(err)
	if !ok || (p.Code != CodeConfirmationRequired && p.Code != CodeFindingsBlocked) {
		return nil, false
	}
	var details struct {
		Findings []RescheduleBookingFinding `json:"findings"`
	}
	if json.Unmarshal(p.Details, &details) != nil || len(details.Findings) == 0 {
		return nil, false
	}
	return details.Findings, true
}

// RescheduleBookingWarning is one warning RescheduleBooking reports on success: exactly one member is set.
type RescheduleBookingWarning struct {
	// AppointmentPersonOverlap is the finding APPOINTMENT_PERSON_OVERLAP.
	AppointmentPersonOverlap *AppointmentPersonOverlapFinding
	// AppointmentCustomerOverlap is the finding APPOINTMENT_CUSTOMER_OVERLAP.
	AppointmentCustomerOverlap *AppointmentCustomerOverlapFinding
	// AppointmentLead is the finding APPOINTMENT_LEAD.
	AppointmentLead *AppointmentLeadFinding
}

// UnmarshalJSON decodes the variant the element's code names and rejects
// a code the operation does not declare.
func (v *RescheduleBookingWarning) UnmarshalJSON(data []byte) error {
	var probe struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	*v = RescheduleBookingWarning{}
	switch probe.Code {
	case "APPOINTMENT_PERSON_OVERLAP":
		v.AppointmentPersonOverlap = new(AppointmentPersonOverlapFinding)
		if err := json.Unmarshal(data, v.AppointmentPersonOverlap); err != nil {
			return err
		}
		if v.AppointmentPersonOverlap.Enforcement != "notify" {
			return errors.New("RescheduleBookingWarning: warning enforcement must be notify")
		}
		return nil
	case "APPOINTMENT_CUSTOMER_OVERLAP":
		v.AppointmentCustomerOverlap = new(AppointmentCustomerOverlapFinding)
		if err := json.Unmarshal(data, v.AppointmentCustomerOverlap); err != nil {
			return err
		}
		if v.AppointmentCustomerOverlap.Enforcement != "notify" {
			return errors.New("RescheduleBookingWarning: warning enforcement must be notify")
		}
		return nil
	case "APPOINTMENT_LEAD":
		v.AppointmentLead = new(AppointmentLeadFinding)
		if err := json.Unmarshal(data, v.AppointmentLead); err != nil {
			return err
		}
		if v.AppointmentLead.Enforcement != "notify" {
			return errors.New("RescheduleBookingWarning: warning enforcement must be notify")
		}
		return nil
	}
	return errors.New("RescheduleBookingWarning: undeclared finding " + strconv.Quote(probe.Code))
}

// MarshalJSON encodes the member that is set as the finding element it
// was decoded from.
func (v RescheduleBookingWarning) MarshalJSON() ([]byte, error) {
	switch {
	case v.AppointmentPersonOverlap != nil:
		return json.Marshal(v.AppointmentPersonOverlap)
	case v.AppointmentCustomerOverlap != nil:
		return json.Marshal(v.AppointmentCustomerOverlap)
	case v.AppointmentLead != nil:
		return json.Marshal(v.AppointmentLead)
	}
	return nil, errors.New("RescheduleBookingWarning: no finding set")
}

// RescheduleBookingResult is the success answer of RescheduleBooking: its output and the warnings it
// reports, in answer order.
type RescheduleBookingResult struct {
	InventoryReceipt
	Warnings []RescheduleBookingWarning `json:"warnings"`
}

// UnmarshalJSON decodes the output and its warnings from the flat success body.
func (r *RescheduleBookingResult) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &r.InventoryReceipt); err != nil {
		return err
	}
	var w struct {
		Warnings []RescheduleBookingWarning `json:"warnings"`
	}
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	r.Warnings = w.Warnings
	return nil
}

// RecordPastBookingFinding is one finding RecordPastBooking reports: exactly one member is set.
type RecordPastBookingFinding struct {
	// AppointmentPersonOverlap is the finding APPOINTMENT_PERSON_OVERLAP.
	AppointmentPersonOverlap *AppointmentPersonOverlapFinding
	// AppointmentOutsideHours is the finding APPOINTMENT_OUTSIDE_HOURS.
	AppointmentOutsideHours *AppointmentOutsideHoursFinding
	// AppointmentClosedException is the finding APPOINTMENT_CLOSED_EXCEPTION.
	AppointmentClosedException *AppointmentClosedExceptionFinding
	// AppointmentOffGrid is the finding APPOINTMENT_OFF_GRID.
	AppointmentOffGrid *AppointmentOffGridFinding
	// AppointmentLead is the finding APPOINTMENT_LEAD.
	AppointmentLead *AppointmentLeadFinding
	// AppointmentHorizon is the finding APPOINTMENT_HORIZON.
	AppointmentHorizon *AppointmentHorizonFinding
	// AppointmentStaffCapacity is the finding APPOINTMENT_STAFF_CAPACITY.
	AppointmentStaffCapacity *AppointmentStaffCapacityFinding
	// AppointmentCustomerOverlap is the finding APPOINTMENT_CUSTOMER_OVERLAP.
	AppointmentCustomerOverlap *AppointmentCustomerOverlapFinding
}

// UnmarshalJSON decodes the variant the element's code names and rejects
// a code the operation does not declare.
func (v *RecordPastBookingFinding) UnmarshalJSON(data []byte) error {
	var probe struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	*v = RecordPastBookingFinding{}
	switch probe.Code {
	case "APPOINTMENT_PERSON_OVERLAP":
		v.AppointmentPersonOverlap = new(AppointmentPersonOverlapFinding)
		return json.Unmarshal(data, v.AppointmentPersonOverlap)
	case "APPOINTMENT_OUTSIDE_HOURS":
		v.AppointmentOutsideHours = new(AppointmentOutsideHoursFinding)
		return json.Unmarshal(data, v.AppointmentOutsideHours)
	case "APPOINTMENT_CLOSED_EXCEPTION":
		v.AppointmentClosedException = new(AppointmentClosedExceptionFinding)
		return json.Unmarshal(data, v.AppointmentClosedException)
	case "APPOINTMENT_OFF_GRID":
		v.AppointmentOffGrid = new(AppointmentOffGridFinding)
		return json.Unmarshal(data, v.AppointmentOffGrid)
	case "APPOINTMENT_LEAD":
		v.AppointmentLead = new(AppointmentLeadFinding)
		return json.Unmarshal(data, v.AppointmentLead)
	case "APPOINTMENT_HORIZON":
		v.AppointmentHorizon = new(AppointmentHorizonFinding)
		return json.Unmarshal(data, v.AppointmentHorizon)
	case "APPOINTMENT_STAFF_CAPACITY":
		v.AppointmentStaffCapacity = new(AppointmentStaffCapacityFinding)
		return json.Unmarshal(data, v.AppointmentStaffCapacity)
	case "APPOINTMENT_CUSTOMER_OVERLAP":
		v.AppointmentCustomerOverlap = new(AppointmentCustomerOverlapFinding)
		return json.Unmarshal(data, v.AppointmentCustomerOverlap)
	}
	return errors.New("RecordPastBookingFinding: undeclared finding " + strconv.Quote(probe.Code))
}

// MarshalJSON encodes the member that is set as the finding element it
// was decoded from.
func (v RecordPastBookingFinding) MarshalJSON() ([]byte, error) {
	switch {
	case v.AppointmentPersonOverlap != nil:
		return json.Marshal(v.AppointmentPersonOverlap)
	case v.AppointmentOutsideHours != nil:
		return json.Marshal(v.AppointmentOutsideHours)
	case v.AppointmentClosedException != nil:
		return json.Marshal(v.AppointmentClosedException)
	case v.AppointmentOffGrid != nil:
		return json.Marshal(v.AppointmentOffGrid)
	case v.AppointmentLead != nil:
		return json.Marshal(v.AppointmentLead)
	case v.AppointmentHorizon != nil:
		return json.Marshal(v.AppointmentHorizon)
	case v.AppointmentStaffCapacity != nil:
		return json.Marshal(v.AppointmentStaffCapacity)
	case v.AppointmentCustomerOverlap != nil:
		return json.Marshal(v.AppointmentCustomerOverlap)
	}
	return nil, errors.New("RecordPastBookingFinding: no finding set")
}

// AsRecordPastBookingFindings returns the findings of a CONFIRMATION_REQUIRED or
// FINDINGS_BLOCKED problem of RecordPastBooking in err's chain, in answer order. It
// reports false for any other error and for an undeclared finding.
func AsRecordPastBookingFindings(err error) ([]RecordPastBookingFinding, bool) {
	p, ok := asProblem(err)
	if !ok || (p.Code != CodeConfirmationRequired && p.Code != CodeFindingsBlocked) {
		return nil, false
	}
	var details struct {
		Findings []RecordPastBookingFinding `json:"findings"`
	}
	if json.Unmarshal(p.Details, &details) != nil || len(details.Findings) == 0 {
		return nil, false
	}
	return details.Findings, true
}

// RecordPastBookingWarning is one warning RecordPastBooking reports on success: exactly one member is set.
type RecordPastBookingWarning struct {
	// AppointmentPersonOverlap is the finding APPOINTMENT_PERSON_OVERLAP.
	AppointmentPersonOverlap *AppointmentPersonOverlapFinding
	// AppointmentCustomerOverlap is the finding APPOINTMENT_CUSTOMER_OVERLAP.
	AppointmentCustomerOverlap *AppointmentCustomerOverlapFinding
	// AppointmentOutsideHours is the finding APPOINTMENT_OUTSIDE_HOURS.
	AppointmentOutsideHours *AppointmentOutsideHoursFinding
	// AppointmentClosedException is the finding APPOINTMENT_CLOSED_EXCEPTION.
	AppointmentClosedException *AppointmentClosedExceptionFinding
	// AppointmentOffGrid is the finding APPOINTMENT_OFF_GRID.
	AppointmentOffGrid *AppointmentOffGridFinding
}

// UnmarshalJSON decodes the variant the element's code names and rejects
// a code the operation does not declare.
func (v *RecordPastBookingWarning) UnmarshalJSON(data []byte) error {
	var probe struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	*v = RecordPastBookingWarning{}
	switch probe.Code {
	case "APPOINTMENT_PERSON_OVERLAP":
		v.AppointmentPersonOverlap = new(AppointmentPersonOverlapFinding)
		if err := json.Unmarshal(data, v.AppointmentPersonOverlap); err != nil {
			return err
		}
		if v.AppointmentPersonOverlap.Enforcement != "notify" {
			return errors.New("RecordPastBookingWarning: warning enforcement must be notify")
		}
		return nil
	case "APPOINTMENT_CUSTOMER_OVERLAP":
		v.AppointmentCustomerOverlap = new(AppointmentCustomerOverlapFinding)
		if err := json.Unmarshal(data, v.AppointmentCustomerOverlap); err != nil {
			return err
		}
		if v.AppointmentCustomerOverlap.Enforcement != "notify" {
			return errors.New("RecordPastBookingWarning: warning enforcement must be notify")
		}
		return nil
	case "APPOINTMENT_OUTSIDE_HOURS":
		v.AppointmentOutsideHours = new(AppointmentOutsideHoursFinding)
		if err := json.Unmarshal(data, v.AppointmentOutsideHours); err != nil {
			return err
		}
		if v.AppointmentOutsideHours.Enforcement != "notify" {
			return errors.New("RecordPastBookingWarning: warning enforcement must be notify")
		}
		return nil
	case "APPOINTMENT_CLOSED_EXCEPTION":
		v.AppointmentClosedException = new(AppointmentClosedExceptionFinding)
		if err := json.Unmarshal(data, v.AppointmentClosedException); err != nil {
			return err
		}
		if v.AppointmentClosedException.Enforcement != "notify" {
			return errors.New("RecordPastBookingWarning: warning enforcement must be notify")
		}
		return nil
	case "APPOINTMENT_OFF_GRID":
		v.AppointmentOffGrid = new(AppointmentOffGridFinding)
		if err := json.Unmarshal(data, v.AppointmentOffGrid); err != nil {
			return err
		}
		if v.AppointmentOffGrid.Enforcement != "notify" {
			return errors.New("RecordPastBookingWarning: warning enforcement must be notify")
		}
		return nil
	}
	return errors.New("RecordPastBookingWarning: undeclared finding " + strconv.Quote(probe.Code))
}

// MarshalJSON encodes the member that is set as the finding element it
// was decoded from.
func (v RecordPastBookingWarning) MarshalJSON() ([]byte, error) {
	switch {
	case v.AppointmentPersonOverlap != nil:
		return json.Marshal(v.AppointmentPersonOverlap)
	case v.AppointmentCustomerOverlap != nil:
		return json.Marshal(v.AppointmentCustomerOverlap)
	case v.AppointmentOutsideHours != nil:
		return json.Marshal(v.AppointmentOutsideHours)
	case v.AppointmentClosedException != nil:
		return json.Marshal(v.AppointmentClosedException)
	case v.AppointmentOffGrid != nil:
		return json.Marshal(v.AppointmentOffGrid)
	}
	return nil, errors.New("RecordPastBookingWarning: no finding set")
}

// RecordPastBookingResult is the success answer of RecordPastBooking: its output and the warnings it
// reports, in answer order.
type RecordPastBookingResult struct {
	InventoryReceipt
	Warnings []RecordPastBookingWarning `json:"warnings"`
}

// UnmarshalJSON decodes the output and its warnings from the flat success body.
func (r *RecordPastBookingResult) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &r.InventoryReceipt); err != nil {
		return err
	}
	var w struct {
		Warnings []RecordPastBookingWarning `json:"warnings"`
	}
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	r.Warnings = w.Warnings
	return nil
}
