// Code generated automatically. DO NOT EDIT.
// Contract: identity v1, bundle digest sha256:149af9beb353868a8e845f9b8f11ab00a3a8c3a32b10651a8cbed485740fd479.
package identityv1

import (
	"encoding/json"
	"errors"
	"time"
)

// Details of a delegated access refusal.
type DelegatedAccessDeniedDetails struct {
	Reason DelegatedAccessDenyReason `json:"reason"`
	// Permission keys the delegated access lacks; set with reason
	// missing_permissions.
	MissingPermissions []PermissionKey `json:"missing_permissions,omitzero"`
}

// Why a request made with delegated access was refused.
type DelegatedAccessDenyReason string

const (
	DelegatedAccessDenyReasonKindNotAllowed             DelegatedAccessDenyReason = "kind_not_allowed"
	DelegatedAccessDenyReasonAudienceMismatch           DelegatedAccessDenyReason = "audience_mismatch"
	DelegatedAccessDenyReasonTargetMismatch             DelegatedAccessDenyReason = "target_mismatch"
	DelegatedAccessDenyReasonFeatureNotEntitled         DelegatedAccessDenyReason = "feature_not_entitled"
	DelegatedAccessDenyReasonRouteNotAllowed            DelegatedAccessDenyReason = "route_not_allowed"
	DelegatedAccessDenyReasonMissingPermissions         DelegatedAccessDenyReason = "missing_permissions"
	DelegatedAccessDenyReasonEffectNotAllowed           DelegatedAccessDenyReason = "effect_not_allowed"
	DelegatedAccessDenyReasonOutletNotAllowed           DelegatedAccessDenyReason = "outlet_not_allowed"
	DelegatedAccessDenyReasonOrganizationMismatch       DelegatedAccessDenyReason = "organization_mismatch"
	DelegatedAccessDenyReasonFilterNotAllowed           DelegatedAccessDenyReason = "filter_not_allowed"
	DelegatedAccessDenyReasonExpansionNotAllowed        DelegatedAccessDenyReason = "expansion_not_allowed"
	DelegatedAccessDenyReasonImpersonationNotAllowed    DelegatedAccessDenyReason = "impersonation_not_allowed"
	DelegatedAccessDenyReasonCredentialLocation         DelegatedAccessDenyReason = "credential_location"
	DelegatedAccessDenyReasonPrincipalInactive          DelegatedAccessDenyReason = "principal_inactive"
	DelegatedAccessDenyReasonOrganizationKeyNotAdmitted DelegatedAccessDenyReason = "organization_key_not_admitted"
)

// Values returns the valid DelegatedAccessDenyReason values.
func (DelegatedAccessDenyReason) Values() []string {
	return []string{
		string(DelegatedAccessDenyReasonKindNotAllowed),
		string(DelegatedAccessDenyReasonAudienceMismatch),
		string(DelegatedAccessDenyReasonTargetMismatch),
		string(DelegatedAccessDenyReasonFeatureNotEntitled),
		string(DelegatedAccessDenyReasonRouteNotAllowed),
		string(DelegatedAccessDenyReasonMissingPermissions),
		string(DelegatedAccessDenyReasonEffectNotAllowed),
		string(DelegatedAccessDenyReasonOutletNotAllowed),
		string(DelegatedAccessDenyReasonOrganizationMismatch),
		string(DelegatedAccessDenyReasonFilterNotAllowed),
		string(DelegatedAccessDenyReasonExpansionNotAllowed),
		string(DelegatedAccessDenyReasonImpersonationNotAllowed),
		string(DelegatedAccessDenyReasonCredentialLocation),
		string(DelegatedAccessDenyReasonPrincipalInactive),
		string(DelegatedAccessDenyReasonOrganizationKeyNotAdmitted),
	}
}

// Validate reports whether e is a defined DelegatedAccessDenyReason value.
func (e DelegatedAccessDenyReason) Validate() error {
	switch e {
	case DelegatedAccessDenyReasonKindNotAllowed, DelegatedAccessDenyReasonAudienceMismatch, DelegatedAccessDenyReasonTargetMismatch, DelegatedAccessDenyReasonFeatureNotEntitled, DelegatedAccessDenyReasonRouteNotAllowed, DelegatedAccessDenyReasonMissingPermissions, DelegatedAccessDenyReasonEffectNotAllowed, DelegatedAccessDenyReasonOutletNotAllowed, DelegatedAccessDenyReasonOrganizationMismatch, DelegatedAccessDenyReasonFilterNotAllowed, DelegatedAccessDenyReasonExpansionNotAllowed, DelegatedAccessDenyReasonImpersonationNotAllowed, DelegatedAccessDenyReasonCredentialLocation, DelegatedAccessDenyReasonPrincipalInactive, DelegatedAccessDenyReasonOrganizationKeyNotAdmitted:
		return nil
	default:
		return errors.New("invalid DelegatedAccessDenyReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e DelegatedAccessDenyReason) String() string {
	return string(e)
}

// Key identifies a cataloged service permission
// ("<service>.<resource>.<action>").
type PermissionKey string

// Details of the DELEGATED_ACCESS_INACTIVE error.
type DelegatedAccessInactiveDetails struct {
	Reason DelegatedAccessInactiveReason `json:"reason"`
}

// Why a delegated access credential is no longer active.
type DelegatedAccessInactiveReason string

const (
	DelegatedAccessInactiveReasonExpired DelegatedAccessInactiveReason = "expired"
	DelegatedAccessInactiveReasonIdle    DelegatedAccessInactiveReason = "idle"
	DelegatedAccessInactiveReasonRevoked DelegatedAccessInactiveReason = "revoked"
)

// Values returns the valid DelegatedAccessInactiveReason values.
func (DelegatedAccessInactiveReason) Values() []string {
	return []string{
		string(DelegatedAccessInactiveReasonExpired),
		string(DelegatedAccessInactiveReasonIdle),
		string(DelegatedAccessInactiveReasonRevoked),
	}
}

// Validate reports whether e is a defined DelegatedAccessInactiveReason value.
func (e DelegatedAccessInactiveReason) Validate() error {
	switch e {
	case DelegatedAccessInactiveReasonExpired, DelegatedAccessInactiveReasonIdle, DelegatedAccessInactiveReasonRevoked:
		return nil
	default:
		return errors.New("invalid DelegatedAccessInactiveReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e DelegatedAccessInactiveReason) String() string {
	return string(e)
}

// Details of the DELEGATED_ACCESS_UNSUPPORTED error: the client supports too old a
// delegated access version.
type DelegatedAccessUnsupportedDetails struct {
	ContractVersion int `json:"contract_version"`
}

// Details of the CLIENT_UPGRADE_REQUIRED error: the client version is too old.
type ClientUpgradeRequiredDetails struct {
	Client         string `json:"client"`          // Product name from the user agent, for example "gatherdeal-cli".
	MinVersion     string `json:"min_version"`     // Minimum accepted version (SemVer).
	CurrentVersion string `json:"current_version"` // Version the request presented.
}

// The API rate limit that refused the request. The refused request changed
// nothing: wait for retry_after_ms, then send it again. A RATE_LIMITED response
// from any other limit has no details.
type RateLimitedDetails struct {
	Budget RateLimitBudget `json:"budget,omitzero"` // The limit that was exceeded.
	Class  RateClass       `json:"class,omitzero"`  // The class of the refused operation.
	// What the refused request costs, in the same unit as limit: points for the
	// sold budget, 1 request for the web budget.
	Cost int `json:"cost,omitzero"`
	// The most that can be used per minute: points for the sold budget,
	// requests for the web budget.
	Limit int64 `json:"limit,omitzero"`
}

// The per-minute limit a request counts against. sold: your organization's API
// allowance (your own if you have no organization), counted in points. web:
// your use of the GatherDeal web apps, counted as one per request.
type RateLimitBudget string

const (
	RateLimitBudgetSold RateLimitBudget = "sold"
	RateLimitBudgetWeb  RateLimitBudget = "web"
)

// Values returns the valid RateLimitBudget values.
func (RateLimitBudget) Values() []string {
	return []string{
		string(RateLimitBudgetSold),
		string(RateLimitBudgetWeb),
	}
}

// Validate reports whether e is a defined RateLimitBudget value.
func (e RateLimitBudget) Validate() error {
	switch e {
	case RateLimitBudgetSold, RateLimitBudgetWeb:
		return nil
	default:
		return errors.New("invalid RateLimitBudget: " + string(e))
	}
}

// String returns e as a plain string.
func (e RateLimitBudget) String() string {
	return string(e)
}

// What one request to an operation costs against the per-minute API rate limit,
// in points: read 1, write 5, send 5, heavy 10, batch 20. Each operation shows
// its class and points in x-gd-rate. When a request is refused with
// RATE_LIMITED, wait for retry_after_ms before retrying.
type RateClass string

const (
	RateClassRead  RateClass = "read"
	RateClassWrite RateClass = "write"
	RateClassSend  RateClass = "send"
	RateClassHeavy RateClass = "heavy"
	RateClassBatch RateClass = "batch"
)

// Values returns the valid RateClass values.
func (RateClass) Values() []string {
	return []string{
		string(RateClassRead),
		string(RateClassWrite),
		string(RateClassSend),
		string(RateClassHeavy),
		string(RateClassBatch),
	}
}

// Validate reports whether e is a defined RateClass value.
func (e RateClass) Validate() error {
	switch e {
	case RateClassRead, RateClassWrite, RateClassSend, RateClassHeavy, RateClassBatch:
		return nil
	default:
		return errors.New("invalid RateClass: " + string(e))
	}
}

// String returns e as a plain string.
func (e RateClass) String() string {
	return string(e)
}

type FetchOrganizationOpeningDaysInput struct {
	OrganizationID string `json:"-"` // UUID of the organization.
	From           string `json:"-"` // First local date, included.
	To             string `json:"-"` // Last local date, included; at most 62 dates, both ends included.
}

type FetchOpeningDaysOutput struct {
	OpeningDays *OpeningDays `json:"opening_days,omitzero"` // The resolved days of the requested range.
}

// Opening hours for each local date in the requested range, in date order.
type OpeningDays struct {
	// IANA time zone of the intervals; empty when neither the outlet nor the
	// organization has one.
	Timezone string       `json:"timezone"`
	Days     []OpeningDay `json:"days"` // What applies on each requested date, in date order.
}

// Opening hours for one local date. When `intervals` is empty, the location
// is closed if `level` is present. Otherwise, no hours were specified.
type OpeningDay struct {
	Date      string                  `json:"date"`
	Intervals []BusinessHoursInterval `json:"intervals"` // Local intervals; empty when closed or when nothing is stated.
	// Whose statement decided the date: organization or outlet. Absent when no
	// hours are stated, which differs from closed.
	Level      Level                   `json:"level,omitzero"`
	SpecialDay *OpeningHoursSpecialDay `json:"special_day,omitzero"` // The special day that applies; absent when the normal week does by itself.
}

// An opening period within one local day includes the start time but excludes
// the end time. Hours that cross midnight are split across consecutive days.
type BusinessHoursInterval struct {
	Start string `json:"start"` // Opening time in local HH:mm, e.g. "09:00".
	End   string `json:"end"`   // Closing time in local HH:mm, after start; "24:00" closes at midnight.
}

// Level names whose statement decides.
type Level string

// For the specified dates, the organization or outlet closes, sets special
// hours, or explicitly follows its normal weekly schedule.
type OpeningHoursSpecialDay struct {
	ID        string                  `json:"id"`                 // ID of the special day.
	StartDate string                  `json:"start_date"`         // First local date, included.
	EndDate   string                  `json:"end_date"`           // Last local date, included.
	Kind      SpecialDayKind          `json:"kind"`               // Closed, its own hours, or the normal week.
	Intervals []BusinessHoursInterval `json:"intervals,omitzero"` // Set only for kind hours.
	Name      LocalizedText           `json:"name,omitzero"`      // The merchant's own name; without one, show the holiday's.
	Holiday   *OpeningHoursHoliday    `json:"holiday,omitzero"`   // The public holiday this special day is for, if any.
}

// SpecialDayKind says what a special day does to its dates.
type SpecialDayKind string

const (
	SpecialDayKindClosed  SpecialDayKind = "closed"
	SpecialDayKindHours   SpecialDayKind = "hours"
	SpecialDayKindRegular SpecialDayKind = "regular"
)

// Values returns the valid SpecialDayKind values.
func (SpecialDayKind) Values() []string {
	return []string{
		string(SpecialDayKindClosed),
		string(SpecialDayKindHours),
		string(SpecialDayKindRegular),
	}
}

// The ID and name of the public holiday associated with this special day.
type OpeningHoursHoliday struct {
	ID   string        `json:"id"`            // ID of the public holiday.
	Name LocalizedText `json:"name,omitzero"` // Name of the public holiday.
}

// Details of the PAGINATION_PARAMS_INVALID error.
type PaginationParamsInvalidDetails struct {
	Reason PaginationParamsReason `json:"reason"`
	// Largest number of rows a page request may skip; set with reason
	// offset_too_large.
	MaxOffset *int `json:"max_offset,omitzero"`
}

// Why the pagination parameters were refused.
type PaginationParamsReason string

const (
	PaginationParamsReasonSelectorConflict PaginationParamsReason = "selector_conflict"
	PaginationParamsReasonOffsetTooLarge   PaginationParamsReason = "offset_too_large"
	PaginationParamsReasonSortUnknown      PaginationParamsReason = "sort_unknown"
	PaginationParamsReasonSortNotSeekable  PaginationParamsReason = "sort_not_seekable"
	PaginationParamsReasonTotalInvalid     PaginationParamsReason = "total_invalid"
)

// Values returns the valid PaginationParamsReason values.
func (PaginationParamsReason) Values() []string {
	return []string{
		string(PaginationParamsReasonSelectorConflict),
		string(PaginationParamsReasonOffsetTooLarge),
		string(PaginationParamsReasonSortUnknown),
		string(PaginationParamsReasonSortNotSeekable),
		string(PaginationParamsReasonTotalInvalid),
	}
}

// Details of the PAGINATION_CURSOR_INVALID error.
type PaginationCursorInvalidDetails struct {
	Reason PaginationCursorReason `json:"reason"`
}

// Why the pagination cursor was refused.
type PaginationCursorReason string

const (
	PaginationCursorReasonMalformed     PaginationCursorReason = "malformed"
	PaginationCursorReasonVersion       PaginationCursorReason = "version"
	PaginationCursorReasonSortMismatch  PaginationCursorReason = "sort_mismatch"
	PaginationCursorReasonQueryMismatch PaginationCursorReason = "query_mismatch"
)

// Values returns the valid PaginationCursorReason values.
func (PaginationCursorReason) Values() []string {
	return []string{
		string(PaginationCursorReasonMalformed),
		string(PaginationCursorReasonVersion),
		string(PaginationCursorReasonSortMismatch),
		string(PaginationCursorReasonQueryMismatch),
	}
}

type FetchOutletsInput struct {
	// UUID of the organization whose outlets to list. Anonymous callers need it,
	// or an id or code selector, to receive rows; authenticated callers only
	// ever see outlets of their own organization.
	OrganizationID   string   `json:"-"`
	IDs              []string `json:"-"` // Filter by one or more outlet UUIDs.
	Name             string   `json:"-"` // Case-insensitive substring of the outlet name.
	Codes            []string `json:"-"` // Exact outlet codes; repeat the parameter to match any of several.
	IsMaster         *bool    `json:"-"` // Return only master (true) or only non-master (false) outlets. Omit for both.
	WithOwner        bool     `json:"-"` // When true, include a lightweight owner object (id, name, profile image) in each outlet.
	WithOrganization bool     `json:"-"` // When true, include a lightweight organization object (id, code, name, logo) in each outlet.
	SearchTerm       string   `json:"-"` // Case-insensitive substring of the outlet name.
	// Page number (1-based). Selects page mode; mutually exclusive with after
	// and before.
	Page int `json:"-"`
	// Items per page. Defaults to 20, max 100 (larger values are clamped and
	// echoed as page_size).
	PageSize int `json:"-"`
	// Opaque cursor: the page after this position. Pass a previous response's
	// next_cursor.
	After string `json:"-"`
	// Opaque cursor: the page before this position. Pass a previous response's
	// prev_cursor.
	Before string `json:"-"`
	// Whether to count matching rows. Default: exact in page mode, none in
	// cursor mode.
	Total TotalMode `json:"-"`
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
	// Filter is the client-supplied filter group. Query and form parameters
	// use unpadded base64url-encoded JSON; JSON bodies use an object.
	Filter *Group `json:"-"`
}

// Whether a list response counts the matching rows: exact counts them, none
// does not.
type TotalMode string

const (
	TotalModeExact TotalMode = "exact"
	TotalModeNone  TotalMode = "none"
)

// Values returns the valid TotalMode values.
func (TotalMode) Values() []string {
	return []string{
		string(TotalModeExact),
		string(TotalModeNone),
	}
}

// Group combines `rules` and nested `groups` using `conjunction` (`AND` or
// `OR`). Set `negated` to true to reverse the result of the whole group.
//
// To filter by related resources, set `edge` to the relationship name and
// choose a supported `quantifier` (`SOME`, `EVERY`, or `NONE`). Use field
// names from the related resource in that group's rules.
type Group struct {
	Groups      []*Group    `json:"groups,omitzero"`
	Rules       []*Rule     `json:"rules,omitzero"`
	Conjunction Conjunction `json:"conjunction"`
	Edge        string      `json:"edge,omitzero"`
	Quantifier  Quantifier  `json:"quantifier,omitzero"`
	Negated     bool        `json:"negated,omitzero"`
}

// Rule is a single filter condition. Set `field` to the field name and `op`
// to the comparison operator. Supply a JSON `value` if the operator takes one.
type Rule struct {
	Field string          `json:"field,omitzero"`
	Op    Operator        `json:"op,omitzero"`
	Value json.RawMessage `json:"value,omitzero"`
}

// Operator represents a comparison operator used in a filter Rule.
type Operator string

const (
	OperatorEQ             Operator = "EQ"
	OperatorNEQ            Operator = "NEQ"
	OperatorGT             Operator = "GT"
	OperatorGTE            Operator = "GTE"
	OperatorLT             Operator = "LT"
	OperatorLTE            Operator = "LTE"
	OperatorBetween        Operator = "BETWEEN"
	OperatorIN             Operator = "IN"
	OperatorNotIn          Operator = "NOT_IN"
	OperatorContains       Operator = "CONTAINS"
	OperatorStartsWith     Operator = "STARTS_WITH"
	OperatorEndsWith       Operator = "ENDS_WITH"
	OperatorEqFold         Operator = "EQ_FOLD"
	OperatorContainsFold   Operator = "CONTAINS_FOLD"
	OperatorStartsWithFold Operator = "STARTS_WITH_FOLD"
	OperatorEndsWithFold   Operator = "ENDS_WITH_FOLD"
	OperatorIsNull         Operator = "IS_NULL"
	OperatorIsNotNull      Operator = "IS_NOT_NULL"
	OperatorDwithin        Operator = "DWITHIN"
	OperatorHasAny         Operator = "HAS_ANY"
	OperatorHasAll         Operator = "HAS_ALL"
)

// Values returns the valid Operator values.
func (Operator) Values() []string {
	return []string{
		string(OperatorEQ),
		string(OperatorNEQ),
		string(OperatorGT),
		string(OperatorGTE),
		string(OperatorLT),
		string(OperatorLTE),
		string(OperatorBetween),
		string(OperatorIN),
		string(OperatorNotIn),
		string(OperatorContains),
		string(OperatorStartsWith),
		string(OperatorEndsWith),
		string(OperatorEqFold),
		string(OperatorContainsFold),
		string(OperatorStartsWithFold),
		string(OperatorEndsWithFold),
		string(OperatorIsNull),
		string(OperatorIsNotNull),
		string(OperatorDwithin),
		string(OperatorHasAny),
		string(OperatorHasAll),
	}
}

// Validate reports whether e is a defined Operator value.
func (e Operator) Validate() error {
	switch e {
	case OperatorEQ, OperatorNEQ, OperatorGT, OperatorGTE, OperatorLT, OperatorLTE, OperatorBetween, OperatorIN, OperatorNotIn, OperatorContains, OperatorStartsWith, OperatorEndsWith, OperatorEqFold, OperatorContainsFold, OperatorStartsWithFold, OperatorEndsWithFold, OperatorIsNull, OperatorIsNotNull, OperatorDwithin, OperatorHasAny, OperatorHasAll:
		return nil
	default:
		return errors.New("invalid Operator: " + string(e))
	}
}

// String returns e as a plain string.
func (e Operator) String() string {
	return string(e)
}

// Conjunction represents a logical operator used to combine filter Rule values.
type Conjunction string

const (
	ConjunctionAND Conjunction = "AND"
	ConjunctionOR  Conjunction = "OR"
)

// Values returns the valid Conjunction values.
func (Conjunction) Values() []string {
	return []string{
		string(ConjunctionAND),
		string(ConjunctionOR),
	}
}

// Validate reports whether e is a defined Conjunction value.
func (e Conjunction) Validate() error {
	switch e {
	case ConjunctionAND, ConjunctionOR:
		return nil
	default:
		return errors.New("invalid Conjunction: " + string(e))
	}
}

// String returns e as a plain string.
func (e Conjunction) String() string {
	return string(e)
}

// Quantifier controls how a filter group matches related resources when
// `edge` is set. Use `SOME` for at least one match, `EVERY` for all, or `NONE`
// for no matches. Only resources you can read count.
type Quantifier string

const (
	QuantifierSome  Quantifier = "SOME"
	QuantifierEvery Quantifier = "EVERY"
	QuantifierNone  Quantifier = "NONE"
)

// Values returns the valid Quantifier values.
func (Quantifier) Values() []string {
	return []string{
		string(QuantifierSome),
		string(QuantifierEvery),
		string(QuantifierNone),
	}
}

// Validate reports whether e is a defined Quantifier value.
func (e Quantifier) Validate() error {
	switch e {
	case QuantifierSome, QuantifierEvery, QuantifierNone:
		return nil
	default:
		return errors.New("invalid Quantifier: " + string(e))
	}
}

// String returns e as a plain string.
func (e Quantifier) String() string {
	return string(e)
}

type FetchOutletsOutput struct {
	Outlets *ListPageOutlet `json:"outlets,omitzero"` // Page of outlets the caller may read.
}

// One page of a list, selected by page number or by cursor.
type ListPageOutlet struct {
	Data     []Outlet `json:"data"`      // Items of this page; never null.
	PageSize int      `json:"page_size"` // Effective page size after defaults and clamping.
	// Whether a following page may exist. Advisory: the next request can be
	// empty. Clients stop on false, never on a short or empty page.
	HasNextPage bool `json:"has_next_page"`
	HasPrevPage bool `json:"has_prev_page"` // Whether a preceding page may exist.
	// Cursor for the following page; set when has_next_page and the sort is
	// seekable.
	NextCursor string `json:"next_cursor,omitzero"`
	// Cursor for the preceding page; set when has_prev_page, the sort is
	// seekable and data is non-empty.
	PrevCursor string `json:"prev_cursor,omitzero"`
	Page       int    `json:"page,omitzero"`        // 1-based page number; page mode only.
	TotalItems *int   `json:"total_items,omitzero"` // Matching rows; present only when counted (total=exact).
	TotalPages *int   `json:"total_pages,omitzero"` // Pages of page_size; page mode with total=exact only.
}

// An outlet and its organization, owner, and operating settings. Anonymous
// callers receive the basic directory projection, which omits the audit
// instants, description and owner.
type Outlet struct {
	ID       string    `json:"id"`                 // UUID of the outlet.
	CreateAt time.Time `json:"create_at,omitzero"` // When the outlet was created (UTC). Absent in the basic directory projection.
	UpdateAt time.Time `json:"update_at,omitzero"` // When the outlet was last updated (UTC). Absent in the basic directory projection.
	// When the outlet was deleted (UTC). Always absent here: outlet reads never
	// return deleted outlets.
	DeleteAt time.Time `json:"delete_at,omitzero"`
	// Business code of the outlet, unique across organizations. Look an outlet
	// up by code with the list's exact code selector.
	Code        *string         `json:"code,omitzero"`
	Name        string          `json:"name"`                 // Display name of the outlet.
	Description string          `json:"description,omitzero"` // Free-text description. Absent when unset or in the basic directory projection.
	Address     json.RawMessage `json:"address,omitzero"`     // Physical address of the outlet. Absent when unset.
	// IANA time zone override for this outlet, e.g. "Asia/Kuala_Lumpur". Empty
	// or absent means the organization's timezone applies (see the organization
	// expansion).
	Timezone *string `json:"timezone,omitzero"`
	// ISO 4217 currency override for this outlet. Absent means the
	// organization's currency applies (see the organization expansion).
	Currency string `json:"currency,omitzero"`
	// Weekly opening hours of the outlet. Null inherits the organization's
	// current hours.
	BusinessHours *BusinessHours `json:"business_hours,omitzero"`
	// Revision of the outlet's whole business-hours schedule, kept across
	// resets; an inheriting outlet uses its own revision.
	BusinessHoursRevision int64               `json:"business_hours_revision"`
	IsMaster              *bool               `json:"is_master,omitzero"`       // Whether this is a master (headquarters) outlet of its organization.
	OrganizationID        *string             `json:"organization_id,omitzero"` // UUID of the organization that owns the outlet.
	Organization          *OutletOrganization `json:"organization,omitzero"`    // The owning organization; present only when with_organization is true.
	OwnerID               string              `json:"owner_id,omitzero"`        // UUID of the outlet's owner. Absent in the basic directory projection.
	// The outlet's owner; present only when with_owner is true outside the
	// basic directory projection.
	Owner *UserBrief `json:"owner,omitzero"`
}

// Weekly opening hours. A null organization schedule means hours are unset.
// A null outlet schedule inherits the organization's current hours.
type BusinessHours struct {
	Monday    BusinessHoursDay `json:"monday"`    // Monday opening hours.
	Tuesday   BusinessHoursDay `json:"tuesday"`   // Tuesday opening hours.
	Wednesday BusinessHoursDay `json:"wednesday"` // Wednesday opening hours.
	Thursday  BusinessHoursDay `json:"thursday"`  // Thursday opening hours.
	Friday    BusinessHoursDay `json:"friday"`    // Friday opening hours.
	Saturday  BusinessHoursDay `json:"saturday"`  // Saturday opening hours.
	Sunday    BusinessHoursDay `json:"sunday"`    // Sunday opening hours.
}

// Opening hours for one day. An empty `intervals` array means the outlet
// or organization is closed. The server changes `revision` only when this
// day is edited or reset.
type BusinessHoursDay struct {
	Intervals []BusinessHoursInterval `json:"intervals"` // Opening intervals of the day in start order, at most eight; empty when closed.
	Revision  int64                   `json:"revision"`  // Revision of this day, changed only when the day is edited or reset.
}

// Organization details included in an outlet response. The contact fields
// (phone, address, email, website) appear only in the basic directory
// projection.
type OutletOrganization struct {
	Phone    string          `json:"phone,omitzero"`    // Public contact phone of the organization. Basic directory projection only; absent when unset.
	Address  json.RawMessage `json:"address,omitzero"`  // Public address of the organization. Basic directory projection only; absent when unset.
	Email    *string         `json:"email,omitzero"`    // Public contact email of the organization. Basic directory projection only; may be empty.
	Website  *string         `json:"website,omitzero"`  // Website of the organization. Basic directory projection only; may be empty.
	ID       *string         `json:"id,omitzero"`       // UUID of the organization.
	Code     *string         `json:"code,omitzero"`     // Business code of the organization.
	Name     *string         `json:"name,omitzero"`     // Display name of the organization.
	Timezone *string         `json:"timezone,omitzero"` // Organization timezone used as the fallback when the outlet's timezone is empty.
	Currency string          `json:"currency,omitzero"` // Organization currency used as the fallback when the outlet's currency is zero.
	// Weekly opening hours of the organization; null when unset. An outlet
	// with null hours inherits these.
	BusinessHours         *BusinessHours `json:"business_hours,omitzero"`
	BusinessHoursRevision int64          `json:"business_hours_revision"` // Revision of the organization's whole business-hours schedule, kept across resets.
	Logo                  string         `json:"logo,omitzero"`           // Logo of the organization. Absent when unset.
}

// A user reference with an `id` and, when available, a `name` and
// `profile_image`.
type UserBrief struct {
	ID           string `json:"id"`                     // UUID of the user.
	Name         string `json:"name,omitzero"`          // Display name of the user. Absent when the user has no name.
	ProfileImage string `json:"profile_image,omitzero"` // Profile image of the user. Absent when unset.
}

// FetchOutletByIDInput selects one outlet by its UUID.
type FetchOutletByIDInput struct {
	// UUID of the outlet to fetch. To find an outlet by its code, list
	// outlets with the exact code selector.
	IDOrCode         string `json:"-"`
	WithOwner        bool   `json:"-"` // When true, include a lightweight owner object (id, name, profile image).
	WithOrganization bool   `json:"-"` // When true, include a lightweight organization object (id, code, name, logo).
}

type FetchOutletByIDOutput struct {
	// TierUser, customer, and anonymous viewers receive only basic outlet fields;
	// organization members and system viewers receive their richer projection.
	Outlet *Outlet `json:"outlet,omitzero"`
}

type FetchOutletOpeningDaysInput struct {
	OutletID string `json:"-"` // UUID of the outlet.
	From     string `json:"-"` // First local date, included.
	To       string `json:"-"` // Last local date, included; at most 62 dates, both ends included.
}
