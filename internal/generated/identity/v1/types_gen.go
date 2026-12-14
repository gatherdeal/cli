// Code generated automatically. DO NOT EDIT.
// Contract: identity v1, bundle digest sha256:0de108caa5febf61247848351a707b1d11d3eab8eb3d9f3f56bd81813b4d419a.
package identityv1

import (
	"encoding/json"
	"errors"
	"time"
)

// DelegatedAccessDeniedDetails are the details of a delegated-access refusal.
type DelegatedAccessDeniedDetails struct {
	Reason DelegatedAccessDenyReason `json:"reason"`
	// MissingPermissions lists the permission keys the access lacks (reason
	// missing_permissions).
	MissingPermissions []PermissionKey `json:"missing_permissions,omitzero"`
}

// DelegatedAccessDenyReason names why the delegated-access gate refused a
// request. It is the wire reason of every 403 DELEGATED_ACCESS_* code (and of
// the 401 DELEGATED_ACCESS_CREDENTIAL_LOCATION).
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

// DelegatedAccessInactiveDetails are the details of DELEGATED_ACCESS_INACTIVE.
type DelegatedAccessInactiveDetails struct {
	Reason DelegatedAccessInactiveReason `json:"reason"`
}

// DelegatedAccessInactiveReason names why the server reports a delegated
// credential inactive.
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

// DelegatedAccessUnsupportedDetails are the details of
// DELEGATED_ACCESS_UNSUPPORTED: ContractVersion is the minimum
// delegated_access_contract_version the server requires.
type DelegatedAccessUnsupportedDetails struct {
	ContractVersion int `json:"contract_version"`
}

// ClientUpgradeRequiredDetails are the details of CLIENT_UPGRADE_REQUIRED.
type ClientUpgradeRequiredDetails struct {
	Client         string `json:"client"`          // Client is the user-agent product name, e.g. "gatherdeal-cli".
	MinVersion     string `json:"min_version"`     // MinVersion is the minimum accepted version (SemVer).
	CurrentVersion string `json:"current_version"` // CurrentVersion is the version the request presented.
}

// PaginationParamsInvalidDetails are the details of PAGINATION_PARAMS_INVALID.
type PaginationParamsInvalidDetails struct {
	Reason    PaginationParamsReason `json:"reason"`
	MaxOffset *int                   `json:"max_offset,omitzero"` // MaxOffset is the offset cap, set with reason offset_too_large.
}

// PaginationParamsReason refines PAGINATION_PARAMS_INVALID.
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

// PaginationCursorInvalidDetails are the details of PAGINATION_CURSOR_INVALID.
type PaginationCursorInvalidDetails struct {
	Reason PaginationCursorReason `json:"reason"`
}

// PaginationCursorReason refines PAGINATION_CURSOR_INVALID.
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

// TotalMode selects whether a list response counts its rows.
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
	Conjunction Conjunction `json:"conjunction,omitzero"`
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

// ListPage is one page of a list in either mode.
type ListPageOutlet struct {
	Data        []Outlet `json:"data"`
	PageSize    int      `json:"page_size"`
	HasNextPage bool     `json:"has_next_page"`
	HasPrevPage bool     `json:"has_prev_page"`
	NextCursor  string   `json:"next_cursor,omitzero"`
	PrevCursor  string   `json:"prev_cursor,omitzero"`
	Page        int      `json:"page,omitzero"`
	TotalItems  *int     `json:"total_items,omitzero"`
	TotalPages  *int     `json:"total_pages,omitzero"`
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

// BusinessHoursInterval is a half-open local-time interval within one day.
// Midnight-crossing openings are split into intervals on consecutive days.
type BusinessHoursInterval struct {
	Start string `json:"start"` // Opening time in local HH:mm, e.g. "09:00".
	End   string `json:"end"`   // Closing time in local HH:mm, after start; "24:00" closes at midnight.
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
