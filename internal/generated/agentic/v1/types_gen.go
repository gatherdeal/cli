// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:c77ef93c75a022673f7703451051434e9d0f57ad2427c289699882b4b5afdae0.
package agenticv1

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Details about why delegated access was refused.
type DelegatedAccessDeniedDetails struct {
	Reason             DelegatedAccessDenyReason `json:"reason"`
	MissingPermissions []PermissionKey           `json:"missing_permissions,omitzero"` // Permission keys required for the request when the reason is missing_permissions.
}

// Reason the request was refused when using delegated access.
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

// Details about a delegated credential that is no longer active.
type DelegatedAccessInactiveDetails struct {
	Reason DelegatedAccessInactiveReason `json:"reason"`
}

// Why the delegated credential is no longer active.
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

// Minimum delegated access contract version the client must support.
type DelegatedAccessUnsupportedDetails struct {
	ContractVersion int `json:"contract_version"`
}

// Client version information for CLIENT_UPGRADE_REQUIRED.
type ClientUpgradeRequiredDetails struct {
	Client         string `json:"client"`          // The User-Agent product name, such as gatherdeal-cli.
	MinVersion     string `json:"min_version"`     // Earliest supported client version.
	CurrentVersion string `json:"current_version"` // Client version supplied in the request.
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

// Features the organization’s plan must include to use this operation.
type FeatureNotEntitledDetails struct {
	MissingFeatures []FeatureKey `json:"missing_features"` // Required feature keys missing from the organization’s plan, in sorted order.
}

// Identifies a feature using <service_code>.<feature_code>.
type FeatureKey string

const (
	FeatureKeyAgenticAccess     FeatureKey = "agentic.access"
	FeatureKeyAppointmentAccess FeatureKey = "appointment.access"
	FeatureKeyBillingAccess     FeatureKey = "billing.access"
	FeatureKeyCommissionAccess  FeatureKey = "commission.access"
	FeatureKeyCRMAccess         FeatureKey = "crm.access"
	FeatureKeyECommerceAccess   FeatureKey = "ecommerce.access"
	FeatureKeyFormAccess        FeatureKey = "form.access"
	FeatureKeyInferenceAccess   FeatureKey = "inference.access"
	FeatureKeyInventoryAccess   FeatureKey = "inventory.access"
	FeatureKeyKnowledgeAccess   FeatureKey = "knowledge.access"
	FeatureKeyMarketingAccess   FeatureKey = "marketing.access"
	FeatureKeyMessagingAccess   FeatureKey = "messaging.access"
	FeatureKeyPOSAccess         FeatureKey = "pos.access"
)

// Values returns the valid FeatureKey values.
func (FeatureKey) Values() []string {
	return []string{
		string(FeatureKeyAgenticAccess),
		string(FeatureKeyAppointmentAccess),
		string(FeatureKeyBillingAccess),
		string(FeatureKeyCommissionAccess),
		string(FeatureKeyCRMAccess),
		string(FeatureKeyECommerceAccess),
		string(FeatureKeyFormAccess),
		string(FeatureKeyInferenceAccess),
		string(FeatureKeyInventoryAccess),
		string(FeatureKeyKnowledgeAccess),
		string(FeatureKeyMarketingAccess),
		string(FeatureKeyMessagingAccess),
		string(FeatureKeyPOSAccess),
	}
}

// Validate reports whether e is a defined FeatureKey value.
func (e FeatureKey) Validate() error {
	switch e {
	case FeatureKeyAgenticAccess, FeatureKeyAppointmentAccess, FeatureKeyBillingAccess, FeatureKeyCommissionAccess, FeatureKeyCRMAccess, FeatureKeyECommerceAccess, FeatureKeyFormAccess, FeatureKeyInferenceAccess, FeatureKeyInventoryAccess, FeatureKeyKnowledgeAccess, FeatureKeyMarketingAccess, FeatureKeyMessagingAccess, FeatureKeyPOSAccess:
		return nil
	default:
		return errors.New("invalid FeatureKey: " + string(e))
	}
}

// String returns e as a plain string.
func (e FeatureKey) String() string {
	return string(e)
}

type GetAgentActivityMetricsInput struct {
	From      string   `json:"-"`
	To        string   `json:"-"`
	TimeZone  *string  `json:"-"`
	StaffIDs  []string `json:"-"`
	OutletIDs []string `json:"-"`
	BindingID string   `json:"-"`
	GroupBy   *string  `json:"-"`
	Top       *int     `json:"-"`
}

type GetAgentActivityMetricsOutput struct {
	Period AgentActivityMetricsPeriod  `json:"period"`
	Scope  AgentActivityMetricsScope   `json:"scope"`
	Totals AgentActivityCounts         `json:"totals"`
	Groups []AgentActivityMetricsGroup `json:"groups"`
}

type AgentActivityMetricsPeriod struct {
	From     string `json:"from"`
	To       string `json:"to"`
	TimeZone string `json:"time_zone"`
}

type AgentActivityMetricsScope struct {
	Outlets string `json:"outlets"`
}

type AgentActivityCounts struct {
	Admitted   int64 `json:"admitted"`
	Completed  int64 `json:"completed"`
	Handoff    int64 `json:"handoff"`
	Blocked    int64 `json:"blocked"`
	Failed     int64 `json:"failed"`
	Cancelled  int64 `json:"cancelled"`
	Superseded int64 `json:"superseded"`
	InProgress int64 `json:"in_progress"`
}

type AgentActivityMetricsGroup struct {
	StaffID    *string                   `json:"staff_id,omitzero"`
	OutletID   *string                   `json:"outlet_id,omitzero"`
	Unassigned bool                      `json:"unassigned,omitzero"`
	Other      bool                      `json:"other,omitzero"`
	Totals     AgentActivityCounts       `json:"totals"`
	Days       []AgentActivityMetricsDay `json:"days"`
}

type AgentActivityMetricsDay struct {
	Date   string              `json:"date"`
	Counts AgentActivityCounts `json:"counts"`
}

// Details about invalid pagination parameters.
type PaginationParamsInvalidDetails struct {
	Reason    PaginationParamsReason `json:"reason"`
	MaxOffset *int                   `json:"max_offset,omitzero"` // Largest allowed offset when the reason is offset_too_large. Use cursor pagination to continue.
}

// Reason the pagination parameters are invalid.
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

// Details about an invalid pagination cursor.
type PaginationCursorInvalidDetails struct {
	Reason PaginationCursorReason `json:"reason"`
}

// Reason the pagination cursor is invalid.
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

type ListAgentActivityMetricTurnsInput struct {
	From      string   `json:"-"`
	To        string   `json:"-"`
	TimeZone  *string  `json:"-"`
	StaffIDs  []string `json:"-"`
	OutletIDs []string `json:"-"`
	BindingID string   `json:"-"`
	GroupBy   *string  `json:"-"`
	Top       *int     `json:"-"`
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
	Before      string                   `json:"-"`
	Total       TotalMode                `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	Date        string                   `json:"-"`
	Outcome     AgentActivityOutcome     `json:"-"`
	GroupID     *string                  `json:"-"`
	GroupBucket AgentActivityGroupBucket `json:"-"`
}

// Controls whether the list response includes a count of matching items.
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

type AgentActivityOutcome string

const (
	AgentActivityOutcomeAdmitted   AgentActivityOutcome = "admitted"
	AgentActivityOutcomeInProgress AgentActivityOutcome = "in_progress"
	AgentActivityOutcomeCompleted  AgentActivityOutcome = "completed"
	AgentActivityOutcomeHandoff    AgentActivityOutcome = "handoff"
	AgentActivityOutcomeBlocked    AgentActivityOutcome = "blocked"
	AgentActivityOutcomeFailed     AgentActivityOutcome = "failed"
	AgentActivityOutcomeCancelled  AgentActivityOutcome = "cancelled"
	AgentActivityOutcomeSuperseded AgentActivityOutcome = "superseded"
)

// Values returns the valid AgentActivityOutcome values.
func (AgentActivityOutcome) Values() []string {
	return []string{
		string(AgentActivityOutcomeAdmitted),
		string(AgentActivityOutcomeInProgress),
		string(AgentActivityOutcomeCompleted),
		string(AgentActivityOutcomeHandoff),
		string(AgentActivityOutcomeBlocked),
		string(AgentActivityOutcomeFailed),
		string(AgentActivityOutcomeCancelled),
		string(AgentActivityOutcomeSuperseded),
	}
}

type AgentActivityGroupBucket string

const (
	AgentActivityGroupBucketUnassigned AgentActivityGroupBucket = "unassigned"
	AgentActivityGroupBucketOther      AgentActivityGroupBucket = "other"
)

// Values returns the valid AgentActivityGroupBucket values.
func (AgentActivityGroupBucket) Values() []string {
	return []string{
		string(AgentActivityGroupBucketUnassigned),
		string(AgentActivityGroupBucketOther),
	}
}

type ListAgentActivityMetricTurnsOutput struct {
	Turns ListPageAgentActivityMetricTurn `json:"turns"`
}

// One page of results, selected by page number or cursor.
type ListPageAgentActivityMetricTurn struct {
	Data     []AgentActivityMetricTurn `json:"data"`      // Items of this page; never null.
	PageSize int                       `json:"page_size"` // Effective page size after defaults and clamping.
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

type AgentActivityMetricTurn struct {
	ID          string               `json:"id"`
	ExecutionID string               `json:"execution_id"`
	TraceID     *string              `json:"trace_ref,omitzero"`
	CreateAt    time.Time            `json:"create_at"`
	Outcome     AgentActivityOutcome `json:"outcome"`
}

type ListAgentBindingsInput struct {
	AgentKey string `json:"-"`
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
	// Filter is the client-supplied filter group. Query and form parameters
	// use unpadded base64url-encoded JSON; JSON bodies use an object.
	Filter *Group `json:"-"`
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

// A single filter condition. Set field to the field name and op to the comparison operator. Supply a JSON value if the operator takes one.
type Rule struct {
	Field string          `json:"field,omitzero"`
	Op    Operator        `json:"op,omitzero"`
	Value json.RawMessage `json:"value,omitzero"`
}

// Comparison operator used in a filter condition.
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

// Logical operator used to combine filter conditions.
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

type ListAgentBindingsOutput struct {
	Bindings ListPageAgentBinding `json:"bindings"`
}

// One page of results, selected by page number or cursor.
type ListPageAgentBinding struct {
	Data     []AgentBinding `json:"data"`      // Items of this page; never null.
	PageSize int            `json:"page_size"` // Effective page size after defaults and clamping.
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

type AgentBinding struct {
	ID                        string                 `json:"id"`
	CreateAt                  time.Time              `json:"create_at"`
	UpdateAt                  time.Time              `json:"update_at"`
	OrganizationID            string                 `json:"organization_id"`
	OutletID                  string                 `json:"outlet_id,omitzero"`
	CreateByUserID            string                 `json:"create_by_user_id,omitzero"`
	AgentKey                  string                 `json:"agent_key"`
	Trigger                   AgentTrigger           `json:"trigger"`
	PublishedEnabled          bool                   `json:"is_enabled"`
	ConfigView                AgentBindingConfigView `json:"config_view"`                  // Configured binding limits and output pipes and capability switches.
	EffectiveMaxReplyMessages int                    `json:"effective_max_reply_messages"` // Effective maximum number of messages in a reply.
	EffectiveFollowUps        EffectiveFollowUps     `json:"effective_follow_ups"`         // Effective scheduling and cancellation policy for follow-ups.
	Agent                     AgentBrief             `json:"agent"`
}

// Event or request that starts a run for this binding.
type AgentTrigger string

const (
	AgentTriggerAPI                          AgentTrigger = "api"
	AgentTriggerMessagingChatMessageReceived AgentTrigger = "messaging.chat.message.received"
	AgentTriggerScheduleCustomerFired        AgentTrigger = "schedule.customer.fired"
)

// Values returns the valid AgentTrigger values.
func (AgentTrigger) Values() []string {
	return []string{
		string(AgentTriggerAPI),
		string(AgentTriggerMessagingChatMessageReceived),
		string(AgentTriggerScheduleCustomerFired),
	}
}

// Validate reports whether e is a defined AgentTrigger value.
func (e AgentTrigger) Validate() error {
	switch e {
	case AgentTriggerAPI, AgentTriggerMessagingChatMessageReceived, AgentTriggerScheduleCustomerFired:
		return nil
	default:
		return errors.New("invalid AgentTrigger: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentTrigger) String() string {
	return string(e)
}

type AgentBindingConfigView struct {
	MaxReplyMessages int `json:"max_reply_messages,omitzero"` // Maximum reply messages per turn. Omitted when the binding uses the default.
	// Maximum live turns per organization-local calendar day (default Asia/Kuala_Lumpur).
	// Omitted when no binding override is configured.
	DailyTurnBudget int                                `json:"daily_turn_budget,omitzero"`
	OutputPipes     []AgentBindingProfilePipes         `json:"output_pipes,omitzero"` // Output pipe selections grouped by runtime profile.
	Capabilities    []AgentBindingConfiguredCapability `json:"capabilities,omitzero"` // Configured capability switches.
}

type AgentBindingProfilePipes struct {
	Profile AgentProfile `json:"profile"`
	Pipes   []string     `json:"pipes"`
}

// Profile that determines which tools are available to the run.
type AgentProfile string

const (
	AgentProfileCustomer AgentProfile = "customer"
	AgentProfileOperator AgentProfile = "operator"
)

// Values returns the valid AgentProfile values.
func (AgentProfile) Values() []string {
	return []string{
		string(AgentProfileCustomer),
		string(AgentProfileOperator),
	}
}

// Validate reports whether e is a defined AgentProfile value.
func (e AgentProfile) Validate() error {
	switch e {
	case AgentProfileCustomer, AgentProfileOperator:
		return nil
	default:
		return errors.New("invalid AgentProfile: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentProfile) String() string {
	return string(e)
}

type AgentBindingConfiguredCapability struct {
	Key              string `json:"key"`
	PublishedEnabled bool   `json:"is_enabled"`
}

type EffectiveFollowUps struct {
	MaxPendingPerChat                   int                 `json:"max_pending_per_chat"`            // Maximum pending follow-ups per chat.
	MaxAttemptsPerEpisode               int                 `json:"max_attempts_per_episode"`        // Maximum scheduled attempts in one follow-up episode.
	PublishedForceCancelOnCustomerReply bool                `json:"has_customer_reply_cancellation"` // Whether a customer reply cancels pending follow-ups.
	SendWindow                          *FollowUpSendWindow `json:"send_window,omitzero"`            // Allowed send window in the schedule timezone.
}

// Daily interval in the schedule’s local time zone, including the
// start time and excluding the end time.
type FollowUpSendWindow struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// Identifies an agent definition by key and version. The display name,
// when included, is the current name of the agent.
type AgentBrief struct {
	Key     string `json:"key,omitzero"`
	Version string `json:"version,omitzero"`
}

type GetAgentBindingEffectiveConfigInput struct {
	ID                string  `json:"-"`
	ConfigRef         string  `json:"-"`
	ChangesetID       *string `json:"-"`
	ChangesetRevision *int    `json:"-"`
}

type GetAgentBindingEffectiveConfigOutput struct {
	Config AgentBindingEffectiveConfig `json:"config"`
}

type AgentBindingEffectiveConfig struct {
	Binding              AgentBindingPublic                `json:"binding"`
	DefinitionVersion    string                            `json:"definition_version"`
	Sections             []AgentEffectiveConfigSection     `json:"sections"`
	TenantSkills         []AgentEffectiveConfigTenantSkill `json:"tenant_skills"`
	SystemSkills         []AgentEffectiveConfigSystemSkill `json:"system_skills"`
	Invariants           AgentEffectiveConfigInvariants    `json:"invariants"`
	ConfigRef            AgentEffectiveConfigRef           `json:"config_ref"`
	InstructionRevisions []InstructionRevisionPin          `json:"instruction_revisions"`
}

type AgentBindingPublic struct {
	ID           string                         `json:"id"`
	AgentKey     string                         `json:"agent_key"`
	OutletID     string                         `json:"outlet_id,omitzero"`
	StaffID      string                         `json:"staff_id,omitzero"`
	Trigger      AgentTrigger                   `json:"trigger"`
	Enabled      bool                           `json:"is_enabled"`
	Capabilities []AgentBindingCapabilitySwitch `json:"capabilities"`
}

type AgentBindingCapabilitySwitch struct {
	Name    string `json:"name"`
	Enabled bool   `json:"is_enabled"`
}

type AgentEffectiveConfigSection struct {
	Key            string        `json:"key"`
	Title          string        `json:"title"`
	Body           string        `json:"body"`
	Source         SectionSource `json:"source"`
	RevisionNumber int           `json:"revision_number,omitzero"`
	Overridable    bool          `json:"is_overridable"`
}

// Where the active instruction section was defined.
type SectionSource string

const (
	SectionSourceDefault      SectionSource = "default"
	SectionSourceOrganization SectionSource = "organization"
	SectionSourceAgent        SectionSource = "agent"
	SectionSourceStaff        SectionSource = "staff"
)

// Values returns the valid SectionSource values.
func (SectionSource) Values() []string {
	return []string{
		string(SectionSourceDefault),
		string(SectionSourceOrganization),
		string(SectionSourceAgent),
		string(SectionSourceStaff),
	}
}

// Validate reports whether e is a defined SectionSource value.
func (e SectionSource) Validate() error {
	switch e {
	case SectionSourceDefault, SectionSourceOrganization, SectionSourceAgent, SectionSourceStaff:
		return nil
	default:
		return errors.New("invalid SectionSource: " + string(e))
	}
}

// String returns e as a plain string.
func (e SectionSource) String() string {
	return string(e)
}

type AgentEffectiveConfigTenantSkill struct {
	Name           string      `json:"name"`
	Title          string      `json:"title"`
	Description    string      `json:"description"`
	Body           string      `json:"body"`
	Source         SkillSource `json:"source"`
	RevisionNumber int         `json:"revision_number"`
}

// Where an available skill was defined.
type SkillSource string

const (
	SkillSourceSystem       SkillSource = "system"
	SkillSourceOrganization SkillSource = "organization"
	SkillSourceAgent        SkillSource = "agent"
	SkillSourceStaff        SkillSource = "staff"
)

// Values returns the valid SkillSource values.
func (SkillSource) Values() []string {
	return []string{
		string(SkillSourceSystem),
		string(SkillSourceOrganization),
		string(SkillSourceAgent),
		string(SkillSourceStaff),
	}
}

// Validate reports whether e is a defined SkillSource value.
func (e SkillSource) Validate() error {
	switch e {
	case SkillSourceSystem, SkillSourceOrganization, SkillSourceAgent, SkillSourceStaff:
		return nil
	default:
		return errors.New("invalid SkillSource: " + string(e))
	}
}

// String returns e as a plain string.
func (e SkillSource) String() string {
	return string(e)
}

type AgentEffectiveConfigSystemSkill struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type AgentEffectiveConfigInvariants struct {
	Count  int      `json:"count"`
	Titles []string `json:"titles"`
}

type AgentEffectiveConfigRef struct {
	Kind              string  `json:"kind"`
	ChangesetID       *string `json:"changeset_id,omitzero"`
	ChangesetRevision int     `json:"changeset_revision,omitzero"`
}

type InstructionRevisionPin struct {
	Scope  AgentLayerScope `json:"scope"`
	Number int             `json:"number"`
}

// Where instructions or skills apply: the organization, one agent,
// or one AI staff member.
type AgentLayerScope string

const (
	AgentLayerScopeOrganization AgentLayerScope = "organization"
	AgentLayerScopeAgent        AgentLayerScope = "agent"
	AgentLayerScopeStaff        AgentLayerScope = "staff"
)

// Values returns the valid AgentLayerScope values.
func (AgentLayerScope) Values() []string {
	return []string{
		string(AgentLayerScopeOrganization),
		string(AgentLayerScopeAgent),
		string(AgentLayerScopeStaff),
	}
}

// Validate reports whether e is a defined AgentLayerScope value.
func (e AgentLayerScope) Validate() error {
	switch e {
	case AgentLayerScopeOrganization, AgentLayerScopeAgent, AgentLayerScopeStaff:
		return nil
	default:
		return errors.New("invalid AgentLayerScope: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentLayerScope) String() string {
	return string(e)
}

type ListPublishedChangesetsInput struct {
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
}

type ListPublishedChangesetsOutput struct {
	Changesets ListPagePublishedChangeset `json:"changesets"`
}

// One page of results, selected by page number or cursor.
type ListPagePublishedChangeset struct {
	Data     []PublishedChangeset `json:"data"`      // Items of this page; never null.
	PageSize int                  `json:"page_size"` // Effective page size after defaults and clamping.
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

type PublishedChangeset struct {
	ID          string               `json:"id"`
	Title       string               `json:"title"`
	Note        string               `json:"note"`
	Origin      AgentChangesetOrigin `json:"origin"`
	State       AgentChangesetState  `json:"state"`
	Revision    int                  `json:"revision"`
	RollbackOf  *string              `json:"rollback_of_id,omitzero"`
	CreateAt    time.Time            `json:"create_at"`
	UpdateAt    time.Time            `json:"update_at"`
	PublishedAt *time.Time           `json:"published_at,omitzero"`
}

type AgentChangesetOrigin string

const (
	AgentChangesetOriginExplicit AgentChangesetOrigin = "explicit"
	AgentChangesetOriginRollback AgentChangesetOrigin = "rollback"
)

// Values returns the valid AgentChangesetOrigin values.
func (AgentChangesetOrigin) Values() []string {
	return []string{
		string(AgentChangesetOriginExplicit),
		string(AgentChangesetOriginRollback),
	}
}

// Validate reports whether e is a defined AgentChangesetOrigin value.
func (e AgentChangesetOrigin) Validate() error {
	switch e {
	case AgentChangesetOriginExplicit, AgentChangesetOriginRollback:
		return nil
	default:
		return errors.New("invalid AgentChangesetOrigin: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentChangesetOrigin) String() string {
	return string(e)
}

type AgentChangesetState string

const (
	AgentChangesetStateOpen          AgentChangesetState = "open"
	AgentChangesetStatePublishing    AgentChangesetState = "publishing"
	AgentChangesetStatePublished     AgentChangesetState = "published"
	AgentChangesetStateDiscarded     AgentChangesetState = "discarded"
	AgentChangesetStatePublishFailed AgentChangesetState = "publish_failed"
)

// Values returns the valid AgentChangesetState values.
func (AgentChangesetState) Values() []string {
	return []string{
		string(AgentChangesetStateOpen),
		string(AgentChangesetStatePublishing),
		string(AgentChangesetStatePublished),
		string(AgentChangesetStateDiscarded),
		string(AgentChangesetStatePublishFailed),
	}
}

// Validate reports whether e is a defined AgentChangesetState value.
func (e AgentChangesetState) Validate() error {
	switch e {
	case AgentChangesetStateOpen, AgentChangesetStatePublishing, AgentChangesetStatePublished, AgentChangesetStateDiscarded, AgentChangesetStatePublishFailed:
		return nil
	default:
		return errors.New("invalid AgentChangesetState: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentChangesetState) String() string {
	return string(e)
}

type CreatePublishedChangesetInput struct {
	Title string `json:"title"`
	Note  string `json:"note,omitzero"`
}

// Identifies the resource affected by the request. Retry with the same idempotency key to receive the same acknowledgment.
type KeyedAcknowledgment struct {
	ID string `json:"id"`
}

type GetPublishedChangesetInput struct {
	ID string `json:"-"`
}

type GetPublishedChangesetOutput struct {
	Changeset PublishedChangesetDetail `json:"changeset"`
}

type PublishedChangesetDetail struct {
	ID          string                   `json:"id"`
	Title       string                   `json:"title"`
	Note        string                   `json:"note"`
	Origin      AgentChangesetOrigin     `json:"origin"`
	State       AgentChangesetState      `json:"state"`
	Revision    int                      `json:"revision"`
	RollbackOf  *string                  `json:"rollback_of_id,omitzero"`
	CreateAt    time.Time                `json:"create_at"`
	UpdateAt    time.Time                `json:"update_at"`
	PublishedAt *time.Time               `json:"published_at,omitzero"`
	Items       []PublishedChangesetItem `json:"items"`
}

type PublishedChangesetItem struct {
	Kind     AgentChangesetItemKind         `json:"kind"`
	Withheld bool                           `json:"is_withheld,omitzero"`
	Details  *PublishedChangesetItemDetails `json:"details,omitzero"`
}

type AgentChangesetItemKind string

const (
	AgentChangesetItemKindInstruction    AgentChangesetItemKind = "instruction"
	AgentChangesetItemKindSkill          AgentChangesetItemKind = "skill"
	AgentChangesetItemKindKnowledgeEntry AgentChangesetItemKind = "knowledge_entry"
)

// Values returns the valid AgentChangesetItemKind values.
func (AgentChangesetItemKind) Values() []string {
	return []string{
		string(AgentChangesetItemKindInstruction),
		string(AgentChangesetItemKindSkill),
		string(AgentChangesetItemKindKnowledgeEntry),
	}
}

// Validate reports whether e is a defined AgentChangesetItemKind value.
func (e AgentChangesetItemKind) Validate() error {
	switch e {
	case AgentChangesetItemKindInstruction, AgentChangesetItemKindSkill, AgentChangesetItemKindKnowledgeEntry:
		return nil
	default:
		return errors.New("invalid AgentChangesetItemKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentChangesetItemKind) String() string {
	return string(e)
}

type PublishedChangesetItemDetails struct {
	ID         string                     `json:"id"`
	Op         AgentChangesetItemOp       `json:"op"`
	Target     AgentChangesetTarget       `json:"target"`
	Base       AgentChangesetBase         `json:"base"`
	VersionID  *string                    `json:"version_id,omitzero"`
	RevisionID *string                    `json:"revision_id,omitzero"`
	Live       AgentChangesetBase         `json:"live"`
	Before     *PublishedChangesetContent `json:"before,omitzero"`
	After      *PublishedChangesetContent `json:"after,omitzero"`
	Stale      bool                       `json:"is_stale"`
}

type AgentChangesetItemOp string

const (
	AgentChangesetItemOpUpsert  AgentChangesetItemOp = "upsert"
	AgentChangesetItemOpRemove  AgentChangesetItemOp = "remove"
	AgentChangesetItemOpDisable AgentChangesetItemOp = "disable"
)

// Values returns the valid AgentChangesetItemOp values.
func (AgentChangesetItemOp) Values() []string {
	return []string{
		string(AgentChangesetItemOpUpsert),
		string(AgentChangesetItemOpRemove),
		string(AgentChangesetItemOpDisable),
	}
}

// Validate reports whether e is a defined AgentChangesetItemOp value.
func (e AgentChangesetItemOp) Validate() error {
	switch e {
	case AgentChangesetItemOpUpsert, AgentChangesetItemOpRemove, AgentChangesetItemOpDisable:
		return nil
	default:
		return errors.New("invalid AgentChangesetItemOp: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentChangesetItemOp) String() string {
	return string(e)
}

type AgentChangesetTarget struct {
	Scope    AgentLayerScope `json:"scope,omitzero"`
	AgentKey string          `json:"agent_key,omitzero"`
	StaffID  *string         `json:"staff_id,omitzero"`
	SkillID  *string         `json:"skill_id,omitzero"`
	Name     string          `json:"name,omitzero"`
	EntryID  *string         `json:"entry_id,omitzero"`
}

type AgentChangesetBase struct {
	State      AgentChangesetTargetState `json:"state"`
	RevisionID *string                   `json:"revision_id,omitzero"`
}

type AgentChangesetTargetState string

const (
	AgentChangesetTargetStateAbsent      AgentChangesetTargetState = "absent"
	AgentChangesetTargetStateRevision    AgentChangesetTargetState = "revision"
	AgentChangesetTargetStateDisabled    AgentChangesetTargetState = "disabled"
	AgentChangesetTargetStateUnpublished AgentChangesetTargetState = "unpublished"
)

// Values returns the valid AgentChangesetTargetState values.
func (AgentChangesetTargetState) Values() []string {
	return []string{
		string(AgentChangesetTargetStateAbsent),
		string(AgentChangesetTargetStateRevision),
		string(AgentChangesetTargetStateDisabled),
		string(AgentChangesetTargetStateUnpublished),
	}
}

// Validate reports whether e is a defined AgentChangesetTargetState value.
func (e AgentChangesetTargetState) Validate() error {
	switch e {
	case AgentChangesetTargetStateAbsent, AgentChangesetTargetStateRevision, AgentChangesetTargetStateDisabled, AgentChangesetTargetStateUnpublished:
		return nil
	default:
		return errors.New("invalid AgentChangesetTargetState: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentChangesetTargetState) String() string {
	return string(e)
}

type PublishedChangesetContent struct {
	Sections  *[]PublishedChangesetSection `json:"sections,omitzero"`
	Skill     *PublishedChangesetSkill     `json:"skill,omitzero"`
	Knowledge *KnowledgeRevisionFields     `json:"knowledge,omitzero"`
}

type PublishedChangesetSection struct {
	Key      string `json:"key"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	Disabled bool   `json:"is_disabled,omitzero"` // Disabled switches off the inherited section with this key.
}

type PublishedChangesetSkill struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Body        string `json:"body"`
}

type KnowledgeRevisionFields struct {
	Title    string                 `json:"title"`
	Audience KnowledgeAudience      `json:"audience"`
	Category KnowledgeKind          `json:"category"`
	TopicID  *string                `json:"topic_id,omitzero"`
	Content  SchemaKnowledgeContent `json:"content"`
}

type KnowledgeAudience string

const (
	KnowledgeAudienceCustomer KnowledgeAudience = "customer"
	KnowledgeAudienceInternal KnowledgeAudience = "internal"
)

// Values returns the valid KnowledgeAudience values.
func (KnowledgeAudience) Values() []string {
	return []string{
		string(KnowledgeAudienceCustomer),
		string(KnowledgeAudienceInternal),
	}
}

// Validate reports whether e is a defined KnowledgeAudience value.
func (e KnowledgeAudience) Validate() error {
	switch e {
	case KnowledgeAudienceCustomer, KnowledgeAudienceInternal:
		return nil
	default:
		return errors.New("invalid KnowledgeAudience: " + string(e))
	}
}

// String returns e as a plain string.
func (e KnowledgeAudience) String() string {
	return string(e)
}

type KnowledgeKind string

const (
	KnowledgeKindAbout          KnowledgeKind = "about"
	KnowledgeKindFaq            KnowledgeKind = "faq"
	KnowledgeKindRefundPolicy   KnowledgeKind = "refund_policy"
	KnowledgeKindPrivacyPolicy  KnowledgeKind = "privacy_policy"
	KnowledgeKindTermsOfService KnowledgeKind = "terms_of_service"
	KnowledgeKindShippingPolicy KnowledgeKind = "shipping_policy"
	KnowledgeKindPaymentMethods KnowledgeKind = "payment_methods"
	KnowledgeKindProductService KnowledgeKind = "product_service"
	KnowledgeKindCustom         KnowledgeKind = "custom"
)

// Values returns the valid KnowledgeKind values.
func (KnowledgeKind) Values() []string {
	return []string{
		string(KnowledgeKindAbout),
		string(KnowledgeKindFaq),
		string(KnowledgeKindRefundPolicy),
		string(KnowledgeKindPrivacyPolicy),
		string(KnowledgeKindTermsOfService),
		string(KnowledgeKindShippingPolicy),
		string(KnowledgeKindPaymentMethods),
		string(KnowledgeKindProductService),
		string(KnowledgeKindCustom),
	}
}

// Validate reports whether e is a defined KnowledgeKind value.
func (e KnowledgeKind) Validate() error {
	switch e {
	case KnowledgeKindAbout, KnowledgeKindFaq, KnowledgeKindRefundPolicy, KnowledgeKindPrivacyPolicy, KnowledgeKindTermsOfService, KnowledgeKindShippingPolicy, KnowledgeKindPaymentMethods, KnowledgeKindProductService, KnowledgeKindCustom:
		return nil
	default:
		return errors.New("invalid KnowledgeKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e KnowledgeKind) String() string {
	return string(e)
}

type SchemaKnowledgeContent struct {
	Type    KnowledgeContentType `json:"type"`
	Article *KnowledgeArticle    `json:"article,omitzero"`
	FAQ     *SchemaKnowledgeFAQ  `json:"faq,omitzero"`
	Link    *KnowledgeLink       `json:"link,omitzero"`
	Example *KnowledgeExample    `json:"example,omitzero"`
}

type KnowledgeContentType string

const (
	KnowledgeContentTypeArticle KnowledgeContentType = "article"
	KnowledgeContentTypeFaq     KnowledgeContentType = "faq"
	KnowledgeContentTypeLink    KnowledgeContentType = "link"
	KnowledgeContentTypeExample KnowledgeContentType = "example"
)

// Values returns the valid KnowledgeContentType values.
func (KnowledgeContentType) Values() []string {
	return []string{
		string(KnowledgeContentTypeArticle),
		string(KnowledgeContentTypeFaq),
		string(KnowledgeContentTypeLink),
		string(KnowledgeContentTypeExample),
	}
}

// Validate reports whether e is a defined KnowledgeContentType value.
func (e KnowledgeContentType) Validate() error {
	switch e {
	case KnowledgeContentTypeArticle, KnowledgeContentTypeFaq, KnowledgeContentTypeLink, KnowledgeContentTypeExample:
		return nil
	default:
		return errors.New("invalid KnowledgeContentType: " + string(e))
	}
}

// String returns e as a plain string.
func (e KnowledgeContentType) String() string {
	return string(e)
}

type KnowledgeArticle struct {
	BodyMarkdown string `json:"body_markdown"`
}

type SchemaKnowledgeFAQ struct {
	IntroMarkdown string             `json:"intro_markdown,omitzero"`
	Items         []KnowledgeFAQItem `json:"items"`
}

type KnowledgeFAQItem struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type KnowledgeLink struct {
	URL       string     `json:"url"`
	Label     string     `json:"label"`
	Purpose   string     `json:"purpose"`
	UsageNote string     `json:"usage_note"`
	NotBefore *time.Time `json:"not_before,omitzero"`
	NotAfter  *time.Time `json:"not_after,omitzero"`
}

type KnowledgeExample struct {
	Situation       string `json:"situation"`
	CustomerMessage string `json:"customer_message"`
	Reply           string `json:"reply"`
	RejectedReply   string `json:"rejected_reply,omitzero"`
	Guidance        string `json:"guidance,omitzero"`
}

type DiscardPublishedChangesetInput struct {
	ID               string `json:"-"`
	ExpectedRevision int    `json:"expected_revision"`
}

type AgentChangesetMutationOutput struct {
	ID       string              `json:"id"`
	Revision int                 `json:"revision"`
	State    AgentChangesetState `json:"state"`
}

type ListPublishedChangesetItemsInput struct {
	ID string `json:"-"`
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
}

type ListPublishedChangesetItemsOutput struct {
	Items ListPagePublishedChangesetItem `json:"items"`
}

// One page of results, selected by page number or cursor.
type ListPagePublishedChangesetItem struct {
	Data     []PublishedChangesetItem `json:"data"`      // Items of this page; never null.
	PageSize int                      `json:"page_size"` // Effective page size after defaults and clamping.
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

type RemovePublishedChangesetItemInput struct {
	ID               string `json:"-"`
	ItemID           string `json:"-"`
	ExpectedRevision int    `json:"-"`
}

type GetPublishedChangesetItemInput struct {
	ID     string `json:"-"`
	ItemID string `json:"-"`
}

type GetPublishedChangesetItemOutput struct {
	Item PublishedChangesetItem `json:"item"`
}

// Information about the policy check, when the caller can review it.
type AgentPolicyConflictDetails struct {
	PolicyCheckID string                 `json:"policy_check_id,omitzero"`
	Severity      AgentPolicySeverity    `json:"severity,omitzero"`
	SubjectKind   AgentPolicySubjectKind `json:"subject_kind,omitzero"`
}

// Severity of a policy finding. A check reports none when it found no issues.
type AgentPolicySeverity string

const (
	AgentPolicySeverityNone   AgentPolicySeverity = "none"
	AgentPolicySeverityLow    AgentPolicySeverity = "low"
	AgentPolicySeverityMedium AgentPolicySeverity = "medium"
	AgentPolicySeverityHigh   AgentPolicySeverity = "high"
)

// Values returns the valid AgentPolicySeverity values.
func (AgentPolicySeverity) Values() []string {
	return []string{
		string(AgentPolicySeverityNone),
		string(AgentPolicySeverityLow),
		string(AgentPolicySeverityMedium),
		string(AgentPolicySeverityHigh),
	}
}

// Validate reports whether e is a defined AgentPolicySeverity value.
func (e AgentPolicySeverity) Validate() error {
	switch e {
	case AgentPolicySeverityNone, AgentPolicySeverityLow, AgentPolicySeverityMedium, AgentPolicySeverityHigh:
		return nil
	default:
		return errors.New("invalid AgentPolicySeverity: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentPolicySeverity) String() string {
	return string(e)
}

// Type of content reviewed by the policy check.
type AgentPolicySubjectKind string

const (
	AgentPolicySubjectKindOrganizationInstructions AgentPolicySubjectKind = "organization_instructions"
	AgentPolicySubjectKindAgentInstructions        AgentPolicySubjectKind = "agent_instructions"
	AgentPolicySubjectKindStaffHandbook            AgentPolicySubjectKind = "staff_handbook"
	AgentPolicySubjectKindSkill                    AgentPolicySubjectKind = "skill"
	AgentPolicySubjectKindKnowledgeDocument        AgentPolicySubjectKind = "knowledge_document"
)

// Values returns the valid AgentPolicySubjectKind values.
func (AgentPolicySubjectKind) Values() []string {
	return []string{
		string(AgentPolicySubjectKindOrganizationInstructions),
		string(AgentPolicySubjectKindAgentInstructions),
		string(AgentPolicySubjectKindStaffHandbook),
		string(AgentPolicySubjectKindSkill),
		string(AgentPolicySubjectKindKnowledgeDocument),
	}
}

// Validate reports whether e is a defined AgentPolicySubjectKind value.
func (e AgentPolicySubjectKind) Validate() error {
	switch e {
	case AgentPolicySubjectKindOrganizationInstructions, AgentPolicySubjectKindAgentInstructions, AgentPolicySubjectKindStaffHandbook, AgentPolicySubjectKindSkill, AgentPolicySubjectKindKnowledgeDocument:
		return nil
	default:
		return errors.New("invalid AgentPolicySubjectKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentPolicySubjectKind) String() string {
	return string(e)
}

type PutPublishedChangesetInstructionInput struct {
	ID               string                    `json:"-"`
	ExpectedRevision int                       `json:"expected_revision"`
	Scope            AgentLayerScope           `json:"scope"`
	AgentKey         string                    `json:"agent_key,omitzero"`
	StaffID          string                    `json:"staff_id,omitzero"`
	Kind             AgentChangesetItemKind    `json:"kind,omitzero"`
	Sections         []AgentInstructionSection `json:"sections"`
}

// Named section of organization-written instructions.
type AgentInstructionSection struct {
	Key   string `json:"key,omitzero"`
	Title string `json:"title,omitzero"`
	Body  string `json:"body,omitzero"`
	// Disabled switches off the section of the same key that this layer
	// inherits (a platform default or a section of a higher layer) for this
	// layer and the layers below it. It carries no text.
	Disabled bool `json:"is_disabled,omitzero"`
}

type AgentChangesetLayerMutationOutput struct {
	ID                                string              `json:"id"`
	Revision                          int                 `json:"revision"`
	State                             AgentChangesetState `json:"state"`
	IsPolicyCheckPendingAtPublication bool                `json:"is_policy_check_pending_at_publication"`
}

type PutPublishedChangesetKnowledgeInput struct {
	ID               string                   `json:"-"`
	ExpectedRevision int                      `json:"expected_revision"`
	Op               AgentChangesetItemOp     `json:"op"`
	EntryID          string                   `json:"entry_id,omitzero"`
	GroupID          string                   `json:"group_id,omitzero"`
	OutletID         string                   `json:"outlet_id,omitzero"`
	Lang             Language                 `json:"lang,omitzero"`
	Fields           *KnowledgeRevisionFields `json:"fields,omitzero"`
}

// The reserved system skill name. The agent key is omitted for
// organization-wide skills.
type AgentSkillNameReservedDetails struct {
	Name     string `json:"name"`
	AgentKey string `json:"agent_key,omitzero"`
}

type PutPublishedChangesetSkillInput struct {
	ID               string                     `json:"-"`
	ExpectedRevision int                        `json:"expected_revision"`
	Scope            AgentLayerScope            `json:"scope,omitzero"`
	AgentKey         string                     `json:"agent_key,omitzero"`
	StaffID          string                     `json:"staff_id,omitzero"`
	Kind             AgentChangesetItemKind     `json:"kind,omitzero"`
	Op               AgentChangesetItemOp       `json:"op"`
	SkillID          string                     `json:"skill_id,omitzero"`
	Name             string                     `json:"name,omitzero"`
	Content          AgentChangesetSkillContent `json:"content,omitzero"`
}

type AgentChangesetSkillContent struct {
	Title       string `json:"title,omitzero"`
	Description string `json:"description,omitzero"`
	Body        string `json:"body,omitzero"`
}

type PreparePublishedChangesetInput struct {
	ID               string `json:"-"`
	ExpectedRevision int    `json:"expected_revision"`
}

type PrepareAgentChangesetOutput struct {
	Jobs []KnowledgePreviewJobState `json:"jobs"`
}

type KnowledgePreviewJobState struct {
	EntryID    string                 `json:"entry_id"`
	RevisionID string                 `json:"revision_id"`
	Status     KnowledgePreviewStatus `json:"status"`
}

type KnowledgePreviewStatus string

const (
	KnowledgePreviewStatusQueued   KnowledgePreviewStatus = "queued"
	KnowledgePreviewStatusIndexing KnowledgePreviewStatus = "indexing"
	KnowledgePreviewStatusReady    KnowledgePreviewStatus = "ready"
	KnowledgePreviewStatusFailed   KnowledgePreviewStatus = "failed"
	KnowledgePreviewStatusRetiring KnowledgePreviewStatus = "retiring"
)

// Values returns the valid KnowledgePreviewStatus values.
func (KnowledgePreviewStatus) Values() []string {
	return []string{
		string(KnowledgePreviewStatusQueued),
		string(KnowledgePreviewStatusIndexing),
		string(KnowledgePreviewStatusReady),
		string(KnowledgePreviewStatusFailed),
		string(KnowledgePreviewStatusRetiring),
	}
}

// Validate reports whether e is a defined KnowledgePreviewStatus value.
func (e KnowledgePreviewStatus) Validate() error {
	switch e {
	case KnowledgePreviewStatusQueued, KnowledgePreviewStatusIndexing, KnowledgePreviewStatusReady, KnowledgePreviewStatusFailed, KnowledgePreviewStatusRetiring:
		return nil
	default:
		return errors.New("invalid KnowledgePreviewStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e KnowledgePreviewStatus) String() string {
	return string(e)
}

// Draft items and configuration affected by the changeset conflict.
type ChangesetTargetConflict struct {
	Items               []ChangesetItemConflict `json:"items"`
	RollbackChangesetID *string                 `json:"rollback_changeset_id,omitzero"`
	RollbackState       AgentChangesetState     `json:"rollback_state,omitzero"`
	RollbackRevision    int                     `json:"rollback_revision,omitzero"`
}

type ChangesetItemConflict struct {
	ItemID string `json:"item_id"`
	Target string `json:"target"`
}

type PublishPublicChangesetInput struct {
	ID               string `json:"-"`
	ExpectedRevision int    `json:"expected_revision"`
}

type ResumePublicChangesetInput struct {
	ID               string `json:"-"`
	ExpectedRevision int    `json:"expected_revision"`
}

type RollbackPublicChangesetInput struct {
	ID string `json:"-"`
}

type RollbackAgentChangesetOutput struct {
	ID        string                  `json:"id"`
	Revision  int                     `json:"revision"`
	State     AgentChangesetState     `json:"state"`
	Conflicts []ChangesetItemConflict `json:"conflicts,omitzero"`
}

type ListAgentExecutionsInput struct {
	RunGroup     string `json:"-"`
	ChangesetID  string `json:"-"`
	SessionID    string `json:"-"`
	FinishReason string `json:"-"`
	AgentKey     string `json:"-"`
	// Kind selects the run population; only a system-tier caller may leave
	// the live population.
	Kind            AgentExecutionKind     `json:"-"`
	Status          AgentExecutionStatus   `json:"-"`
	SourceKind      AgentSessionSourceKind `json:"-"`
	SourceChatID    string                 `json:"-"`
	SourceChannelID string                 `json:"-"`
	SourceStaffID   string                 `json:"-"`
	SourceRef       string                 `json:"-"`
	SubjectKind     string                 `json:"-"`
	CreateAtGTE     *time.Time             `json:"-"` // Creation time bounds. The standard selectors take precedence over the legacy names.
	CreateAtLT      *time.Time             `json:"-"`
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
	// Filter is the client-supplied filter group. Query and form parameters
	// use unpadded base64url-encoded JSON; JSON bodies use an object.
	Filter *Group `json:"-"`
}

// Distinguishes a live run, an evaluation replay, and a simulation.
// A simulation does not deliver output to customers.
type AgentExecutionKind string

const (
	AgentExecutionKindLive       AgentExecutionKind = "live"
	AgentExecutionKindEval       AgentExecutionKind = "eval"
	AgentExecutionKindSimulation AgentExecutionKind = "simulation"
)

// Values returns the valid AgentExecutionKind values.
func (AgentExecutionKind) Values() []string {
	return []string{
		string(AgentExecutionKindLive),
		string(AgentExecutionKindEval),
		string(AgentExecutionKindSimulation),
	}
}

// Validate reports whether e is a defined AgentExecutionKind value.
func (e AgentExecutionKind) Validate() error {
	switch e {
	case AgentExecutionKindLive, AgentExecutionKindEval, AgentExecutionKindSimulation:
		return nil
	default:
		return errors.New("invalid AgentExecutionKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentExecutionKind) String() string {
	return string(e)
}

// Current state of the run. Completed, cancelled, and failed runs
// are terminal.
type AgentExecutionStatus string

const (
	AgentExecutionStatusActive              AgentExecutionStatus = "active"
	AgentExecutionStatusAwaitingApproval    AgentExecutionStatus = "awaiting_approval"
	AgentExecutionStatusNeedsReconciliation AgentExecutionStatus = "needs_reconciliation"
	AgentExecutionStatusCompleted           AgentExecutionStatus = "completed"
	AgentExecutionStatusCancelled           AgentExecutionStatus = "cancelled"
	AgentExecutionStatusFailed              AgentExecutionStatus = "failed"
)

// Values returns the valid AgentExecutionStatus values.
func (AgentExecutionStatus) Values() []string {
	return []string{
		string(AgentExecutionStatusActive),
		string(AgentExecutionStatusAwaitingApproval),
		string(AgentExecutionStatusNeedsReconciliation),
		string(AgentExecutionStatusCompleted),
		string(AgentExecutionStatusCancelled),
		string(AgentExecutionStatusFailed),
	}
}

// Validate reports whether e is a defined AgentExecutionStatus value.
func (e AgentExecutionStatus) Validate() error {
	switch e {
	case AgentExecutionStatusActive, AgentExecutionStatusAwaitingApproval, AgentExecutionStatusNeedsReconciliation, AgentExecutionStatusCompleted, AgentExecutionStatusCancelled, AgentExecutionStatusFailed:
		return nil
	default:
		return errors.New("invalid AgentExecutionStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentExecutionStatus) String() string {
	return string(e)
}

// How the session originated. Legacy indicates an unknown origin
// for an older session.
type AgentSessionSourceKind string

const (
	AgentSessionSourceKindManual        AgentSessionSourceKind = "manual"
	AgentSessionSourceKindMessagingChat AgentSessionSourceKind = "messaging_chat"
	AgentSessionSourceKindStaffTuning   AgentSessionSourceKind = "staff_tuning"
	AgentSessionSourceKindStaffLessons  AgentSessionSourceKind = "staff_lessons"
	AgentSessionSourceKindExternal      AgentSessionSourceKind = "external"
	AgentSessionSourceKindLegacy        AgentSessionSourceKind = "legacy"
)

// Values returns the valid AgentSessionSourceKind values.
func (AgentSessionSourceKind) Values() []string {
	return []string{
		string(AgentSessionSourceKindManual),
		string(AgentSessionSourceKindMessagingChat),
		string(AgentSessionSourceKindStaffTuning),
		string(AgentSessionSourceKindStaffLessons),
		string(AgentSessionSourceKindExternal),
		string(AgentSessionSourceKindLegacy),
	}
}

// Validate reports whether e is a defined AgentSessionSourceKind value.
func (e AgentSessionSourceKind) Validate() error {
	switch e {
	case AgentSessionSourceKindManual, AgentSessionSourceKindMessagingChat, AgentSessionSourceKindStaffTuning, AgentSessionSourceKindStaffLessons, AgentSessionSourceKindExternal, AgentSessionSourceKindLegacy:
		return nil
	default:
		return errors.New("invalid AgentSessionSourceKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentSessionSourceKind) String() string {
	return string(e)
}

type ListAgentExecutionsOutput struct {
	Executions ListPageAgentExecution `json:"executions"`
}

// One page of results, selected by page number or cursor.
type ListPageAgentExecution struct {
	Data     []AgentExecution `json:"data"`      // Items of this page; never null.
	PageSize int              `json:"page_size"` // Effective page size after defaults and clamping.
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

// An agent run. Task information is included for runs associated with a task.
// A task revision of 0 is valid.
type AgentExecution struct {
	Credits        AgentCredits         `json:"credits"`
	PauseReason    string               `json:"pause_reason,omitzero"`
	CancelReason   string               `json:"cancel_reason,omitzero"`
	TaskRevision   *int64               `json:"task_revision,omitzero"`
	TaskID         string               `json:"task_id,omitzero"`
	SessionID      string               `json:"session_id"`
	Attempt        *int                 `json:"attempt,omitzero"`
	ID             string               `json:"id"`
	CreateAt       time.Time            `json:"create_at"`
	UpdateAt       time.Time            `json:"update_at"`
	OrganizationID string               `json:"organization_id"`
	OutletID       string               `json:"outlet_id,omitzero"`
	AgentKey       string               `json:"agent_key"`
	AgentVersion   string               `json:"agent_version"`
	DefinitionHash string               `json:"definition_hash"` // Fingerprint of the agent definition used for this run.
	Kind           AgentExecutionKind   `json:"kind"`
	Profile        AgentProfile         `json:"profile"`
	Trigger        AgentTrigger         `json:"trigger"`
	BindingID      string               `json:"binding_id,omitzero"`
	Status         AgentExecutionStatus `json:"status"`
	// Control is the operator pause switch. It gates only an open run (see
	// status); a closed run keeps its last value, which says nothing about
	// whether it is running.
	Control       AgentExecutionControl `json:"control"`
	ControlReason string                `json:"control_reason,omitzero"`
	FinishReason  string                `json:"finish_reason,omitzero"`
	Revision      int64                 `json:"revision"`
	Source        AgentActivitySource   `json:"source"`
	Subject       AgentExecutionSubject `json:"subject"`
	Authority     *AgentAuthority       `json:"authority,omitzero"` // Business resource references bound at run admission.
	Context       *ExecutionContextDoc  `json:"context,omitzero"`
	InitiatedBy   AgentInitiator        `json:"initiated_by"`
	TurnCount     int                   `json:"turn_count"`
	LoadedTools   []string              `json:"loaded_tools"`
	Usage         AgentUsage            `json:"usage"`
	LastTurnAt    time.Time             `json:"last_turn_at,omitzero"` // Time the most recent turn was admitted in UTC.
	ClosedAt      time.Time             `json:"closed_at,omitzero"`
	LastTurn      *AgentTurn            `json:"last_turn,omitzero"`
	Agent         AgentBrief            `json:"agent"`
	Binding       *AgentBindingBrief    `json:"binding,omitzero"`
}

type AgentCredits struct {
	Amount    string              `json:"amount"`
	Status    CreditStatus        `json:"status"`
	Coverage  CreditCoverage      `json:"coverage"`
	Uncovered []InferenceCategory `json:"uncovered"`
}

type CreditStatus string

const (
	CreditStatusSettled    CreditStatus = "settled"
	CreditStatusPending    CreditStatus = "pending"
	CreditStatusEstimated  CreditStatus = "estimated"
	CreditStatusNotCharged CreditStatus = "not_charged"
)

// Values returns the valid CreditStatus values.
func (CreditStatus) Values() []string {
	return []string{
		string(CreditStatusSettled),
		string(CreditStatusPending),
		string(CreditStatusEstimated),
		string(CreditStatusNotCharged),
	}
}

type CreditCoverage string

const (
	CreditCoverageComplete CreditCoverage = "complete"
	CreditCoveragePartial  CreditCoverage = "partial"
)

// Values returns the valid CreditCoverage values.
func (CreditCoverage) Values() []string {
	return []string{
		string(CreditCoverageComplete),
		string(CreditCoveragePartial),
	}
}

type InferenceCategory string

const (
	InferenceCategoryModel           InferenceCategory = "model"
	InferenceCategoryGuardrail       InferenceCategory = "guardrail"
	InferenceCategoryAux             InferenceCategory = "aux"
	InferenceCategoryMedia           InferenceCategory = "media"
	InferenceCategoryKnowledgeSearch InferenceCategory = "knowledge_search"
	InferenceCategoryAudioVerify     InferenceCategory = "audio_verify"
	InferenceCategoryTranscription   InferenceCategory = "transcription"
)

// Values returns the valid InferenceCategory values.
func (InferenceCategory) Values() []string {
	return []string{
		string(InferenceCategoryModel),
		string(InferenceCategoryGuardrail),
		string(InferenceCategoryAux),
		string(InferenceCategoryMedia),
		string(InferenceCategoryKnowledgeSearch),
		string(InferenceCategoryAudioVerify),
		string(InferenceCategoryTranscription),
	}
}

// Whether an operator has allowed the run to continue or paused it.
type AgentExecutionControl string

const (
	AgentExecutionControlRunning AgentExecutionControl = "running"
	AgentExecutionControlPaused  AgentExecutionControl = "paused"
)

// Values returns the valid AgentExecutionControl values.
func (AgentExecutionControl) Values() []string {
	return []string{
		string(AgentExecutionControlRunning),
		string(AgentExecutionControlPaused),
	}
}

// Validate reports whether e is a defined AgentExecutionControl value.
func (e AgentExecutionControl) Validate() error {
	switch e {
	case AgentExecutionControlRunning, AgentExecutionControlPaused:
		return nil
	default:
		return errors.New("invalid AgentExecutionControl: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentExecutionControl) String() string {
	return string(e)
}

// Source of the agent session, such as a chat.
type AgentActivitySource struct {
	Kind      AgentSessionSourceKind `json:"kind"`
	ChatID    string                 `json:"chat_id,omitzero"`
	ChannelID string                 `json:"channel_id,omitzero"`
	StaffID   string                 `json:"staff_id,omitzero"`
	Ref       string                 `json:"ref,omitzero"`
}

type AgentExecutionSubject struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
}

type AgentAuthority struct {
	ChatID    string `json:"chat_id,omitzero"`
	ChannelID string `json:"channel_id,omitzero"`
	ContactID string `json:"contact_id,omitzero"`
	Channel   string `json:"channel,omitzero"`
	Locale    string `json:"locale,omitzero"`
}

type ExecutionContextDoc struct {
	Channel          string `json:"channel,omitzero"`
	Locale           string `json:"locale,omitzero"`
	OrganizationName string `json:"organization_name,omitzero"` // Display names can be empty when unavailable.
	OrganizationCode string `json:"organization_code,omitzero"`
	OutletName       string `json:"outlet_name,omitzero"`
	// Time zone used for the run. The outlet’s time zone takes precedence
	// over the organization and platform defaults.
	OrganizationTimezone string `json:"organization_timezone,omitzero"`
}

type AgentInitiator struct {
	Kind AgentInitiatorKind `json:"kind"`
}

// Who or what started the run.
type AgentInitiatorKind string

const (
	AgentInitiatorKindUser    AgentInitiatorKind = "user"
	AgentInitiatorKindSystem  AgentInitiatorKind = "system"
	AgentInitiatorKindTrigger AgentInitiatorKind = "trigger"
)

// Values returns the valid AgentInitiatorKind values.
func (AgentInitiatorKind) Values() []string {
	return []string{
		string(AgentInitiatorKindUser),
		string(AgentInitiatorKindSystem),
		string(AgentInitiatorKindTrigger),
	}
}

// Validate reports whether e is a defined AgentInitiatorKind value.
func (e AgentInitiatorKind) Validate() error {
	switch e {
	case AgentInitiatorKindUser, AgentInitiatorKindSystem, AgentInitiatorKindTrigger:
		return nil
	default:
		return errors.New("invalid AgentInitiatorKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentInitiatorKind) String() string {
	return string(e)
}

// Token and tool call totals for a turn or run.
type AgentUsage struct {
	InputTokens      int `json:"input_tokens"`
	OutputTokens     int `json:"output_tokens"`
	ReasoningTokens  int `json:"reasoning_tokens"`
	CacheReadTokens  int `json:"cache_read_tokens"`
	CacheWriteTokens int `json:"cache_write_tokens,omitzero"`
	ToolCalls        int `json:"tool_calls"`
	ModelCalls       int `json:"model_calls"`
	GuardrailCalls   int `json:"guardrail_calls,omitzero"`
}

type AgentTurn struct {
	Credits                     AgentCredits             `json:"credits"`
	ID                          string                   `json:"id"`
	OrganizationID              string                   `json:"organization_id"`
	ExecutionID                 string                   `json:"execution_id"`
	Seq                         int                      `json:"seq"`
	Status                      AgentTurnStatus          `json:"status"`
	TriggerKind                 AgentTrigger             `json:"trigger_kind"`
	InputKind                   AgentInputKind           `json:"input_kind"`
	IdempotencyKey              string                   `json:"idempotency_key,omitzero"`       // Caller-provided retry key for the turn.
	SourceMessages              []AgentTurnSourceMessage `json:"source_messages"`                // Message revisions that contributed to this turn.
	SupersededByTurnID          string                   `json:"superseded_by_turn_id,omitzero"` // Identifier of the superseded by turn.
	PublishedSupersedeRequested bool                     `json:"is_supersede_requested"`         // Whether replacement by a newer turn was requested.
	WriteStartedAt              time.Time                `json:"write_started_at,omitzero"`      // UTC time of the turn’s first data-changing action.
	// Input is the turn's part input; for a chat turn, the part view of
	// Chat's current envelopes.
	Input               *AgentTurnInput           `json:"input,omitzero"`
	SpeakerPresentation *AgentSpeakerPresentation `json:"speaker_presentation,omitzero"` // Speaker name and locale captured at admission.
	Output              *TurnOutput               `json:"output,omitzero"`
	Handoff             *AgentHandoff             `json:"handoff,omitzero"` // Handoff is the typed handoff of a handoff output, visible with turn content.
	FinishReason        string                    `json:"finish_reason,omitzero"`
	Attempts            int                       `json:"attempts"`
	Recoveries          int                       `json:"recoveries"` // Number of times processing resumed after an unexpected interruption.
	StepCount           int                       `json:"step_count"`
	DefinitionHash      string                    `json:"definition_hash"`
	CreateAt            time.Time                 `json:"create_at"`
	StartedAt           time.Time                 `json:"started_at,omitzero"`
	FinishedAt          time.Time                 `json:"finished_at,omitzero"`
	LatencyMS           int64                     `json:"latency_ms,omitzero"`
	Usage               AgentUsage                `json:"usage"`
	// Execution is populated on the turn detail; a nested list already sits under
	// its run.
	Execution            *AgentExecutionBrief      `json:"execution,omitzero"`
	InstructionRevisions []TurnInstructionRevision `json:"instruction_revisions,omitzero"` // Instruction revisions used for the turn.
	SkillRevisions       []TurnSkillRevision       `json:"skill_revisions,omitzero"`       // Organization skill revisions used for the turn.
	SystemSkillNames     []string                  `json:"system_skill_names,omitzero"`    // System skills available for the turn.
}

// Current state of the turn. Use it to distinguish queued work,
// work in progress, work that needs attention, and finished work.
type AgentTurnStatus string

const (
	AgentTurnStatusWaitingOperation    AgentTurnStatus = "waiting_operation"
	AgentTurnStatusQueued              AgentTurnStatus = "queued"
	AgentTurnStatusRunning             AgentTurnStatus = "running"
	AgentTurnStatusSuspended           AgentTurnStatus = "suspended"
	AgentTurnStatusAwaitingApproval    AgentTurnStatus = "awaiting_approval"
	AgentTurnStatusNeedsReconciliation AgentTurnStatus = "needs_reconciliation"
	AgentTurnStatusCompleted           AgentTurnStatus = "completed"
	AgentTurnStatusBlocked             AgentTurnStatus = "blocked"
	AgentTurnStatusHandoff             AgentTurnStatus = "handoff"
	AgentTurnStatusFailed              AgentTurnStatus = "failed"
	AgentTurnStatusCancelled           AgentTurnStatus = "cancelled"
	AgentTurnStatusSuperseded          AgentTurnStatus = "superseded"
)

// Values returns the valid AgentTurnStatus values.
func (AgentTurnStatus) Values() []string {
	return []string{
		string(AgentTurnStatusWaitingOperation),
		string(AgentTurnStatusQueued),
		string(AgentTurnStatusRunning),
		string(AgentTurnStatusSuspended),
		string(AgentTurnStatusAwaitingApproval),
		string(AgentTurnStatusNeedsReconciliation),
		string(AgentTurnStatusCompleted),
		string(AgentTurnStatusBlocked),
		string(AgentTurnStatusHandoff),
		string(AgentTurnStatusFailed),
		string(AgentTurnStatusCancelled),
		string(AgentTurnStatusSuperseded),
	}
}

// Validate reports whether e is a defined AgentTurnStatus value.
func (e AgentTurnStatus) Validate() error {
	switch e {
	case AgentTurnStatusWaitingOperation, AgentTurnStatusQueued, AgentTurnStatusRunning, AgentTurnStatusSuspended, AgentTurnStatusAwaitingApproval, AgentTurnStatusNeedsReconciliation, AgentTurnStatusCompleted, AgentTurnStatusBlocked, AgentTurnStatusHandoff, AgentTurnStatusFailed, AgentTurnStatusCancelled, AgentTurnStatusSuperseded:
		return nil
	default:
		return errors.New("invalid AgentTurnStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentTurnStatus) String() string {
	return string(e)
}

// What started the turn: a message, schedule, event, or API request.
type AgentInputKind string

const (
	AgentInputKindMessage  AgentInputKind = "message"
	AgentInputKindSchedule AgentInputKind = "schedule"
	AgentInputKindEvent    AgentInputKind = "event"
	AgentInputKindAPI      AgentInputKind = "api"
)

// Values returns the valid AgentInputKind values.
func (AgentInputKind) Values() []string {
	return []string{
		string(AgentInputKindMessage),
		string(AgentInputKindSchedule),
		string(AgentInputKindEvent),
		string(AgentInputKindAPI),
	}
}

// Validate reports whether e is a defined AgentInputKind value.
func (e AgentInputKind) Validate() error {
	switch e {
	case AgentInputKindMessage, AgentInputKindSchedule, AgentInputKindEvent, AgentInputKindAPI:
		return nil
	default:
		return errors.New("invalid AgentInputKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentInputKind) String() string {
	return string(e)
}

// Message that contributed to the turn and the specific revision used.
// The message ID stays the same across revisions.
type AgentTurnSourceMessage struct {
	MessageID        string `json:"message_id,omitzero"`
	MessageContentID string `json:"message_content_id"`
}

type AgentTurnInput struct {
	Kind  AgentInputKind  `json:"kind"`
	Parts []AgentTurnPart `json:"parts"`
}

type AgentTurnPart struct {
	Type             string            `json:"type"`
	Text             string            `json:"text,omitzero"`
	PublicFileID     string            `json:"storage_file_id,omitzero"`
	MimeType         string            `json:"mime_type,omitzero"`
	Name             string            `json:"name,omitzero"`
	Unresolved       InputMediaFailure `json:"unresolved,omitzero"` // Failure category for a media part that could not be resolved.
	MessageContentID string            `json:"message_content_id,omitzero"`
	DataJSON         string            `json:"data_json,omitzero"`
}

// Reason an input attachment could not be read.
type InputMediaFailure string

const (
	InputMediaFailureNotReady           InputMediaFailure = "not_ready"
	InputMediaFailureUnusable           InputMediaFailure = "unusable"
	InputMediaFailureDependency         InputMediaFailure = "dependency"
	InputMediaFailureUnknown            InputMediaFailure = "unknown"
	InputMediaFailureBudgetExhausted    InputMediaFailure = "budget_exhausted"
	InputMediaFailureUnsupported        InputMediaFailure = "unsupported"
	InputMediaFailureTooManyAttachments InputMediaFailure = "too_many_attachments"
)

// Values returns the valid InputMediaFailure values.
func (InputMediaFailure) Values() []string {
	return []string{
		string(InputMediaFailureNotReady),
		string(InputMediaFailureUnusable),
		string(InputMediaFailureDependency),
		string(InputMediaFailureUnknown),
		string(InputMediaFailureBudgetExhausted),
		string(InputMediaFailureUnsupported),
		string(InputMediaFailureTooManyAttachments),
	}
}

// Validate reports whether e is a defined InputMediaFailure value.
func (e InputMediaFailure) Validate() error {
	switch e {
	case InputMediaFailureNotReady, InputMediaFailureUnusable, InputMediaFailureDependency, InputMediaFailureUnknown, InputMediaFailureBudgetExhausted, InputMediaFailureUnsupported, InputMediaFailureTooManyAttachments:
		return nil
	default:
		return errors.New("invalid InputMediaFailure: " + string(e))
	}
}

// String returns e as a plain string.
func (e InputMediaFailure) String() string {
	return string(e)
}

type AgentSpeakerPresentation struct {
	Name   string `json:"name,omitzero"`
	Title  string `json:"title,omitzero"`
	Locale string `json:"locale,omitzero"`
}

// Messages produced by the turn, in order. The list is empty when the
// turn sends no message.
type TurnOutput struct {
	OutputID           string                   `json:"output_id,omitzero"`
	PublishedCreatedAt time.Time                `json:"create_at,omitzero"`
	Kind               string                   `json:"kind,omitzero"`
	Reason             string                   `json:"reason,omitzero"`
	Messages           []AgentTurnOutputMessage `json:"messages"`
	FinishReason       string                   `json:"finish_reason,omitzero"`
	Handoff            *HandoffDetails          `json:"handoff,omitzero"` // Handoff is set on every handoff output, and only there.
}

type AgentTurnOutputMessage struct {
	MessageID string                `json:"message_id,omitzero"`
	Parts     []AgentTurnOutputPart `json:"parts"`
}

type AgentTurnOutputPart struct {
	Type             string            `json:"type"`
	Text             string            `json:"text,omitzero"`
	PublicFileID     string            `json:"storage_file_id,omitzero"`
	MimeType         string            `json:"mime_type,omitzero"`
	Name             string            `json:"name,omitzero"`
	Unresolved       InputMediaFailure `json:"unresolved,omitzero"` // Failure category for a media part that could not be resolved.
	MessageContentID string            `json:"message_content_id,omitzero"`
	DataJSON         string            `json:"data_json,omitzero"`
}

// Details of a handoff to staff, including its cause and any associated
// safety check.
type HandoffDetails struct {
	Cause     HandoffCause      `json:"cause"`
	Reason    string            `json:"reason,omitzero"`
	Guardrail *HandoffGuardrail `json:"guardrail,omitzero"`
	// Set exactly when the output carries a holding line
	// for the customer, its one text part. Without it a handoff's parts are
	// never customer text.
	HoldingSource HoldingSource `json:"holding_source,omitzero"`
}

// Why the conversation was handed to staff.
type HandoffCause string

const (
	HandoffCauseAgentRequested   HandoffCause = "agent_requested"
	HandoffCauseGuardrailInput   HandoffCause = "guardrail_input"
	HandoffCauseGuardrailOutput  HandoffCause = "guardrail_output"
	HandoffCauseGuardrailHistory HandoffCause = "guardrail_history"
	HandoffCauseGuardrailScope   HandoffCause = "guardrail_scope"
	HandoffCauseLimitExceeded    HandoffCause = "limit_exceeded"
	HandoffCauseRuntimeError     HandoffCause = "runtime_error"
)

// Values returns the valid HandoffCause values.
func (HandoffCause) Values() []string {
	return []string{
		string(HandoffCauseAgentRequested),
		string(HandoffCauseGuardrailInput),
		string(HandoffCauseGuardrailOutput),
		string(HandoffCauseGuardrailHistory),
		string(HandoffCauseGuardrailScope),
		string(HandoffCauseLimitExceeded),
		string(HandoffCauseRuntimeError),
	}
}

// Validate reports whether e is a defined HandoffCause value.
func (e HandoffCause) Validate() error {
	switch e {
	case HandoffCauseAgentRequested, HandoffCauseGuardrailInput, HandoffCauseGuardrailOutput, HandoffCauseGuardrailHistory, HandoffCauseGuardrailScope, HandoffCauseLimitExceeded, HandoffCauseRuntimeError:
		return nil
	default:
		return errors.New("invalid HandoffCause: " + string(e))
	}
}

// String returns e as a plain string.
func (e HandoffCause) String() string {
	return string(e)
}

// Safety check and reason codes associated with a handoff.
type HandoffGuardrail struct {
	Surface GuardrailSurface `json:"surface"`
	Check   string           `json:"check"`
	Codes   []string         `json:"codes"`
}

// Which part of the interaction a safety check evaluated.
type GuardrailSurface string

const (
	GuardrailSurfaceInput   GuardrailSurface = "input"
	GuardrailSurfaceHistory GuardrailSurface = "history"
	GuardrailSurfaceOutput  GuardrailSurface = "output"
)

// Values returns the valid GuardrailSurface values.
func (GuardrailSurface) Values() []string {
	return []string{
		string(GuardrailSurfaceInput),
		string(GuardrailSurfaceHistory),
		string(GuardrailSurfaceOutput),
	}
}

// String returns e as a plain string.
func (e GuardrailSurface) String() string {
	return string(e)
}

// Source of the message sent to the customer while waiting for staff.
type HoldingSource string

const (
	HoldingSourceTemplate HoldingSource = "template"
)

// Values returns the valid HoldingSource values.
func (HoldingSource) Values() []string {
	return []string{
		string(HoldingSourceTemplate),
	}
}

// Validate reports whether e is a defined HoldingSource value.
func (e HoldingSource) Validate() error {
	switch e {
	case HoldingSourceTemplate:
		return nil
	default:
		return errors.New("invalid HoldingSource: " + string(e))
	}
}

// String returns e as a plain string.
func (e HoldingSource) String() string {
	return string(e)
}

// Reason a conversation was handed to staff and any associated safety
// check. The reason text may be limited by the caller’s access.
type AgentHandoff struct {
	Cause        HandoffCause      `json:"cause"`
	Reason       string            `json:"reason,omitzero"`
	Guardrail    *HandoffGuardrail `json:"guardrail,omitzero"`
	FinishReason string            `json:"finish_reason"`
	// Marks the output's one text part as the holding line
	// the customer was sent.
	HoldingSource HoldingSource `json:"holding_source,omitzero"`
}

// Summary of an agent run. The subject label may be limited by
// the caller’s content access.
type AgentExecutionBrief struct {
	OutletID     string               `json:"outlet_id,omitzero"`
	ID           string               `json:"id"`
	AgentKey     string               `json:"agent_key,omitzero"`
	AgentVersion string               `json:"agent_version,omitzero"` // Version of the agent definition used by the run.
	Status       AgentExecutionStatus `json:"status,omitzero"`
	SubjectLabel string               `json:"subject_label,omitzero"`
}

type TurnInstructionRevision struct {
	Scope         AgentLayerScope `json:"scope"`
	InstructionID string          `json:"instruction_id"`
	Number        int             `json:"number"`
	ContentHash   string          `json:"content_hash"`
}

type TurnSkillRevision struct {
	Name   string `json:"name"`
	Number int    `json:"number"`
}

type AgentBindingBrief struct {
	ID               string       `json:"id"`
	AgentKey         string       `json:"agent_key,omitzero"`
	Trigger          AgentTrigger `json:"trigger,omitzero"`
	PublishedEnabled bool         `json:"is_enabled"`
}

type FetchAgentExecutionInput struct {
	ID      string `json:"-"`
	Include string `json:"-"` // last_turn
}

type AgentExecutionOutput struct {
	Execution AgentExecution `json:"execution"`
}

type FetchAgentStepInput struct {
	ID      string `json:"-"`
	StepID  string `json:"-"`
	Include string `json:"-"` // Include accepts the legacy payloads selector. Content access controls display.
}

type AgentStepOutput struct {
	Step AgentStep `json:"step"`
}

type AgentStep struct {
	Credits        AgentCredits    `json:"credits"`
	StaffID        string          `json:"staff_id,omitzero"` // Identifier of the AI staff member assigned to this turn, if any.
	Staff          *AiStaffBrief   `json:"staff,omitzero"`
	ID             string          `json:"id"`
	OrganizationID string          `json:"organization_id"`
	TurnID         string          `json:"turn_id"`
	ExecutionID    string          `json:"execution_id"`
	Seq            int             `json:"seq"`
	Kind           AgentStepKind   `json:"kind"`
	Name           string          `json:"name"`
	Status         AgentStepStatus `json:"status"`
	SideEffect     AgentSideEffect `json:"side_effect"`
	Intent         string          `json:"intent,omitzero"` // Redacted explanation of why the tool was called.
	// Whether the call stated the intent it was asked for
	// (metadata); absent on a step recorded before it existed.
	IntentState          IntentState           `json:"intent_state,omitzero"`
	IntentHash           string                `json:"intent_hash,omitzero"`
	ParentStepID         string                `json:"parent_step_id,omitzero"`
	RevisionObserved     int64                 `json:"revision_observed,omitzero"` // Run revision observed when the step was admitted.
	ModelCall            *AgentStepModelCall   `json:"model_call,omitzero"`
	Guardrail            *AgentStepGuardrail   `json:"guardrail,omitzero"`
	Approval             *AgentStepApproval    `json:"approval,omitzero"`
	Resolution           *AgentStepResolution  `json:"resolution,omitzero"`
	KnowledgeSearchTrace *KnowledgeSearchTrace `json:"knowledge_search_trace,omitzero"` // KnowledgeSearchTrace carries effective parameters, content-tier hits, and system diagnostics.
	PublishedSimulated   bool                  `json:"is_simulated,omitzero"`           // Whether the result came from a simulated tool call.
	Usage                *AgentUsage           `json:"usage,omitzero"`
	ErrorCode            string                `json:"error_code,omitzero"` // Failure category from a fixed set of codes. Free-form error text is visible only to system operators.
	LatencyMS            int64                 `json:"latency_ms,omitzero"`
	CreateAt             time.Time             `json:"create_at"`
	StartedAt            time.Time             `json:"started_at,omitzero"`
	FinishedAt           time.Time             `json:"finished_at,omitzero"`
	Display              *AgentStepDisplay     `json:"display,omitzero"`
	PublishedTruncated   bool                  `json:"is_truncated,omitzero"` // Whether some content was withheld to fit the response budget.
	Turn                 *AgentTurnBrief       `json:"turn,omitzero"`
	// Execution is populated on the step detail; a nested list already sits under
	// its run.
	Execution *AgentExecutionBrief `json:"execution,omitzero"`
}

type AiStaffBrief struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

// Type of activity recorded for the step, such as a model call,
// tool call, safety check, or handoff.
type AgentStepKind string

const (
	AgentStepKindModelCall AgentStepKind = "model_call"
	AgentStepKindModelAux  AgentStepKind = "model_aux"
	AgentStepKindToolCall  AgentStepKind = "tool_call"
	AgentStepKindToolLoad  AgentStepKind = "tool_load"
	AgentStepKindGuardrail AgentStepKind = "guardrail"
	AgentStepKindSkillLoad AgentStepKind = "skill_load"
	AgentStepKindHandoff   AgentStepKind = "handoff"
	AgentStepKindDispatch  AgentStepKind = "dispatch"
	AgentStepKindNote      AgentStepKind = "note"
)

// Values returns the valid AgentStepKind values.
func (AgentStepKind) Values() []string {
	return []string{
		string(AgentStepKindModelCall),
		string(AgentStepKindModelAux),
		string(AgentStepKindToolCall),
		string(AgentStepKindToolLoad),
		string(AgentStepKindGuardrail),
		string(AgentStepKindSkillLoad),
		string(AgentStepKindHandoff),
		string(AgentStepKindDispatch),
		string(AgentStepKindNote),
	}
}

// Validate reports whether e is a defined AgentStepKind value.
func (e AgentStepKind) Validate() error {
	switch e {
	case AgentStepKindModelCall, AgentStepKindModelAux, AgentStepKindToolCall, AgentStepKindToolLoad, AgentStepKindGuardrail, AgentStepKindSkillLoad, AgentStepKindHandoff, AgentStepKindDispatch, AgentStepKindNote:
		return nil
	default:
		return errors.New("invalid AgentStepKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentStepKind) String() string {
	return string(e)
}

// Current state of the step, including whether it needs approval
// or its outcome is still unknown.
type AgentStepStatus string

const (
	AgentStepStatusWaitingOperation AgentStepStatus = "waiting_operation"
	AgentStepStatusIntended         AgentStepStatus = "intended"
	AgentStepStatusRunning          AgentStepStatus = "running"
	AgentStepStatusAwaitingApproval AgentStepStatus = "awaiting_approval"
	AgentStepStatusApproved         AgentStepStatus = "approved"
	AgentStepStatusRejected         AgentStepStatus = "rejected"
	AgentStepStatusStale            AgentStepStatus = "stale"
	AgentStepStatusDispatching      AgentStepStatus = "dispatching"
	AgentStepStatusCompleted        AgentStepStatus = "completed"
	AgentStepStatusFailed           AgentStepStatus = "failed"
	AgentStepStatusOutcomeUnknown   AgentStepStatus = "outcome_unknown"
	AgentStepStatusResolved         AgentStepStatus = "resolved"
)

// Values returns the valid AgentStepStatus values.
func (AgentStepStatus) Values() []string {
	return []string{
		string(AgentStepStatusWaitingOperation),
		string(AgentStepStatusIntended),
		string(AgentStepStatusRunning),
		string(AgentStepStatusAwaitingApproval),
		string(AgentStepStatusApproved),
		string(AgentStepStatusRejected),
		string(AgentStepStatusStale),
		string(AgentStepStatusDispatching),
		string(AgentStepStatusCompleted),
		string(AgentStepStatusFailed),
		string(AgentStepStatusOutcomeUnknown),
		string(AgentStepStatusResolved),
	}
}

// Validate reports whether e is a defined AgentStepStatus value.
func (e AgentStepStatus) Validate() error {
	switch e {
	case AgentStepStatusWaitingOperation, AgentStepStatusIntended, AgentStepStatusRunning, AgentStepStatusAwaitingApproval, AgentStepStatusApproved, AgentStepStatusRejected, AgentStepStatusStale, AgentStepStatusDispatching, AgentStepStatusCompleted, AgentStepStatusFailed, AgentStepStatusOutcomeUnknown, AgentStepStatusResolved:
		return nil
	default:
		return errors.New("invalid AgentStepStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentStepStatus) String() string {
	return string(e)
}

// Whether the tool call reads data, writes data, or has neither effect.
type AgentSideEffect string

const (
	AgentSideEffectNone  AgentSideEffect = "none"
	AgentSideEffectRead  AgentSideEffect = "read"
	AgentSideEffectWrite AgentSideEffect = "write"
)

// Values returns the valid AgentSideEffect values.
func (AgentSideEffect) Values() []string {
	return []string{
		string(AgentSideEffectNone),
		string(AgentSideEffectRead),
		string(AgentSideEffectWrite),
	}
}

// Validate reports whether e is a defined AgentSideEffect value.
func (e AgentSideEffect) Validate() error {
	switch e {
	case AgentSideEffectNone, AgentSideEffectRead, AgentSideEffectWrite:
		return nil
	default:
		return errors.New("invalid AgentSideEffect: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentSideEffect) String() string {
	return string(e)
}

// Whether the tool call included a requested explanation of its intent.
type IntentState string

const (
	IntentStateProvided    IntentState = "provided"
	IntentStateMissing     IntentState = "missing"
	IntentStateNotRequired IntentState = "not_required"
)

// Values returns the valid IntentState values.
func (IntentState) Values() []string {
	return []string{
		string(IntentStateProvided),
		string(IntentStateMissing),
		string(IntentStateNotRequired),
	}
}

// Validate reports whether e is a defined IntentState value.
func (e IntentState) Validate() error {
	switch e {
	case IntentStateProvided, IntentStateMissing, IntentStateNotRequired:
		return nil
	default:
		return errors.New("invalid IntentState: " + string(e))
	}
}

// String returns e as a plain string.
func (e IntentState) String() string {
	return string(e)
}

// Summary of a model request.
type AgentStepModelCall struct {
	RequestID    string    `json:"request_id,omitzero"`
	Attempts     int       `json:"attempts"` // Number of attempts or the recorded guardrail attempts in order.
	SentAt       time.Time `json:"sent_at,omitzero"`
	FinishReason string    `json:"finish_reason,omitzero"`
	Tools        []string  `json:"tools"` // Names of the offered tools, visible only to system operators.
}

type AgentStepGuardrail struct {
	Stage      string                  `json:"stage"`
	Checker    string                  `json:"checker"`
	Verdict    string                  `json:"verdict"`
	ReasonCode string                  `json:"reason_code,omitzero"`
	Categories []string                `json:"categories,omitzero"` // Guardrail categories reported by the checker.
	Attempts   []AgentGuardrailAttempt `json:"attempts,omitzero"`   // Number of attempts or the recorded guardrail attempts in order.
}

type AgentGuardrailAttempt struct {
	Method    AgentGuardrailAttemptMethod `json:"method"`
	RequestID string                      `json:"request_id,omitzero"`
	Status    AgentGuardrailAttemptStatus `json:"status"`
	LatencyMS int                         `json:"latency_ms"`
	Usage     *AgentUsage                 `json:"usage,omitzero"`
}

type AgentGuardrailAttemptMethod string

const (
	AgentGuardrailAttemptMethodEvaluation AgentGuardrailAttemptMethod = "evaluation"
	AgentGuardrailAttemptMethodAssistant  AgentGuardrailAttemptMethod = "assistant"
)

// Values returns the valid AgentGuardrailAttemptMethod values.
func (AgentGuardrailAttemptMethod) Values() []string {
	return []string{
		string(AgentGuardrailAttemptMethodEvaluation),
		string(AgentGuardrailAttemptMethodAssistant),
	}
}

// Validate reports whether e is a defined AgentGuardrailAttemptMethod value.
func (e AgentGuardrailAttemptMethod) Validate() error {
	switch e {
	case AgentGuardrailAttemptMethodEvaluation, AgentGuardrailAttemptMethodAssistant:
		return nil
	default:
		return errors.New("invalid AgentGuardrailAttemptMethod: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentGuardrailAttemptMethod) String() string {
	return string(e)
}

type AgentGuardrailAttemptStatus string

const (
	AgentGuardrailAttemptStatusAllow           AgentGuardrailAttemptStatus = "allow"
	AgentGuardrailAttemptStatusBlock           AgentGuardrailAttemptStatus = "block"
	AgentGuardrailAttemptStatusUncertain       AgentGuardrailAttemptStatus = "uncertain"
	AgentGuardrailAttemptStatusInvalidResponse AgentGuardrailAttemptStatus = "invalid_response"
	AgentGuardrailAttemptStatusUnavailable     AgentGuardrailAttemptStatus = "unavailable"
	AgentGuardrailAttemptStatusTimeout         AgentGuardrailAttemptStatus = "timeout"
	AgentGuardrailAttemptStatusCanceled        AgentGuardrailAttemptStatus = "canceled"
	AgentGuardrailAttemptStatusRefused         AgentGuardrailAttemptStatus = "refused"
	AgentGuardrailAttemptStatusUnsupported     AgentGuardrailAttemptStatus = "unsupported"
)

// Values returns the valid AgentGuardrailAttemptStatus values.
func (AgentGuardrailAttemptStatus) Values() []string {
	return []string{
		string(AgentGuardrailAttemptStatusAllow),
		string(AgentGuardrailAttemptStatusBlock),
		string(AgentGuardrailAttemptStatusUncertain),
		string(AgentGuardrailAttemptStatusInvalidResponse),
		string(AgentGuardrailAttemptStatusUnavailable),
		string(AgentGuardrailAttemptStatusTimeout),
		string(AgentGuardrailAttemptStatusCanceled),
		string(AgentGuardrailAttemptStatusRefused),
		string(AgentGuardrailAttemptStatusUnsupported),
	}
}

// Validate reports whether e is a defined AgentGuardrailAttemptStatus value.
func (e AgentGuardrailAttemptStatus) Validate() error {
	switch e {
	case AgentGuardrailAttemptStatusAllow, AgentGuardrailAttemptStatusBlock, AgentGuardrailAttemptStatusUncertain, AgentGuardrailAttemptStatusInvalidResponse, AgentGuardrailAttemptStatusUnavailable, AgentGuardrailAttemptStatusTimeout, AgentGuardrailAttemptStatusCanceled, AgentGuardrailAttemptStatusRefused, AgentGuardrailAttemptStatusUnsupported:
		return nil
	default:
		return errors.New("invalid AgentGuardrailAttemptStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentGuardrailAttemptStatus) String() string {
	return string(e)
}

type AgentStepApproval struct {
	ExpiresAt       time.Time        `json:"expires_at,omitzero"`
	DecidedByUserID string           `json:"decided_by_user_id,omitzero"`
	DecidedAt       time.Time        `json:"decided_at,omitzero"`
	Decision        ApprovalDecision `json:"decision,omitzero"` // Decision is omitted for pending approvals and when the stored outcome is unavailable.
	Note            string           `json:"note,omitzero"`
}

// Recorded outcome of an approval.
type ApprovalDecision string

const (
	ApprovalDecisionApproved   ApprovalDecision = "approved"
	ApprovalDecisionRejected   ApprovalDecision = "rejected"
	ApprovalDecisionExpired    ApprovalDecision = "expired"
	ApprovalDecisionSuperseded ApprovalDecision = "superseded"
)

// Values returns the valid ApprovalDecision values.
func (ApprovalDecision) Values() []string {
	return []string{
		string(ApprovalDecisionApproved),
		string(ApprovalDecisionRejected),
		string(ApprovalDecisionExpired),
		string(ApprovalDecisionSuperseded),
	}
}

type AgentStepResolution struct {
	Outcome          string    `json:"outcome"`
	DownstreamRef    string    `json:"downstream_ref,omitzero"`
	Note             string    `json:"note,omitzero"`
	ResolvedByUserID string    `json:"resolved_by_user_id,omitzero"`
	ResolvedAt       time.Time `json:"resolved_at,omitzero"`
}

type KnowledgeSearchTrace struct {
	Params  *KnowledgeSearchParams      `json:"params,omitzero"`
	Query   string                      `json:"query,omitzero"`
	Matches []KnowledgeSearchMatchTrace `json:"matches,omitzero"`
	Cut     []KnowledgeSearchCut        `json:"cut,omitzero"`
}

type KnowledgeSearchParams struct {
	Mode          string `json:"mode,omitzero"`
	TopK          int    `json:"top_k"`
	CandidateK    int    `json:"candidate_k"`
	Expand        string `json:"expand,omitzero"`
	Lang          string `json:"lang,omitzero"`
	Audience      string `json:"audience,omitzero"`
	OutletCount   *int   `json:"outlet_count,omitzero"`
	RerankEnabled *bool  `json:"is_rerank_enabled,omitzero"`
	DedupeEnabled *bool  `json:"is_dedupe_enabled,omitzero"`
}

type KnowledgeSearchMatchTrace struct {
	Title       string   `json:"title,omitzero"`
	Heading     string   `json:"heading,omitzero"`
	Excerpt     string   `json:"excerpt,omitzero"`
	Source      string   `json:"source,omitzero"`
	Handle      string   `json:"handle,omitzero"`
	Ordinal     int      `json:"ordinal,omitzero"`
	DocumentID  string   `json:"document_id"`
	RevisionID  string   `json:"revision_id,omitzero"`
	RerankScore *float64 `json:"rerank_score,omitzero"`
	Similarity  *float32 `json:"similarity,omitzero"`
}

type KnowledgeSearchCut struct {
	Title  string             `json:"title"`
	Reason KnowledgeCutReason `json:"reason"`
}

// Why a matching knowledge passage was excluded from the results.
type KnowledgeCutReason string

const (
	KnowledgeCutReasonDedupe KnowledgeCutReason = "dedupe"
	KnowledgeCutReasonTopK   KnowledgeCutReason = "top_k"
)

// Values returns the valid KnowledgeCutReason values.
func (KnowledgeCutReason) Values() []string {
	return []string{
		string(KnowledgeCutReasonDedupe),
		string(KnowledgeCutReasonTopK),
	}
}

type AgentStepDisplay struct {
	Media []AgentStepMediaPart   `json:"media,omitzero"`
	Tool  *AgentStepToolDisplay  `json:"tool,omitzero"`
	Model *AgentStepModelDisplay `json:"model,omitzero"`
}

type AgentStepMediaPart struct {
	Index               int               `json:"index"`
	FileRef             string            `json:"file_ref,omitzero"`
	TranscriptID        string            `json:"transcript_id,omitzero"`
	RevisionSeq         int               `json:"revision_seq,omitzero"`
	InferenceRequestIDs []string          `json:"inference_request_ids,omitzero"` // Requests that produced this reading.
	IsStored            bool              `json:"is_stored"`
	Failure             InputMediaFailure `json:"failure,omitzero"` // Failure category if the reader could not process the file.
}

type AgentStepToolDisplay struct {
	Arguments *AgentJSONPayload `json:"arguments,omitzero"`
	Result    *AgentJSONPayload `json:"result,omitzero"`
	ErrorCode string            `json:"error_code,omitzero"`
	Query     string            `json:"query,omitzero"`
}

type AgentJSONPayload struct {
	JSON               string `json:"json"`
	Bytes              int    `json:"bytes"`
	PublishedTruncated bool   `json:"is_truncated"`
}

type AgentStepModelDisplay struct {
	Request            *AgentStepModelRequest  `json:"request,omitzero"`
	Response           *AgentStepModelResponse `json:"response,omitzero"`
	PublishedTruncated bool                    `json:"is_truncated,omitzero"` // Whether some content was withheld to fit the response budget.
}

type AgentStepModelRequest struct {
	Messages []AgentStepModelMessage `json:"messages"`
}

type AgentStepModelMessage struct {
	Role              string `json:"role"`
	Text              string `json:"text,omitzero"`
	PublishedRedacted bool   `json:"is_redacted,omitzero"` // Whether the original message was replaced by a placeholder.
	Kind              string `json:"kind,omitzero"`
	ToolCallRef       string `json:"tool_call_ref,omitzero"` // Reference to the tool call associated with this message.
	StepID            string `json:"step_id,omitzero"`
}

type AgentStepModelResponse struct {
	Message      string      `json:"message"`
	FinishReason string      `json:"finish_reason,omitzero"`
	Usage        *TokenUsage `json:"usage,omitzero"`
}

type TokenUsage struct {
	InputTokens      int `json:"input_tokens"`
	OutputTokens     int `json:"output_tokens"`
	ReasoningTokens  int `json:"reasoning_tokens"`
	CacheReadTokens  int `json:"cache_read_tokens"`
	CacheWriteTokens int `json:"cache_write_tokens"`
}

type AgentTurnBrief struct {
	ID     string          `json:"id"`
	Seq    int             `json:"seq,omitzero"`
	Status AgentTurnStatus `json:"status,omitzero"`
}

// FetchAgentTraceInput pages through turns or the steps of a selected turn.
type FetchAgentTraceInput struct {
	// Page number (1-based). Selects page mode; mutually exclusive with after
	// and before.
	Page int `json:"-"`
	// Opaque cursor: the page after this position. Pass a previous response's
	// next_cursor.
	After string `json:"-"`
	// Opaque cursor: the page before this position. Pass a previous response's
	// prev_cursor.
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy   string         `json:"-"`
	PageSize int            `json:"-"` // Items per page. Larger values are clamped and echoed as page_size.
	ID       string         `json:"-"`
	TurnID   string         `json:"-"`
	Include  []TraceInclude `json:"-"` // Include adds step summaries, knowledge summaries or credit totals.
}

type TraceInclude string

const (
	TraceIncludeSteps     TraceInclude = "steps"
	TraceIncludeKnowledge TraceInclude = "knowledge"
	TraceIncludeCredits   TraceInclude = "credits"
)

// Values returns the valid TraceInclude values.
func (TraceInclude) Values() []string {
	return []string{
		string(TraceIncludeSteps),
		string(TraceIncludeKnowledge),
		string(TraceIncludeCredits),
	}
}

type FetchAgentTraceOutput struct {
	Trace *FetchPagedAgentTraceOutput `json:"trace,omitzero"`
}

type FetchPagedAgentTraceOutput struct {
	Execution          *AgentExecution         `json:"execution,omitzero"`
	Turns              *ListPageAgentTraceTurn `json:"turns,omitzero"`
	ExecutionTotals    *AgentTraceTotals       `json:"execution_totals,omitzero"` // Totals across the execution regardless of paging.
	SelectedTurn       *AgentTraceSelectedTurn `json:"selected_turn,omitzero"`
	PublishedTruncated bool                    `json:"is_truncated,omitzero"` // Whether some content was withheld to fit the response budget.
}

// One page of results, selected by page number or cursor.
type ListPageAgentTraceTurn struct {
	Data     []AgentTraceTurn `json:"data"`      // Items of this page; never null.
	PageSize int              `json:"page_size"` // Effective page size after defaults and clamping.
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

type AgentTraceTurn struct {
	Turn                    *AgentTraceTurnDetail `json:"turn,omitzero"`
	Steps                   []AgentTraceStep      `json:"steps,omitzero"`      // Steps in sequence within the selected page or turn.
	PublishedStepsTruncated bool                  `json:"has_truncated_steps"` // Whether the embedded step list omits additional steps.
}

type AgentTraceTurnDetail struct {
	ID                          string                   `json:"id"`
	OrganizationID              string                   `json:"organization_id"`
	ExecutionID                 string                   `json:"execution_id"`
	Seq                         int                      `json:"seq"`
	Status                      AgentTurnStatus          `json:"status"`
	TriggerKind                 AgentTrigger             `json:"trigger_kind"`
	InputKind                   AgentInputKind           `json:"input_kind"`
	IdempotencyKey              string                   `json:"idempotency_key,omitzero"`       // Caller-provided retry key for the turn.
	SourceMessages              []AgentTurnSourceMessage `json:"source_messages"`                // Message revisions that contributed to this turn.
	SupersededByTurnID          string                   `json:"superseded_by_turn_id,omitzero"` // Identifier of the superseded by turn.
	PublishedSupersedeRequested bool                     `json:"is_supersede_requested"`         // Whether replacement by a newer turn was requested.
	WriteStartedAt              time.Time                `json:"write_started_at,omitzero"`      // UTC time of the turn’s first data-changing action.
	// Input is the turn's part input; for a chat turn, the part view of
	// Chat's current envelopes.
	Input               *AgentTurnInput           `json:"input,omitzero"`
	SpeakerPresentation *AgentSpeakerPresentation `json:"speaker_presentation,omitzero"` // Speaker name and locale captured at admission.
	Output              *TurnOutput               `json:"output,omitzero"`
	Handoff             *AgentHandoff             `json:"handoff,omitzero"` // Handoff is the typed handoff of a handoff output, visible with turn content.
	FinishReason        string                    `json:"finish_reason,omitzero"`
	Attempts            int                       `json:"attempts"`
	Recoveries          int                       `json:"recoveries"` // Number of times processing resumed after an unexpected interruption.
	StepCount           int                       `json:"step_count"`
	DefinitionHash      string                    `json:"definition_hash"`
	CreateAt            time.Time                 `json:"create_at"`
	StartedAt           time.Time                 `json:"started_at,omitzero"`
	FinishedAt          time.Time                 `json:"finished_at,omitzero"`
	LatencyMS           int64                     `json:"latency_ms,omitzero"`
	Usage               AgentUsage                `json:"usage"`
	// Execution is populated on the turn detail; a nested list already sits under
	// its run.
	Execution            *AgentExecutionBrief      `json:"execution,omitzero"`
	InstructionRevisions []TurnInstructionRevision `json:"instruction_revisions,omitzero"` // Instruction revisions used for the turn.
	SkillRevisions       []TurnSkillRevision       `json:"skill_revisions,omitzero"`       // Organization skill revisions used for the turn.
	SystemSkillNames     []string                  `json:"system_skill_names,omitzero"`    // System skills available for the turn.
	Credits              *AgentCredits             `json:"credits,omitzero"`
}

type AgentTraceStep struct {
	Credits     *AgentCredits        `json:"credits,omitzero"`
	ID          string               `json:"id"`
	TurnID      string               `json:"turn_id"`
	StaffID     string               `json:"staff_id,omitzero"`
	Seq         int                  `json:"seq"`
	Kind        AgentStepKind        `json:"kind"`
	Name        string               `json:"name"`
	Status      AgentStepStatus      `json:"status"`
	SideEffect  AgentSideEffect      `json:"side_effect,omitzero"`
	Intent      string               `json:"intent,omitzero"`       // Intent is the redacted text of the call's stated reason (content).
	IntentState IntentState          `json:"intent_state,omitzero"` // Whether the call stated its intent (metadata).
	ErrorCode   string               `json:"error_code,omitzero"`
	LatencyMS   int64                `json:"latency_ms,omitzero"`
	StartedAt   time.Time            `json:"started_at,omitzero"`
	FinishedAt  time.Time            `json:"finished_at,omitzero"`
	Knowledge   *AgentTraceKnowledge `json:"knowledge,omitzero"`
}

type AgentTraceKnowledge struct {
	Params      *KnowledgeSearchParams `json:"params,omitzero"`
	Query       string                 `json:"query,omitzero"`
	TopHitCount *int                   `json:"top_hit_count,omitzero"`
}

type AgentTraceTotals struct {
	Turns           int        `json:"turns"`
	Steps           int        `json:"steps"`
	ModelCalls      int        `json:"model_calls"`
	ToolCalls       int        `json:"tool_calls"`
	Usage           AgentUsage `json:"usage"`
	GuardrailBlocks int        `json:"guardrail_blocks"`
}

type AgentTraceSelectedTurn struct {
	Turn  *AgentTraceTurnDetail  `json:"turn,omitzero"`
	Steps ListPageAgentTraceStep `json:"steps"`
}

// One page of results, selected by page number or cursor.
type ListPageAgentTraceStep struct {
	Data     []AgentTraceStep `json:"data"`      // Items of this page; never null.
	PageSize int              `json:"page_size"` // Effective page size after defaults and clamping.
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

type ListAgentInstructionsInput struct {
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
	// Filter is the client-supplied filter group. Query and form parameters
	// use unpadded base64url-encoded JSON; JSON bodies use an object.
	Filter *Group `json:"-"`
}

type ListAgentInstructionsOutput struct {
	Instructions ListPageAgentInstruction `json:"instructions"`
}

// One page of results, selected by page number or cursor.
type ListPageAgentInstruction struct {
	Data     []AgentInstruction `json:"data"`      // Items of this page; never null.
	PageSize int                `json:"page_size"` // Effective page size after defaults and clamping.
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

// Instructions written by the organization for all agents, one agent,
// or one AI staff member. Before the first save, revision number is 0
// and the list of sections is empty.
type AgentInstruction struct {
	ID             string                    `json:"id,omitzero"` // Instruction document ID. Omitted before the document is first saved.
	OrganizationID string                    `json:"organization_id,omitzero"`
	CreateAt       time.Time                 `json:"create_at,omitzero"`
	CreateByUserID string                    `json:"create_by_user_id,omitzero"`
	Scope          AgentLayerScope           `json:"scope"`
	AgentKey       string                    `json:"agent_key,omitzero"`
	StaffID        string                    `json:"staff_id,omitzero"`
	RevisionID     *string                   `json:"revision_id,omitzero"`
	Number         int                       `json:"number"`
	ContentHash    string                    `json:"content_hash,omitzero"`
	Sections       []AgentInstructionSection `json:"sections"`
	UpdateAt       time.Time                 `json:"update_at,omitzero"`
	// The staff member a staff handbook belongs to. Organization-wide and
	// per-user briefs are operator (system-tier) briefs.
	Staff *AiStaffBrief `json:"staff,omitzero"`
}

type FetchAgentInstructionInput struct {
	ID string `json:"-"`
}

// The requested instruction document.
type AgentInstructionOutput struct {
	Instruction AgentInstruction `json:"instruction"`
}

type ListAgentSessionsInput struct {
	ContactID         string             `json:"-"` // Filter to sessions with a run associated with this contact.
	BindingID         string             `json:"-"` // Filter to sessions with a run that used this agent binding.
	Kind              AgentExecutionKind `json:"-"` // Kind defaults to live; only a system-tier caller may list simulations.
	LastActivityAtGTE *time.Time         `json:"-"` // Last activity time bounds. The standard selectors take precedence over the legacy names.
	LastActivityAtLT  *time.Time         `json:"-"`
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
	// Filter is the client-supplied filter group. Query and form parameters
	// use unpadded base64url-encoded JSON; JSON bodies use an object.
	Filter *Group `json:"-"`
}

type ListAgentSessionsOutput struct {
	Sessions ListPageAgentSession `json:"sessions"` // Sessions are ordered by last activity, newest first, then by ID.
}

// One page of results, selected by page number or cursor.
type ListPageAgentSession struct {
	Data     []AgentSession `json:"data"`      // Items of this page; never null.
	PageSize int            `json:"page_size"` // Effective page size after defaults and clamping.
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

type AgentSession struct {
	SourceStaff    *AiStaffBrief       `json:"source_staff,omitzero"`
	ID             string              `json:"id"`
	CreateAt       time.Time           `json:"create_at"`
	OrganizationID string              `json:"organization_id"`
	OutletID       string              `json:"outlet_id,omitzero"`
	AgentKey       string              `json:"agent_key"`
	Profile        AgentProfile        `json:"profile"`
	Kind           AgentExecutionKind  `json:"kind"`
	Source         AgentActivitySource `json:"source"`
	LastActivityAt *time.Time          `json:"last_activity_at,omitzero"` // Time of the most recent turn. Omitted if no turn has started.
	// Activity and Memory are set by the session list and fetch routes;
	// Memory only for the system tier.
	Activity *AgentSessionActivity `json:"activity,omitzero"`
	Agent    *AgentBrief           `json:"agent,omitzero"`
}

// Summary of the runs in the session.
type AgentSessionActivity struct {
	ExecutionCount     int      `json:"execution_count"`
	OpenExecutionCount int      `json:"open_execution_count"`
	TurnCount          int      `json:"turn_count"`
	ContactIDs         []string `json:"contact_ids"`                   // Distinct contact IDs associated with the session’s runs.
	LatestExecutionID  string   `json:"latest_execution_id,omitzero"`  // The latest run by creation; absent when the session has no run.
	LatestAgentVersion string   `json:"latest_agent_version,omitzero"` // Version used by the newest run in the session.
	LatestBindingID    string   `json:"latest_binding_id,omitzero"`
}

type GetPublishedSimulationInput struct {
	ID         string `json:"-"`
	TurnCursor string `json:"-"`
	TurnID     string `json:"-"`
}

type GetPublishedSimulationOutput struct {
	Simulation PublishedSimulationResult `json:"simulation"`
}

type PublishedSimulationResult struct {
	ID             string                             `json:"id"`
	Status         AgentExecutionStatus               `json:"status"`
	RunGroup       string                             `json:"run_group,omitzero"`
	Credits        *AgentCredits                      `json:"credits,omitzero"`
	ChangesetState *PublishedSimulationChangesetState `json:"changeset_state,omitzero"`
	Turns          []PublishedSimulationTurn          `json:"turns"`
	NextTurnCursor string                             `json:"next_turn_cursor,omitzero"`
}

type PublishedSimulationChangesetState struct {
	IsStale bool `json:"is_stale"`
}

type PublishedSimulationTurn struct {
	ID                    string                        `json:"id"`
	Status                AgentTurnStatus               `json:"status"`
	Seq                   int                           `json:"seq"`
	FinishReason          string                        `json:"finish_reason,omitzero"`
	Credits               *AgentCredits                 `json:"credits,omitzero"`
	ConfigRef             *PublishedSimulationConfigRef `json:"config_ref,omitzero"`
	ConfigFingerprint     string                        `json:"config_fingerprint,omitzero"`
	ConfigRevisionChanged bool                          `json:"has_config_revision_changed"`
	Output                *TurnOutput                   `json:"output,omitzero"`
}

type PublishedSimulationConfigRef struct {
	Kind              AgentExecutionConfigKind `json:"kind"`
	ChangesetID       string                   `json:"changeset_id,omitzero"`
	ChangesetRevision int                      `json:"changeset_revision,omitzero"`
}

type AgentExecutionConfigKind string

const (
	AgentExecutionConfigKindLive      AgentExecutionConfigKind = "live"
	AgentExecutionConfigKindChangeset AgentExecutionConfigKind = "changeset"
)

// Values returns the valid AgentExecutionConfigKind values.
func (AgentExecutionConfigKind) Values() []string {
	return []string{
		string(AgentExecutionConfigKindLive),
		string(AgentExecutionConfigKindChangeset),
	}
}

// Validate reports whether e is a defined AgentExecutionConfigKind value.
func (e AgentExecutionConfigKind) Validate() error {
	switch e {
	case AgentExecutionConfigKindLive, AgentExecutionConfigKindChangeset:
		return nil
	default:
		return errors.New("invalid AgentExecutionConfigKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentExecutionConfigKind) String() string {
	return string(e)
}

type SimulationAllowanceDetails struct {
	Period  string    `json:"period"`
	Limit   int       `json:"limit"`
	ResetAt time.Time `json:"reset_at"`
}

type SendPublishedSimulationInput struct {
	ConfigRef   *PublishedSimulationConfigRef `json:"config_ref"`
	WaitSeconds int                           `json:"-"` // Seconds to wait for a result. Use 0 to return without waiting for the turn.
	ID          string                        `json:"-"`
	Text        string                        `json:"text"`
}

type PublishedSimulationOutput struct {
	ExecutionID string                  `json:"execution_id"`
	Turn        PublishedSimulationTurn `json:"turn"`
}

type CancelPublishedSimulationInput struct {
	ID     string `json:"-"`
	TurnID string `json:"-"`
}

type CancelPublishedSimulationOutput struct {
	Turn PublishedSimulationTurn `json:"turn"`
}

type ListPublishedSimulationsInput struct {
	BindingID   string     `json:"-"`
	ChangesetID string     `json:"-"`
	RunGroup    string     `json:"-"`
	CreateAtGTE *time.Time `json:"-"`
	CreateAtLT  *time.Time `json:"-"`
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
}

type ListPublishedSimulationsOutput struct {
	Simulations ListPagePublishedSimulationHistoryItem `json:"simulations"`
}

// One page of results, selected by page number or cursor.
type ListPagePublishedSimulationHistoryItem struct {
	Data     []PublishedSimulationHistoryItem `json:"data"`      // Items of this page; never null.
	PageSize int                              `json:"page_size"` // Effective page size after defaults and clamping.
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

type PublishedSimulationHistoryItem struct {
	ID                string               `json:"id"`
	Status            AgentExecutionStatus `json:"status"`
	CreateAt          time.Time            `json:"create_at"`
	UpdateAt          time.Time            `json:"update_at"`
	BindingID         string               `json:"binding_id,omitzero"`
	OutletID          string               `json:"outlet_id,omitzero"`
	ChangesetID       string               `json:"changeset_id,omitzero"`
	ChangesetRevision *int                 `json:"changeset_revision,omitzero"`
	RunGroup          string               `json:"run_group,omitzero"`
}

type StartPublishedSimulationInput struct {
	ConfigRef   PublishedSimulationStartConfigRef `json:"config_ref"` // PublishedSimulationStartConfigRef: "kind"-discriminated union (changeset|live); decode by its "kind" field.
	WaitSeconds int                               `json:"-"`          // Seconds to wait for a result. Use 0 to return without waiting for the turn.
	BindingID   string                            `json:"binding_id"`
	// Outlet the simulation runs in. Required when the agent binding covers the
	// whole organization; list outlets with identity outlets list to find the ID.
	OutletID *string                         `json:"outlet_id,omitzero"`
	Text     string                          `json:"text,omitzero"`
	Replay   *PublishedSimulationReplayInput `json:"replay,omitzero"`
	RunGroup string                          `json:"run_group,omitzero"`
	Scenario AgentExecutionScenarioKind      `json:"scenario,omitzero"`
}

type PublishedSimulationChangesetRef struct {
	Kind              AgentExecutionConfigKind `json:"kind"`
	ChangesetID       *string                  `json:"changeset_id,omitzero"`
	ChangesetRevision *int                     `json:"changeset_revision,omitzero"`
}

type PublishedSimulationLiveRef struct {
	Kind              AgentExecutionConfigKind `json:"kind"`
	ChangesetID       string                   `json:"changeset_id,omitzero"`
	ChangesetRevision int                      `json:"changeset_revision,omitzero"`
}

type PublishedSimulationReplayInput struct {
	AdmissionID string                    `json:"chat_read_admission_id"`
	Command     json.RawMessage           `json:"command"`
	Anchor      PublishedSimulationAnchor `json:"anchor"`
}

type PublishedSimulationAnchor struct {
	MessageID string    `json:"message_id"`
	SentAt    time.Time `json:"sent_at"`
}

type AgentExecutionScenarioKind string

const (
	AgentExecutionScenarioKindInline AgentExecutionScenarioKind = "inline"
)

// Values returns the valid AgentExecutionScenarioKind values.
func (AgentExecutionScenarioKind) Values() []string {
	return []string{
		string(AgentExecutionScenarioKindInline),
	}
}

// Validate reports whether e is a defined AgentExecutionScenarioKind value.
func (e AgentExecutionScenarioKind) Validate() error {
	switch e {
	case AgentExecutionScenarioKindInline:
		return nil
	default:
		return errors.New("invalid AgentExecutionScenarioKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentExecutionScenarioKind) String() string {
	return string(e)
}

// Validation problems in the submitted configuration. Each entry identifies
// the affected field and describes the problem.
type AgentProblemsDetails struct {
	Problems []string `json:"problems"`
}

type ListAgentSkillsInput struct {
	Scope      AgentLayerScope `json:"-"`
	AgentKey   string          `json:"-"`
	StaffID    string          `json:"-"`
	SearchTerm string          `json:"-"` // Free-text search query matched against searchable fields.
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
	// Filter is the client-supplied filter group. Query and form parameters
	// use unpadded base64url-encoded JSON; JSON bodies use an object.
	Filter *Group `json:"-"`
}

type ListAgentSkillsOutput struct {
	Skills ListPageAgentLayerSkill `json:"skills"`
}

// One page of results, selected by page number or cursor.
type ListPageAgentLayerSkill struct {
	Data     []AgentLayerSkill `json:"data"`      // Items of this page; never null.
	PageSize int               `json:"page_size"` // Effective page size after defaults and clamping.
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

// An organization’s custom skill or its setting to disable an inherited skill.
type AgentLayerSkill struct {
	ID             string          `json:"id"`
	CreateAt       time.Time       `json:"create_at"`
	UpdateAt       time.Time       `json:"update_at"`
	CreateByUserID string          `json:"create_by_user_id,omitzero"`
	OrganizationID string          `json:"organization_id"`
	Scope          AgentLayerScope `json:"scope"`
	AgentKey       string          `json:"agent_key,omitzero"`
	StaffID        *string         `json:"staff_id,omitzero"`
	Name           string          `json:"name"`
	Kind           AgentSkillKind  `json:"kind"`
	Title          string          `json:"title,omitzero"`
	Description    string          `json:"description,omitzero"`
	Body           string          `json:"body,omitzero"`
	RevisionID     *string         `json:"revision_id,omitzero"`
	Number         int             `json:"number"`
	ContentHash    string          `json:"content_hash,omitzero"`
	// The staff member a staff-scoped skill belongs to. Organization-wide and
	// per-user briefs are operator (system-tier) briefs.
	Staff *AiStaffBrief `json:"staff,omitzero"`
}

// Whether the entry defines a custom skill or disables an inherited skill.
type AgentSkillKind string

const (
	AgentSkillKindCustom  AgentSkillKind = "custom"
	AgentSkillKindDisable AgentSkillKind = "disable"
)

// Values returns the valid AgentSkillKind values.
func (AgentSkillKind) Values() []string {
	return []string{
		string(AgentSkillKindCustom),
		string(AgentSkillKindDisable),
	}
}

// Validate reports whether e is a defined AgentSkillKind value.
func (e AgentSkillKind) Validate() error {
	switch e {
	case AgentSkillKindCustom, AgentSkillKindDisable:
		return nil
	default:
		return errors.New("invalid AgentSkillKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentSkillKind) String() string {
	return string(e)
}

type FetchAgentSkillInput struct {
	ID string `json:"-"`
}

type AgentSkillOutput struct {
	Skill AgentLayerSkill `json:"skill"`
}

type ListAIStaffInput struct {
	// Filter by whether staff have a duty assignment. An assignment to a
	// disabled binding still matches on_duty=true, but the response reports
	// the staff member as off duty.
	OnDuty     *bool  `json:"-"`
	SearchTerm string `json:"-"` // Free-text search query matched against searchable fields.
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
	// Filter is the client-supplied filter group. Query and form parameters
	// use unpadded base64url-encoded JSON; JSON bodies use an object.
	Filter *Group `json:"-"`
}

type ListAIStaffOutput struct {
	Staff ListPageAgentStaff `json:"staff"`
}

// One page of results, selected by page number or cursor.
type ListPageAgentStaff struct {
	Data     []AgentStaff `json:"data"`      // Items of this page; never null.
	PageSize int          `json:"page_size"` // Effective page size after defaults and clamping.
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

// An AI staff member’s identity and organization-managed profile.
type AgentStaff struct {
	ID             string            `json:"id"`
	CreateAt       time.Time         `json:"create_at"`
	UpdateAt       time.Time         `json:"update_at"`
	OrganizationID string            `json:"organization_id"`
	AgentKey       string            `json:"agent_key"`
	DisplayName    string            `json:"display_name"`
	LocalizedNames map[string]string `json:"localized_names,omitzero"` // Localized display names keyed by BCP 47 language tag. Omitted when unset.
	Title          string            `json:"title,omitzero"`
	AvatarFileID   *string           `json:"avatar_file_id,omitzero"`
	OnDuty         bool              `json:"on_duty"` // Whether the staff member is assigned to an enabled binding.
	// Whether an outlet-specific assignment takes precedence over this
	// staff member’s organization-wide assignment for the same agent.
	OnDutyNotSelected bool               `json:"on_duty_not_selected"`
	DutyBindingID     *string            `json:"duty_binding_id,omitzero"`
	DutyOutletID      *string            `json:"duty_outlet_id,omitzero"`
	Persona           AgentStaffPersona  `json:"persona"` // Persona is the deprecated name of Handbook and carries the same value.
	Handbook          AgentStaffHandbook `json:"handbook"`
	Agent             AgentBrief         `json:"agent"`
	DutyBinding       *AgentBindingBrief `json:"duty_binding,omitzero"`
}

// Current staff handbook revision, returned by older persona endpoints.
type AgentStaffPersona struct {
	RevisionID  *string                    `json:"revision_id,omitzero"`
	Number      int                        `json:"number"`
	ContentHash string                     `json:"content_hash,omitzero"`
	Sections    []AgentStaffPersonaSection `json:"sections"`
}

// Section of an AI staff handbook, returned by older persona endpoints.
type AgentStaffPersonaSection struct {
	Key   string `json:"key,omitzero"`
	Title string `json:"title,omitzero"`
	Body  string `json:"body,omitzero"`
}

// Current revision of the AI staff member’s handbook.
type AgentStaffHandbook struct {
	RevisionID  *string                   `json:"revision_id,omitzero"`
	Number      int                       `json:"number"`
	ContentHash string                    `json:"content_hash,omitzero"`
	Sections    []AgentInstructionSection `json:"sections"`
}

type FetchAIStaffInput struct {
	ID string `json:"-"`
}

// The requested AI staff member.
type AIStaffOutput struct {
	Staff AgentStaff `json:"staff"`
}

type ListKnowledgeEntriesInput struct {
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy      string               `json:"-"`
	SearchTerm  string               `json:"-"` // Free-text search query matched against searchable fields.
	GroupID     *string              `json:"-"`
	Category    KnowledgeKind        `json:"-"`
	ContentType KnowledgeContentType `json:"-"`
	State       KnowledgeStatus      `json:"-"`
	Lang        Language             `json:"-"`
	TopicID     *string              `json:"-"`
}

type KnowledgeStatus string

const (
	KnowledgeStatusDraft     KnowledgeStatus = "draft"
	KnowledgeStatusPublished KnowledgeStatus = "published"
	KnowledgeStatusArchived  KnowledgeStatus = "archived"
)

// Values returns the valid KnowledgeStatus values.
func (KnowledgeStatus) Values() []string {
	return []string{
		string(KnowledgeStatusDraft),
		string(KnowledgeStatusPublished),
		string(KnowledgeStatusArchived),
	}
}

// Validate reports whether e is a defined KnowledgeStatus value.
func (e KnowledgeStatus) Validate() error {
	switch e {
	case KnowledgeStatusDraft, KnowledgeStatusPublished, KnowledgeStatusArchived:
		return nil
	default:
		return errors.New("invalid KnowledgeStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e KnowledgeStatus) String() string {
	return string(e)
}

type ListKnowledgeEntriesOutput struct {
	Entries ListPageKnowledgeEntryBrief `json:"entries"`
}

// One page of results, selected by page number or cursor.
type ListPageKnowledgeEntryBrief struct {
	Data     []KnowledgeEntryBrief `json:"data"`      // Items of this page; never null.
	PageSize int                   `json:"page_size"` // Effective page size after defaults and clamping.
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

type KnowledgeEntryBrief struct {
	ID                    string                       `json:"id"`
	OutletID              string                       `json:"outlet_id,omitzero"`
	GroupID               string                       `json:"group_id"`
	Lang                  Language                     `json:"lang"`
	ContentType           KnowledgeContentType         `json:"content_type"`
	Title                 string                       `json:"title"`
	Audience              KnowledgeAudience            `json:"audience"`
	Category              KnowledgeKind                `json:"category"`
	TopicID               *string                      `json:"topic_id,omitzero"`
	HeadRevisionID        string                       `json:"head_revision_id"`
	Revision              string                       `json:"revision"`
	State                 KnowledgeStatus              `json:"state"`
	HasUnpublishedChanges bool                         `json:"has_unpublished_changes"`
	LivePublication       *KnowledgePublicationReceipt `json:"live_publication,omitzero"`
	DesiredPublication    *KnowledgePublicationReceipt `json:"desired_publication,omitzero"`
	CreateAt              time.Time                    `json:"create_at"`
	UpdateAt              time.Time                    `json:"update_at"`
	DeleteAt              time.Time                    `json:"delete_at,omitzero"`
	PurgeAt               *time.Time                   `json:"purge_at,omitzero"`
}

// Status and timing of a request to publish knowledge.
// Callers with publish access can also read the receipt.
type KnowledgePublicationReceipt struct {
	ID                string                     `json:"id"`
	EntryID           string                     `json:"entry_id"`
	RevisionID        *string                    `json:"revision_id,omitzero"`
	PublicationStatus KnowledgePublicationStatus `json:"publication_status"`
	ErrorCode         KnowledgePublicationError  `json:"error_code,omitzero"`
	CreateAt          time.Time                  `json:"create_at"`
	UpdateAt          time.Time                  `json:"update_at"`
	SettledAt         *time.Time                 `json:"settled_at,omitzero"`
}

type KnowledgePublicationStatus string

const (
	KnowledgePublicationStatusQueued     KnowledgePublicationStatus = "queued"
	KnowledgePublicationStatusRunning    KnowledgePublicationStatus = "running"
	KnowledgePublicationStatusIndexing   KnowledgePublicationStatus = "indexing"
	KnowledgePublicationStatusLive       KnowledgePublicationStatus = "live"
	KnowledgePublicationStatusWithdrawn  KnowledgePublicationStatus = "withdrawn"
	KnowledgePublicationStatusFailed     KnowledgePublicationStatus = "failed"
	KnowledgePublicationStatusSuperseded KnowledgePublicationStatus = "superseded"
)

// Values returns the valid KnowledgePublicationStatus values.
func (KnowledgePublicationStatus) Values() []string {
	return []string{
		string(KnowledgePublicationStatusQueued),
		string(KnowledgePublicationStatusRunning),
		string(KnowledgePublicationStatusIndexing),
		string(KnowledgePublicationStatusLive),
		string(KnowledgePublicationStatusWithdrawn),
		string(KnowledgePublicationStatusFailed),
		string(KnowledgePublicationStatusSuperseded),
	}
}

// Validate reports whether e is a defined KnowledgePublicationStatus value.
func (e KnowledgePublicationStatus) Validate() error {
	switch e {
	case KnowledgePublicationStatusQueued, KnowledgePublicationStatusRunning, KnowledgePublicationStatusIndexing, KnowledgePublicationStatusLive, KnowledgePublicationStatusWithdrawn, KnowledgePublicationStatusFailed, KnowledgePublicationStatusSuperseded:
		return nil
	default:
		return errors.New("invalid KnowledgePublicationStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e KnowledgePublicationStatus) String() string {
	return string(e)
}

type KnowledgePublicationError string

const (
	KnowledgePublicationErrorAuthorizationLapsed KnowledgePublicationError = "authorization_lapsed"
	KnowledgePublicationErrorRetryExhausted      KnowledgePublicationError = "retry_exhausted"
	KnowledgePublicationErrorCutoverUnresolved   KnowledgePublicationError = "cutover_unresolved"
	KnowledgePublicationErrorIndexingFailed      KnowledgePublicationError = "indexing_failed"
	KnowledgePublicationErrorInsufficientCredits KnowledgePublicationError = "insufficient_credits"
	KnowledgePublicationErrorNeedsReconciliation KnowledgePublicationError = "needs_reconciliation"
)

// Values returns the valid KnowledgePublicationError values.
func (KnowledgePublicationError) Values() []string {
	return []string{
		string(KnowledgePublicationErrorAuthorizationLapsed),
		string(KnowledgePublicationErrorRetryExhausted),
		string(KnowledgePublicationErrorCutoverUnresolved),
		string(KnowledgePublicationErrorIndexingFailed),
		string(KnowledgePublicationErrorInsufficientCredits),
		string(KnowledgePublicationErrorNeedsReconciliation),
	}
}

// Validate reports whether e is a defined KnowledgePublicationError value.
func (e KnowledgePublicationError) Validate() error {
	switch e {
	case KnowledgePublicationErrorAuthorizationLapsed, KnowledgePublicationErrorRetryExhausted, KnowledgePublicationErrorCutoverUnresolved, KnowledgePublicationErrorIndexingFailed, KnowledgePublicationErrorInsufficientCredits, KnowledgePublicationErrorNeedsReconciliation:
		return nil
	default:
		return errors.New("invalid KnowledgePublicationError: " + string(e))
	}
}

// String returns e as a plain string.
func (e KnowledgePublicationError) String() string {
	return string(e)
}

type CreateKnowledgeEntryInput struct {
	Title    string             `json:"title"`
	Audience KnowledgeAudience  `json:"audience"`
	Category KnowledgeKind      `json:"category"`
	TopicID  *string            `json:"topic_id,omitzero"`
	Content  V1KnowledgeContent `json:"content"`
	GroupID  string             `json:"group_id,omitzero"`
	OutletID string             `json:"outlet_id,omitzero"`
	Lang     Language           `json:"lang"`
}

type V1KnowledgeContent struct {
	Type    KnowledgeContentType `json:"type"`
	Article *KnowledgeArticle    `json:"article,omitzero"`
	FAQ     *V1KnowledgeFAQ      `json:"faq,omitzero"`
	Link    *KnowledgeLink       `json:"link,omitzero"`
	Example *KnowledgeExample    `json:"example,omitzero"`
}

type V1KnowledgeFAQ struct {
	IntroMarkdown string             `json:"intro_markdown,omitzero"`
	Items         []KnowledgeFAQItem `json:"items"`
}

type DeleteKnowledgeEntryInput struct {
	ID string `json:"-"`
}

type FetchKnowledgeEntryInput struct {
	ID string `json:"-"`
}

type FetchKnowledgeEntryOutput struct {
	Entry KnowledgeEntry `json:"entry"`
}

type KnowledgeEntry struct {
	ID                    string                       `json:"id"`
	OutletID              string                       `json:"outlet_id,omitzero"`
	GroupID               string                       `json:"group_id"`
	Lang                  Language                     `json:"lang"`
	ContentType           KnowledgeContentType         `json:"content_type"`
	Title                 string                       `json:"title"`
	Audience              KnowledgeAudience            `json:"audience"`
	Category              KnowledgeKind                `json:"category"`
	TopicID               *string                      `json:"topic_id,omitzero"`
	HeadRevisionID        string                       `json:"head_revision_id"`
	Revision              string                       `json:"revision"`
	State                 KnowledgeStatus              `json:"state"`
	HasUnpublishedChanges bool                         `json:"has_unpublished_changes"`
	LivePublication       *KnowledgePublicationReceipt `json:"live_publication,omitzero"`
	DesiredPublication    *KnowledgePublicationReceipt `json:"desired_publication,omitzero"`
	CreateAt              time.Time                    `json:"create_at"`
	UpdateAt              time.Time                    `json:"update_at"`
	DeleteAt              time.Time                    `json:"delete_at,omitzero"`
	PurgeAt               *time.Time                   `json:"purge_at,omitzero"`
	Content               SchemaKnowledgeContent       `json:"content"`
}

type UpdateKnowledgeEntryInput struct {
	ID       string                        `json:"-"`
	Title    Patchable[string]             `json:"title,omitzero"`
	Audience Patchable[KnowledgeAudience]  `json:"audience,omitzero"`
	Category Patchable[KnowledgeKind]      `json:"category,omitzero"`
	TopicID  Patchable[*string]            `json:"topic_id,omitzero"`
	Content  Patchable[V1KnowledgeContent] `json:"content,omitzero"`
}

type KnowledgeHeadOutput struct {
	Revision string `json:"revision"`
}

type ListKnowledgePublicationsInput struct {
	ID string `json:"-"`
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
}

type ListKnowledgePublicationsOutput struct {
	Publications ListPageKnowledgePublicationReceipt `json:"publications"`
}

// One page of results, selected by page number or cursor.
type ListPageKnowledgePublicationReceipt struct {
	Data     []KnowledgePublicationReceipt `json:"data"`      // Items of this page; never null.
	PageSize int                           `json:"page_size"` // Effective page size after defaults and clamping.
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

type PublishKnowledgeEntryInput struct {
	ID string `json:"-"`
}

type ReindexKnowledgeEntryInput struct {
	ID string `json:"-"`
}

type ListEntryRevisionsInput struct {
	ID string `json:"-"`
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
}

type ListEntryRevisionsOutput struct {
	Revisions ListPageKnowledgeRevisionBrief `json:"revisions"`
}

// One page of results, selected by page number or cursor.
type ListPageKnowledgeRevisionBrief struct {
	Data     []KnowledgeRevisionBrief `json:"data"`      // Items of this page; never null.
	PageSize int                      `json:"page_size"` // Effective page size after defaults and clamping.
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

type KnowledgeRevisionBrief struct {
	ID                string                       `json:"id"`
	EntryID           string                       `json:"entry_id"`
	Number            int                          `json:"number"`
	Title             string                       `json:"title"`
	Audience          KnowledgeAudience            `json:"audience"`
	Category          KnowledgeKind                `json:"category"`
	TopicID           *string                      `json:"topic_id,omitzero"`
	Source            KnowledgeEntryRevisionSource `json:"source"`
	CreateAt          time.Time                    `json:"create_at"`
	Note              string                       `json:"note,omitzero"`
	SourceExecutionID *string                      `json:"source_execution_id,omitzero"`
	SourceStepID      *string                      `json:"source_step_id,omitzero"`
	ContentHash       string                       `json:"content_hash"`
}

type KnowledgeEntryRevisionSource string

const (
	KnowledgeEntryRevisionSourceManual  KnowledgeEntryRevisionSource = "manual"
	KnowledgeEntryRevisionSourceAPI     KnowledgeEntryRevisionSource = "api"
	KnowledgeEntryRevisionSourceCurator KnowledgeEntryRevisionSource = "curator"
	KnowledgeEntryRevisionSourceDream   KnowledgeEntryRevisionSource = "dream"
	KnowledgeEntryRevisionSourceRestore KnowledgeEntryRevisionSource = "restore"
	KnowledgeEntryRevisionSourceImport  KnowledgeEntryRevisionSource = "import"
)

// Values returns the valid KnowledgeEntryRevisionSource values.
func (KnowledgeEntryRevisionSource) Values() []string {
	return []string{
		string(KnowledgeEntryRevisionSourceManual),
		string(KnowledgeEntryRevisionSourceAPI),
		string(KnowledgeEntryRevisionSourceCurator),
		string(KnowledgeEntryRevisionSourceDream),
		string(KnowledgeEntryRevisionSourceRestore),
		string(KnowledgeEntryRevisionSourceImport),
	}
}

// Validate reports whether e is a defined KnowledgeEntryRevisionSource value.
func (e KnowledgeEntryRevisionSource) Validate() error {
	switch e {
	case KnowledgeEntryRevisionSourceManual, KnowledgeEntryRevisionSourceAPI, KnowledgeEntryRevisionSourceCurator, KnowledgeEntryRevisionSourceDream, KnowledgeEntryRevisionSourceRestore, KnowledgeEntryRevisionSourceImport:
		return nil
	default:
		return errors.New("invalid KnowledgeEntryRevisionSource: " + string(e))
	}
}

// String returns e as a plain string.
func (e KnowledgeEntryRevisionSource) String() string {
	return string(e)
}

type FetchEntryRevisionInput struct {
	ID         string `json:"-"`
	RevisionID string `json:"-"`
}

type FetchEntryRevisionOutput struct {
	Revision KnowledgeEntryRevision `json:"revision"`
}

type KnowledgeEntryRevision struct {
	ID                string                       `json:"id"`
	EntryID           string                       `json:"entry_id"`
	Number            int                          `json:"number"`
	Title             string                       `json:"title"`
	Audience          KnowledgeAudience            `json:"audience"`
	Category          KnowledgeKind                `json:"category"`
	TopicID           *string                      `json:"topic_id,omitzero"`
	Source            KnowledgeEntryRevisionSource `json:"source"`
	CreateAt          time.Time                    `json:"create_at"`
	Note              string                       `json:"note,omitzero"`
	SourceExecutionID *string                      `json:"source_execution_id,omitzero"`
	SourceStepID      *string                      `json:"source_step_id,omitzero"`
	ContentHash       string                       `json:"content_hash"`
	Content           SchemaKnowledgeContent       `json:"content"`
}

type RestoreEntryRevisionInput struct {
	ID         string `json:"-"`
	RevisionID string `json:"-"`
}

type UnpublishKnowledgeEntryInput struct {
	ID string `json:"-"`
}

type SearchKnowledgeEntriesInput struct {
	Query string   `json:"query"`
	TopK  int      `json:"top_k,omitzero"`
	Lang  Language `json:"lang,omitzero"`
}

type SearchKnowledgeEntriesOutput struct {
	IsAvailable bool                  `json:"is_available"`
	Matches     []KnowledgeEntryMatch `json:"matches"`
}

type KnowledgeEntryMatch struct {
	EntryID    string        `json:"entry_id"`
	RevisionID string        `json:"revision_id"`
	ChunkSeq   int           `json:"chunk_seq"`
	Title      string        `json:"title"`
	Category   KnowledgeKind `json:"category"`
	Lang       Language      `json:"lang"`
	Heading    string        `json:"heading"`
	Excerpt    string        `json:"excerpt"`
	Similarity *float32      `json:"similarity,omitzero"`
}

type KnowledgeIndexSummaryOutput struct {
	Index KnowledgeIndexSummary `json:"index"`
}

type KnowledgeIndexSummary struct {
	CollectionID *string                     `json:"collection_id,omitzero"`
	Profile      KnowledgeIndexProfile       `json:"embedding_profile"`
	Status       KnowledgeIndexStatus        `json:"status,omitzero"`
	Counts       []KnowledgePublicationCount `json:"counts"`
}

type KnowledgeIndexProfile struct {
	Model          string         `json:"model"`
	ModelRevision  string         `json:"model_revision,omitzero"`
	Dimensions     int            `json:"dimensions"`
	DistanceMetric DistanceMetric `json:"distance_metric"`
	InputMode      string         `json:"input_mode,omitzero"`
	Modalities     []string       `json:"modalities"`
}

// Measure used to compare matches. Cosine uses 1 minus cosine similarity. Euclidean uses straight-line distance.
type DistanceMetric string

const (
	DistanceMetricCosine    DistanceMetric = "cosine"
	DistanceMetricEuclidean DistanceMetric = "euclidean"
	DistanceMetricDot       DistanceMetric = "dot"
)

// Values returns the valid DistanceMetric values.
func (DistanceMetric) Values() []string {
	return []string{
		string(DistanceMetricCosine),
		string(DistanceMetricEuclidean),
		string(DistanceMetricDot),
	}
}

// String returns e as a plain string.
func (e DistanceMetric) String() string {
	return string(e)
}

type KnowledgeIndexStatus string

const (
	KnowledgeIndexStatusProvisioning KnowledgeIndexStatus = "provisioning"
	KnowledgeIndexStatusActive       KnowledgeIndexStatus = "active"
	KnowledgeIndexStatusFailed       KnowledgeIndexStatus = "failed"
)

// Values returns the valid KnowledgeIndexStatus values.
func (KnowledgeIndexStatus) Values() []string {
	return []string{
		string(KnowledgeIndexStatusProvisioning),
		string(KnowledgeIndexStatusActive),
		string(KnowledgeIndexStatusFailed),
	}
}

// Validate reports whether e is a defined KnowledgeIndexStatus value.
func (e KnowledgeIndexStatus) Validate() error {
	switch e {
	case KnowledgeIndexStatusProvisioning, KnowledgeIndexStatusActive, KnowledgeIndexStatusFailed:
		return nil
	default:
		return errors.New("invalid KnowledgeIndexStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e KnowledgeIndexStatus) String() string {
	return string(e)
}

type KnowledgePublicationCount struct {
	PublicationStatus KnowledgePublicationStatus `json:"publication_status"`
	Count             int                        `json:"count"`
}

type FetchKnowledgePublicationInput struct {
	ID string `json:"-"`
}

type KnowledgePublicationOutput struct {
	Publication KnowledgePublicationReceipt `json:"publication"`
}

type ListKnowledgeTopicsInput struct {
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
	Before string    `json:"-"`
	Total  TotalMode `json:"-"` // Whether to count matching items. Defaults to exact in page mode and none in cursor mode.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
}

type ListKnowledgeTopicsOutput struct {
	Topics ListPageKnowledgeTopic `json:"topics"`
}

// One page of results, selected by page number or cursor.
type ListPageKnowledgeTopic struct {
	Data     []KnowledgeTopic `json:"data"`      // Items of this page; never null.
	PageSize int              `json:"page_size"` // Effective page size after defaults and clamping.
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

type KnowledgeTopic struct {
	ID                 string  `json:"id"`
	Key                string  `json:"key"`
	Name               string  `json:"name"`
	Description        string  `json:"description"`
	InventoryProductID *string `json:"inventory_product_id,omitzero"`
}

type CreateKnowledgeTopicInput struct {
	Key                string  `json:"key"`
	Name               string  `json:"name"`
	Description        string  `json:"description,omitzero"`
	InventoryProductID *string `json:"inventory_product_id,omitzero"`
}

type DeleteKnowledgeTopicInput struct {
	ID string `json:"-"`
}

type FetchKnowledgeTopicInput struct {
	ID string `json:"-"`
}

type KnowledgeTopicOutput struct {
	Topic KnowledgeTopic `json:"topic"`
}

type UpdateKnowledgeTopicInput struct {
	ID                 string             `json:"-"`
	Key                Patchable[string]  `json:"key,omitzero"`
	Name               Patchable[string]  `json:"name,omitzero"`
	Description        Patchable[string]  `json:"description,omitzero"`
	InventoryProductID Patchable[*string] `json:"inventory_product_id,omitzero"`
}

// PublishedSimulationStartConfigRef is the "kind"-discriminated union (changeset|live). Set exactly one member.
type PublishedSimulationStartConfigRef struct {
	Changeset *PublishedSimulationChangesetRef // "changeset"
	Live      *PublishedSimulationLiveRef      // "live"
}

// MarshalJSON encodes the set member with its "kind" pinned.
func (u PublishedSimulationStartConfigRef) MarshalJSON() ([]byte, error) {
	set := 0
	if u.Changeset != nil {
		set++
	}
	if u.Live != nil {
		set++
	}
	if set != 1 {
		return nil, errors.New("PublishedSimulationStartConfigRef: set exactly one member")
	}
	if u.Changeset != nil {
		m := *u.Changeset
		m.Kind = "changeset"
		return json.Marshal(m)
	}
	m := *u.Live
	m.Kind = "live"
	return json.Marshal(m)
}

// UnmarshalJSON decodes the member selected by "kind".
func (u *PublishedSimulationStartConfigRef) UnmarshalJSON(data []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return errors.New("PublishedSimulationStartConfigRef: want a JSON object")
	}
	var kind string
	if err := json.Unmarshal(object["kind"], &kind); err != nil {
		return errors.New("PublishedSimulationStartConfigRef: kind must be a string")
	}
	*u = PublishedSimulationStartConfigRef{}
	switch kind {
	case "changeset":
		u.Changeset = new(PublishedSimulationChangesetRef)
		if err := json.Unmarshal(data, u.Changeset); err != nil {
			return fmt.Errorf("PublishedSimulationStartConfigRef: changeset: %w", err)
		}
	case "live":
		u.Live = new(PublishedSimulationLiveRef)
		if err := json.Unmarshal(data, u.Live); err != nil {
			return fmt.Errorf("PublishedSimulationStartConfigRef: live: %w", err)
		}
	default:
		return fmt.Errorf("PublishedSimulationStartConfigRef: unknown kind %q", kind)
	}
	return nil
}
