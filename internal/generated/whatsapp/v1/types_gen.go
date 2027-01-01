// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:6af3be4a96d07edb2f14b41306ada5664900c628b479302c1810528c0f3f87c3.
package whatsappv1

import (
	"encoding/json"
	"errors"
	"fmt"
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

type FetchAgentsInput struct {
	OutletID *string `json:"-"` // Only agents assigned to this outlet.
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
	SortBy     string `json:"-"`
	SearchTerm string `json:"-"` // Free-text search query matched against searchable fields.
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

type FetchAgentsOutput struct {
	Agents ListPageAgent `json:"agents"` // Page of visible agents.
}

// One page of a list, selected by page number or by cursor.
type ListPageAgent struct {
	Data     []Agent `json:"data"`      // Items of this page; never null.
	PageSize int     `json:"page_size"` // Effective page size after defaults and clamping.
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

// A WhatsApp connection used to send messages.
type Agent struct {
	Runtime           string           `json:"runtime,omitzero"`            // The connection runtime, such as eks; absent when the agent has none.
	RuntimeGeneration *int64           `json:"runtime_generation,omitzero"` // The agent's runtime generation; visible only to platform operators.
	CurrentRun        *AgentCurrentRun `json:"current_run,omitzero"`        // The run currently serving the agent, when one exists.
	Egress            *AgentEgress     `json:"egress,omitzero"`             // The agent's egress assignment; visible only to platform operators.
	ID                string           `json:"id"`                          // Agent ID.
	// The agent's revision, an opaque quoted entity tag. Send it in If-Match
	// to update the agent; it changes when the outlet or group inbox override changes.
	Revision            string             `json:"revision"`
	Phone               string             `json:"phone,omitzero"`                  // The WhatsApp phone number the agent is linked to; absent until paired.
	Status              AgentStatus        `json:"status"`                          // Connection status.
	CreateAt            time.Time          `json:"create_at"`                       // When the agent was created.
	UpdateAt            time.Time          `json:"update_at"`                       // When the agent was last changed.
	DistributionID      string             `json:"distribution_id,omitzero"`        // Distribution the agent belongs to.
	OutletID            *string            `json:"outlet_id,omitzero"`              // Outlet the agent is assigned to; null when it is not assigned to an outlet.
	IsGroupInboxEnabled *bool              `json:"is_group_inbox_enabled,omitzero"` // Whether to keep group messages. Null inherits the outlet or organization setting.
	OrganizationID      string             `json:"organization_id,omitzero"`        // Organization that owns the agent.
	IsSystem            bool               `json:"is_system,omitzero"`              // Whether the agent is reserved for platform use; visible only to platform operators.
	Name                string             `json:"name"`                            // Display name; empty when none was set.
	Description         string             `json:"description"`                     // Free-text description; empty when none was set.
	ErrorReason         AgentFailureReason `json:"error_reason,omitzero"`           // Stable reason for the agent's last failure; absent when there is none.
	ErrorMessage        string             `json:"error_message,omitzero"`          // Safe explanation of the agent's last failure; absent when there is none.
	WAVersion           string             `json:"wa_version,omitzero"`             // Last reported WhatsApp web client version; visible only to platform operators.
	PhoneLastSeenAt     *time.Time         `json:"phone_last_seen_at,omitzero"`     // When the primary phone was last seen. Omitted until first seen.
	// Time of the last attempt to check the primary phone. Visible only to
	// platform operators.
	PhoneLastPingedAt *time.Time `json:"phone_last_pinged_at,omitzero"`
	// Whether the primary phone was seen recently. Omitted for unpaired or
	// logged-out agents; unknown means no sighting yet.
	PhoneActivity   AgentPhoneActivity `json:"phone_activity,omitzero"`
	LastHeartbeatAt *time.Time         `json:"last_heartbeat_at,omitzero"` // When the agent last reported a heartbeat; absent until its first one.
	StatusChangedAt *time.Time         `json:"status_changed_at,omitzero"` // Time when the connection status last changed.
	StopReason      *AgentStopReason   `json:"stop_reason,omitzero"`       // Cause of the agent's last stop; cleared once the agent is online again.
	SendPacing      *SendPacing        `json:"send_pacing,omitzero"`       // Spacing between outbound sends in milliseconds; defaults to 5000-10000 when absent.
}

type AgentCurrentRun struct {
	ID            string           `json:"id"`                  // Run ID.
	Generation    int64            `json:"generation"`          // Runtime generation the run belongs to.
	CapacityState RunCapacityState `json:"capacity_state"`      // Whether the run holds runtime capacity or waits for it.
	StartedAt     *time.Time       `json:"started_at,omitzero"` // When the run started; absent until it starts.
	OnlineAt      *time.Time       `json:"online_at,omitzero"`  // When the run first came online; absent until then.
	NodeRef       *string          `json:"node_ref,omitzero"`   // Runtime node hosting the run; visible only to platform operators.
}

type RunCapacityState string

const (
	RunCapacityStateQueued   RunCapacityState = "queued"
	RunCapacityStateAdmitted RunCapacityState = "admitted"
	RunCapacityStateStarting RunCapacityState = "starting"
	RunCapacityStateRunning  RunCapacityState = "running"
	RunCapacityStateReleased RunCapacityState = "released"
)

// Values returns the valid RunCapacityState values.
func (RunCapacityState) Values() []string {
	return []string{
		string(RunCapacityStateQueued),
		string(RunCapacityStateAdmitted),
		string(RunCapacityStateStarting),
		string(RunCapacityStateRunning),
		string(RunCapacityStateReleased),
	}
}

// Validate reports whether e is a defined RunCapacityState value.
func (e RunCapacityState) Validate() error {
	switch e {
	case RunCapacityStateQueued, RunCapacityStateAdmitted, RunCapacityStateStarting, RunCapacityStateRunning, RunCapacityStateReleased:
		return nil
	default:
		return errors.New("invalid RunCapacityState: " + string(e))
	}
}

// String returns e as a plain string.
func (e RunCapacityState) String() string {
	return string(e)
}

type AgentEgress struct {
	GroupID    string  `json:"egress_group_id"`      // Egress group the agent sends through.
	ActiveIPv6 string  `json:"active_ipv6,omitzero"` // Active IPv6 egress address (/128); absent when the group has none active.
	ShardID    *string `json:"shard_id,omitzero"`    // Egress shard of the active address, when one is active.
}

// The current connection status of a WhatsApp agent.
type AgentStatus string

const (
	AgentStatusQueued       AgentStatus = "queued"
	AgentStatusInitializing AgentStatus = "initializing"
	AgentStatusPairing      AgentStatus = "pairing"
	AgentStatusStarting     AgentStatus = "starting"
	AgentStatusOnline       AgentStatus = "online"
	AgentStatusExiting      AgentStatus = "exiting"
	AgentStatusRestarting   AgentStatus = "restarting"
	AgentStatusTerminating  AgentStatus = "terminating"
	AgentStatusOffline      AgentStatus = "offline"
	AgentStatusError        AgentStatus = "error"
	AgentStatusLoggedOut    AgentStatus = "logged_out"
)

// Values returns the valid AgentStatus values.
func (AgentStatus) Values() []string {
	return []string{
		string(AgentStatusQueued),
		string(AgentStatusInitializing),
		string(AgentStatusPairing),
		string(AgentStatusStarting),
		string(AgentStatusOnline),
		string(AgentStatusExiting),
		string(AgentStatusRestarting),
		string(AgentStatusTerminating),
		string(AgentStatusOffline),
		string(AgentStatusError),
		string(AgentStatusLoggedOut),
	}
}

// Validate reports whether e is a defined AgentStatus value.
func (e AgentStatus) Validate() error {
	switch e {
	case AgentStatusQueued, AgentStatusInitializing, AgentStatusPairing, AgentStatusStarting, AgentStatusOnline, AgentStatusExiting, AgentStatusRestarting, AgentStatusTerminating, AgentStatusOffline, AgentStatusError, AgentStatusLoggedOut:
		return nil
	default:
		return errors.New("invalid AgentStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentStatus) String() string {
	return string(e)
}

type AgentFailureReason string

const (
	AgentFailureReasonLocalLaunchFailed  AgentFailureReason = "LOCAL_LAUNCH_FAILED"
	AgentFailureReasonLocalRestartFailed AgentFailureReason = "LOCAL_RESTART_FAILED"
	AgentFailureReasonPairingTimeout     AgentFailureReason = "PAIRING_TIMEOUT"
	AgentFailureReasonLoggedOut          AgentFailureReason = "LOGGED_OUT"
	AgentFailureReasonUnknownFailure     AgentFailureReason = "UNKNOWN_FAILURE"
)

// Values returns the valid AgentFailureReason values.
func (AgentFailureReason) Values() []string {
	return []string{
		string(AgentFailureReasonLocalLaunchFailed),
		string(AgentFailureReasonLocalRestartFailed),
		string(AgentFailureReasonPairingTimeout),
		string(AgentFailureReasonLoggedOut),
		string(AgentFailureReasonUnknownFailure),
	}
}

// Validate reports whether e is a defined AgentFailureReason value.
func (e AgentFailureReason) Validate() error {
	switch e {
	case AgentFailureReasonLocalLaunchFailed, AgentFailureReasonLocalRestartFailed, AgentFailureReasonPairingTimeout, AgentFailureReasonLoggedOut, AgentFailureReasonUnknownFailure:
		return nil
	default:
		return errors.New("invalid AgentFailureReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentFailureReason) String() string {
	return string(e)
}

type AgentPhoneActivity string

const (
	AgentPhoneActivityUnknown  AgentPhoneActivity = "unknown"
	AgentPhoneActivityActive   AgentPhoneActivity = "active"
	AgentPhoneActivityInactive AgentPhoneActivity = "inactive"
)

// Values returns the valid AgentPhoneActivity values.
func (AgentPhoneActivity) Values() []string {
	return []string{
		string(AgentPhoneActivityUnknown),
		string(AgentPhoneActivityActive),
		string(AgentPhoneActivityInactive),
	}
}

// Validate reports whether e is a defined AgentPhoneActivity value.
func (e AgentPhoneActivity) Validate() error {
	switch e {
	case AgentPhoneActivityUnknown, AgentPhoneActivityActive, AgentPhoneActivityInactive:
		return nil
	default:
		return errors.New("invalid AgentPhoneActivity: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentPhoneActivity) String() string {
	return string(e)
}

// The reason the agent last stopped. The capacity_timeout value means
// the wait for connection capacity expired.
type AgentStopReason string

const (
	AgentStopReasonCapacityTimeout             AgentStopReason = "capacity_timeout"
	AgentStopReasonShutdown                    AgentStopReason = "SHUTDOWN"
	AgentStopReasonExitCommandReceived         AgentStopReason = "EXIT_COMMAND_RECEIVED"
	AgentStopReasonLoggedOut                   AgentStopReason = "LOGGED_OUT"
	AgentStopReasonWhatsAppTerminalFailure     AgentStopReason = "WHATSAPP_TERMINAL_FAILURE"
	AgentStopReasonNatsConnectionClosed        AgentStopReason = "NATS_CONNECTION_CLOSED"
	AgentStopReasonWhatsAppConnectionTimeout   AgentStopReason = "WHATSAPP_CONNECTION_TIMEOUT"
	AgentStopReasonWhatsAppReconnectionTimeout AgentStopReason = "WHATSAPP_RECONNECTION_TIMEOUT"
	AgentStopReasonPairingFailed               AgentStopReason = "PAIRING_FAILED"
	AgentStopReasonPairingTimeout              AgentStopReason = "PAIRING_TIMEOUT"
	AgentStopReasonWhatsAppTemporaryBan        AgentStopReason = "WHATSAPP_TEMPORARY_BAN"
	AgentStopReasonPairingAccountMismatch      AgentStopReason = "PAIRING_ACCOUNT_MISMATCH"
	AgentStopReasonUnknownError                AgentStopReason = "UNKNOWN_ERROR"
	AgentStopReasonQuotaRevoked                AgentStopReason = "quota_revoked"
)

// Values returns the valid AgentStopReason values.
func (AgentStopReason) Values() []string {
	return []string{
		string(AgentStopReasonCapacityTimeout),
		string(AgentStopReasonShutdown),
		string(AgentStopReasonExitCommandReceived),
		string(AgentStopReasonLoggedOut),
		string(AgentStopReasonWhatsAppTerminalFailure),
		string(AgentStopReasonNatsConnectionClosed),
		string(AgentStopReasonWhatsAppConnectionTimeout),
		string(AgentStopReasonWhatsAppReconnectionTimeout),
		string(AgentStopReasonPairingFailed),
		string(AgentStopReasonPairingTimeout),
		string(AgentStopReasonWhatsAppTemporaryBan),
		string(AgentStopReasonPairingAccountMismatch),
		string(AgentStopReasonUnknownError),
		string(AgentStopReasonQuotaRevoked),
	}
}

// Validate reports whether e is a defined AgentStopReason value.
func (e AgentStopReason) Validate() error {
	switch e {
	case AgentStopReasonCapacityTimeout, AgentStopReasonShutdown, AgentStopReasonExitCommandReceived, AgentStopReasonLoggedOut, AgentStopReasonWhatsAppTerminalFailure, AgentStopReasonNatsConnectionClosed, AgentStopReasonWhatsAppConnectionTimeout, AgentStopReasonWhatsAppReconnectionTimeout, AgentStopReasonPairingFailed, AgentStopReasonPairingTimeout, AgentStopReasonWhatsAppTemporaryBan, AgentStopReasonPairingAccountMismatch, AgentStopReasonUnknownError, AgentStopReasonQuotaRevoked:
		return nil
	default:
		return errors.New("invalid AgentStopReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentStopReason) String() string {
	return string(e)
}

// SendPacing controls the delay between the start of consecutive message
// sends. Set `min_interval_ms` and `max_interval_ms` to bound the randomly
// chosen delay in milliseconds. Set both to zero to disable spacing.
type SendPacing struct {
	// The shortest delay between the starts of consecutive sends, in
	// milliseconds; at most `max_interval_ms`.
	MinIntervalMs uint32 `json:"min_interval_ms"`
	// The longest delay between the starts of consecutive sends, in
	// milliseconds, at most 600000 (10 minutes).
	MaxIntervalMs uint32 `json:"max_interval_ms"`
}

type CreateAgentInput struct {
	OutletID string `json:"outlet_id"`      // Outlet the new agent is assigned to.
	Phone    string `json:"phone,omitzero"` // A phone number in E.164 format to request a WhatsApp linking code.
}

type CreateAgentOutput struct {
	// The created agent. Read how to link its WhatsApp account (a QR code, or
	// a linking code when a phone was given) from agents.pairing.get.
	Agent *Agent `json:"agent,omitzero"`
}

// Identifies the agent that cannot be found.
type AgentNotFoundDetails struct {
	AgentID string `json:"agent_id"` // The agent that was not found.
}

type DeleteAgentInput struct {
	AgentID string `json:"-"` // The agent to delete.
}

type DeleteAgentOutput struct {
	// The accepted deletion: deleted when the agent is already gone, deleting
	// while its WhatsApp session is logged out in the background.
	Deletion *AgentDeletion `json:"deletion,omitzero"`
}

type AgentDeletion struct {
	AgentID string `json:"agent_id"` // The agent being deleted.
	// Deletion progress: deleted when the agent was removed at once, deleting
	// while its WhatsApp session is logged out before removal.
	Status      AgentDeletionStatus `json:"status"`
	RequestedAt time.Time           `json:"requested_at"` // When the deletion was requested.
}

type AgentDeletionStatus string

const (
	AgentDeletionStatusDeleted  AgentDeletionStatus = "deleted"
	AgentDeletionStatusDeleting AgentDeletionStatus = "deleting"
)

// Values returns the valid AgentDeletionStatus values.
func (AgentDeletionStatus) Values() []string {
	return []string{
		string(AgentDeletionStatusDeleted),
		string(AgentDeletionStatusDeleting),
	}
}

// Validate reports whether e is a defined AgentDeletionStatus value.
func (e AgentDeletionStatus) Validate() error {
	switch e {
	case AgentDeletionStatusDeleted, AgentDeletionStatusDeleting:
		return nil
	default:
		return errors.New("invalid AgentDeletionStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentDeletionStatus) String() string {
	return string(e)
}

type FetchAgentInput struct {
	AgentID string `json:"-"` // The agent to read.
}

type FetchAgentOutput struct {
	Agent *Agent `json:"agent,omitzero"` // The agent.
}

type UpdateAgentInput struct {
	AgentID             string             `json:"-"`                               // The agent to update.
	OutletID            Patchable[*string] `json:"outlet_id,omitzero"`              // Outlet to assign the agent to; null removes the assignment.
	IsGroupInboxEnabled Patchable[*bool]   `json:"is_group_inbox_enabled,omitzero"` // Whether to keep group messages. Null inherits the outlet or organization setting.
}

type UpdateAgentOutput struct {
	Agent *Agent `json:"agent,omitzero"` // The updated agent.
}

type FetchAgentPairingInput struct {
	AgentID string `json:"-"` // The agent being paired.
}

type FetchAgentPairingOutput struct {
	Pairing *AgentPairing `json:"pairing,omitzero"` // The agent's current pairing state.
}

type AgentPairing struct {
	// Pairing progress: pending until the phone links, then connected; expired
	// or failed when pairing ended without a link.
	Status AgentPairingStatus `json:"status"`
	// The current QR code payload to render and scan; present only while
	// pending and the code has not yet rotated out.
	QR string `json:"qr,omitzero"`
	// The current linking code to enter on the phone; present only while
	// pending, when a phone number was given at create.
	PairingCode string    `json:"pairing_code,omitzero"`
	ExpiresAt   time.Time `json:"expires_at"` // When the pairing attempt expires.
}

type AgentPairingStatus string

const (
	AgentPairingStatusPending   AgentPairingStatus = "pending"
	AgentPairingStatusConnected AgentPairingStatus = "connected"
	AgentPairingStatusExpired   AgentPairingStatus = "expired"
	AgentPairingStatusFailed    AgentPairingStatus = "failed"
)

// Values returns the valid AgentPairingStatus values.
func (AgentPairingStatus) Values() []string {
	return []string{
		string(AgentPairingStatusPending),
		string(AgentPairingStatusConnected),
		string(AgentPairingStatusExpired),
		string(AgentPairingStatusFailed),
	}
}

// Validate reports whether e is a defined AgentPairingStatus value.
func (e AgentPairingStatus) Validate() error {
	switch e {
	case AgentPairingStatusPending, AgentPairingStatusConnected, AgentPairingStatusExpired, AgentPairingStatusFailed:
		return nil
	default:
		return errors.New("invalid AgentPairingStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e AgentPairingStatus) String() string {
	return string(e)
}

type PreviewSenderInput struct {
	AgentID string `json:"-"` // The sender agent in the selected outlet.
}

type PreviewSenderOutput struct {
	Sender SenderBrief `json:"sender"` // The authorized sender, for the confirmation preview.
}

type SenderBrief struct {
	ID         string `json:"id"`          // The sender agent's identifier.
	Name       string `json:"name"`        // The sender agent's display name.
	OutletID   string `json:"outlet_id"`   // The sender agent's current outlet.
	OutletName string `json:"outlet_name"` // The selected outlet name resolved by Identity for this request.
}

// The pending message count and the maximum allowed for the agent.
type AgentPendingMessagesLimitReachedDetails struct {
	Limit   int `json:"limit"`   // Maximum pending messages allowed for the agent.
	Pending int `json:"pending"` // Messages currently pending for the agent.
}

type SendAgentTextInput struct {
	AgentID string `json:"-"`    // The sender agent in the selected outlet.
	To      string `json:"to"`   // One phone number in compact international E.164 form, such as +60123456789.
	Text    string `json:"text"` // The exact text to send. It must be nonempty and at most 262144 UTF-8 bytes.
}

// KeyedAcknowledgment confirms a keyed write and names the resource it
// affected. Retrying the write with the same idempotency key returns the same
// acknowledgment.
type KeyedAcknowledgment struct {
	ID string `json:"id"`
}

type FetchBroadcastSuppressionsInput struct {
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
	To     string `json:"-"` // Only the suppression of this phone number.
}

type FetchBroadcastSuppressionsOutput struct {
	Suppressions ListPageBroadcastSuppression `json:"suppressions"` // Page of suppressed numbers.
}

// One page of a list, selected by page number or by cursor.
type ListPageBroadcastSuppression struct {
	Data     []BroadcastSuppression `json:"data"`      // Items of this page; never null.
	PageSize int                    `json:"page_size"` // Effective page size after defaults and clamping.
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

type BroadcastSuppression struct {
	ID       string    `json:"id"`        // Suppression ID.
	To       string    `json:"to"`        // The suppressed phone number; broadcasts skip it.
	Note     string    `json:"note"`      // Free-text note given when the number was added; empty when none.
	CreateAt time.Time `json:"create_at"` // When the number was suppressed.
}

type CreateBroadcastSuppressionInput struct {
	To   string `json:"to"`            // Phone number to exclude from broadcast delivery.
	Note string `json:"note,omitzero"` // Note recorded when the number is first added.
}

type DeleteBroadcastSuppressionInput struct {
	SuppressionID string `json:"-"` // The suppression to remove.
}

// Details of the BATCH_REJECTED error.
type BatchRejectedDetails struct {
	// True when errors lists every item found failing, false when the list is
	// partial. No item was written; whether an unlisted item is valid is then
	// unknown.
	Complete bool `json:"complete"`
}

// BatchInput is the request body of an atomic batch write: the items, each
// the single operation's body restricted to the fields it writes in the same
// transaction. Results and item errors refer to items by index.
type BatchInputBatchCreateBroadcastSuppressionItem struct {
	Items []BatchCreateBroadcastSuppressionItem `json:"items"`
}

type BatchCreateBroadcastSuppressionItem struct {
	To   string `json:"to"`            // Phone number to exclude from broadcast delivery.
	Note string `json:"note,omitzero"` // Note recorded when the number is first added.
}

// BatchOutput is the 200 body of a batch write: results[i] is the receipt of
// items[i], exactly one per item.
type BatchOutputBatchCreateBroadcastSuppressionResult struct {
	Results []BatchCreateBroadcastSuppressionResult `json:"results"`
}

type BatchCreateBroadcastSuppressionResult struct {
	ID string `json:"id"` // ID of the suppression created for the corresponding input item.
}

type FetchBroadcastsInput struct {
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
	SortBy string          `json:"-"`
	Status BroadcastStatus `json:"-"` // Only broadcasts in this status.
}

// The broadcast status. Only `draft` broadcasts can be edited. The
// `completed` and `canceled` states are final.
type BroadcastStatus string

const (
	BroadcastStatusDraft     BroadcastStatus = "draft"
	BroadcastStatusScheduled BroadcastStatus = "scheduled"
	BroadcastStatusRunning   BroadcastStatus = "running"
	BroadcastStatusPaused    BroadcastStatus = "paused"
	BroadcastStatusCompleted BroadcastStatus = "completed"
	BroadcastStatusCanceled  BroadcastStatus = "canceled"
)

// Values returns the valid BroadcastStatus values.
func (BroadcastStatus) Values() []string {
	return []string{
		string(BroadcastStatusDraft),
		string(BroadcastStatusScheduled),
		string(BroadcastStatusRunning),
		string(BroadcastStatusPaused),
		string(BroadcastStatusCompleted),
		string(BroadcastStatusCanceled),
	}
}

// Validate reports whether e is a defined BroadcastStatus value.
func (e BroadcastStatus) Validate() error {
	switch e {
	case BroadcastStatusDraft, BroadcastStatusScheduled, BroadcastStatusRunning, BroadcastStatusPaused, BroadcastStatusCompleted, BroadcastStatusCanceled:
		return nil
	default:
		return errors.New("invalid BroadcastStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e BroadcastStatus) String() string {
	return string(e)
}

type FetchBroadcastsOutput struct {
	Broadcasts ListPageBroadcast `json:"broadcasts"` // Page of broadcasts.
}

// One page of a list, selected by page number or by cursor.
type ListPageBroadcast struct {
	Data     []Broadcast `json:"data"`      // Items of this page; never null.
	PageSize int         `json:"page_size"` // Effective page size after defaults and clamping.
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

type Broadcast struct {
	ID               string                    `json:"id"`                    // Broadcast ID.
	OrganizationID   string                    `json:"organization_id"`       // Organization that owns the broadcast.
	Name             string                    `json:"name"`                  // Broadcast name.
	Status           BroadcastStatus           `json:"status"`                // Lifecycle status.
	PauseReason      *BroadcastPauseReason     `json:"pause_reason,omitzero"` // Why a paused broadcast is paused.
	Content          BroadcastContent          `json:"content"`               // The content every recipient receives.
	Purpose          SendPurpose               `json:"purpose"`               // The purpose recorded when the broadcast was created.
	Distribution     BroadcastDistribution     `json:"distribution"`          // How recipients are spread across the senders.
	AffinityFallback BroadcastAffinityFallback `json:"affinity_fallback"`     // What happens to an affinity recipient whose sender is gone.
	Interval         BroadcastInterval         `json:"interval"`              // Cooldown range between a sender's broadcast messages.
	// The most broadcast messages each sender sends in a rolling 24 hours,
	// counted across every broadcast using it.
	SenderDailyLimit int               `json:"sender_daily_limit"`
	PriorityOffset   int8              `json:"priority_offset"`       // Orders the broadcast's messages within the broadcast class.
	SendWindow       *SendWindow       `json:"send_window,omitzero"`  // Messages are sent only while this window is open.
	NotBefore        *time.Time        `json:"not_before,omitzero"`   // Sending does not start before this time.
	NotAfter         *time.Time        `json:"not_after,omitzero"`    // Recipients not sent by then expire; set at start (default 30 days).
	StartedAt        *time.Time        `json:"started_at,omitzero"`   // When the broadcast was first started.
	CompletedAt      *time.Time        `json:"completed_at,omitzero"` // When the broadcast completed or was canceled.
	Senders          []BroadcastSender `json:"senders"`               // The broadcast's sender agents and their progress.
	Progress         BroadcastProgress `json:"progress"`              // Recipient counts by status.
	CreateAt         time.Time         `json:"create_at"`             // When the broadcast was created.
	UpdateAt         time.Time         `json:"update_at"`             // When the broadcast was last changed.
}

// Reason for the pause. Present if and only if the broadcast is paused.
type BroadcastPauseReason string

const (
	BroadcastPauseReasonRequested           BroadcastPauseReason = "requested"
	BroadcastPauseReasonSenderLost          BroadcastPauseReason = "sender_lost"
	BroadcastPauseReasonNoSenders           BroadcastPauseReason = "no_senders"
	BroadcastPauseReasonFailureRate         BroadcastPauseReason = "failure_rate"
	BroadcastPauseReasonSenderOutletChanged BroadcastPauseReason = "sender_outlet_changed"
	BroadcastPauseReasonAuthorityLost       BroadcastPauseReason = "authority_lost"
)

// Values returns the valid BroadcastPauseReason values.
func (BroadcastPauseReason) Values() []string {
	return []string{
		string(BroadcastPauseReasonRequested),
		string(BroadcastPauseReasonSenderLost),
		string(BroadcastPauseReasonNoSenders),
		string(BroadcastPauseReasonFailureRate),
		string(BroadcastPauseReasonSenderOutletChanged),
		string(BroadcastPauseReasonAuthorityLost),
	}
}

// Validate reports whether e is a defined BroadcastPauseReason value.
func (e BroadcastPauseReason) Validate() error {
	switch e {
	case BroadcastPauseReasonRequested, BroadcastPauseReasonSenderLost, BroadcastPauseReasonNoSenders, BroadcastPauseReasonFailureRate, BroadcastPauseReasonSenderOutletChanged, BroadcastPauseReasonAuthorityLost:
		return nil
	default:
		return errors.New("invalid BroadcastPauseReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e BroadcastPauseReason) String() string {
	return string(e)
}

// The message to broadcast: the same text for everyone or a template
// filled in with each recipient's parameter values.
type BroadcastContent struct {
	Type     BroadcastContentType        `json:"type"`              // Content kind; selects which of text or template is set.
	Text     *MessageText                `json:"text,omitzero"`     // The text body, for text content.
	Template *BroadcastTemplateReference `json:"template,omitzero"` // The template rendered for each recipient, for template content.
}

type BroadcastContentType string

const (
	BroadcastContentTypeText     BroadcastContentType = "text"
	BroadcastContentTypeTemplate BroadcastContentType = "template"
)

// Values returns the valid BroadcastContentType values.
func (BroadcastContentType) Values() []string {
	return []string{
		string(BroadcastContentTypeText),
		string(BroadcastContentTypeTemplate),
	}
}

// Validate reports whether e is a defined BroadcastContentType value.
func (e BroadcastContentType) Validate() error {
	switch e {
	case BroadcastContentTypeText, BroadcastContentTypeTemplate:
		return nil
	default:
		return errors.New("invalid BroadcastContentType: " + string(e))
	}
}

// String returns e as a plain string.
func (e BroadcastContentType) String() string {
	return string(e)
}

type MessageText struct {
	Body string `json:"body"` // The message text.
}

// The message template to use for this broadcast.
type BroadcastTemplateReference struct {
	ID string `json:"id"` // The message template to render.
}

type SendPurpose string

const (
	SendPurposeService   SendPurpose = "service"
	SendPurposeUtility   SendPurpose = "utility"
	SendPurposeMarketing SendPurpose = "marketing"
)

// Values returns the valid SendPurpose values.
func (SendPurpose) Values() []string {
	return []string{
		string(SendPurposeService),
		string(SendPurposeUtility),
		string(SendPurposeMarketing),
	}
}

// Validate reports whether e is a defined SendPurpose value.
func (e SendPurpose) Validate() error {
	switch e {
	case SendPurposeService, SendPurposeUtility, SendPurposeMarketing:
		return nil
	default:
		return errors.New("invalid SendPurpose: " + string(e))
	}
}

// String returns e as a plain string.
func (e SendPurpose) String() string {
	return string(e)
}

// How the broadcast chooses a sender for each recipient.
type BroadcastDistribution string

const (
	BroadcastDistributionRoundRobin BroadcastDistribution = "round_robin"
	BroadcastDistributionAffinity   BroadcastDistribution = "affinity"
)

// Values returns the valid BroadcastDistribution values.
func (BroadcastDistribution) Values() []string {
	return []string{
		string(BroadcastDistributionRoundRobin),
		string(BroadcastDistributionAffinity),
	}
}

// Validate reports whether e is a defined BroadcastDistribution value.
func (e BroadcastDistribution) Validate() error {
	switch e {
	case BroadcastDistributionRoundRobin, BroadcastDistributionAffinity:
		return nil
	default:
		return errors.New("invalid BroadcastDistribution: " + string(e))
	}
}

// String returns e as a plain string.
func (e BroadcastDistribution) String() string {
	return string(e)
}

// What to do when a recipient's preferred sender is gone: choose another
// sender by round robin (`round_robin`) or fail the send with `no_sender` (`none`).
type BroadcastAffinityFallback string

const (
	BroadcastAffinityFallbackRoundRobin BroadcastAffinityFallback = "round_robin"
	BroadcastAffinityFallbackNone       BroadcastAffinityFallback = "none"
)

// Values returns the valid BroadcastAffinityFallback values.
func (BroadcastAffinityFallback) Values() []string {
	return []string{
		string(BroadcastAffinityFallbackRoundRobin),
		string(BroadcastAffinityFallbackNone),
	}
}

// Validate reports whether e is a defined BroadcastAffinityFallback value.
func (e BroadcastAffinityFallback) Validate() error {
	switch e {
	case BroadcastAffinityFallbackRoundRobin, BroadcastAffinityFallbackNone:
		return nil
	default:
		return errors.New("invalid BroadcastAffinityFallback: " + string(e))
	}
}

// String returns e as a plain string.
func (e BroadcastAffinityFallback) String() string {
	return string(e)
}

// Range of delays between broadcast sends. After each broadcast message
// succeeds or fails, the sender waits for a duration drawn from this range
// before sending another broadcast message. 10 000 <= min_ms <= max_ms <= 600 000.
type BroadcastInterval struct {
	MinMs int `json:"min_ms"` // Shortest cooldown, in milliseconds.
	MaxMs int `json:"max_ms"` // Longest cooldown, in milliseconds; at least min_ms.
}

// Recurring period in local time when the message may be sent.
// Outside this period, the message waits for the next opening.
type SendWindow struct {
	From     string `json:"from"`     // Opening time, "HH:MM" 24-hour, local to timezone.
	To       string `json:"to"`       // Closing time, "HH:MM", exclusive; earlier than from wraps past midnight. Must differ from from.
	Timezone string `json:"timezone"` // IANA timezone name, e.g. Asia/Kuala_Lumpur.
	// Weekdays on which the window opens, unique; absent or empty means
	// every day. A window that wraps past midnight belongs to the day it opens.
	Days []Weekday `json:"days,omitzero"`
}

// Local day of the week on which the send window opens.
type Weekday string

const (
	WeekdayMon Weekday = "mon"
	WeekdayTue Weekday = "tue"
	WeekdayWed Weekday = "wed"
	WeekdayThu Weekday = "thu"
	WeekdayFri Weekday = "fri"
	WeekdaySat Weekday = "sat"
	WeekdaySun Weekday = "sun"
)

// Values returns the valid Weekday values.
func (Weekday) Values() []string {
	return []string{
		string(WeekdayMon),
		string(WeekdayTue),
		string(WeekdayWed),
		string(WeekdayThu),
		string(WeekdayFri),
		string(WeekdaySat),
		string(WeekdaySun),
	}
}

// Validate reports whether e is a defined Weekday value.
func (e Weekday) Validate() error {
	switch e {
	case WeekdayMon, WeekdayTue, WeekdayWed, WeekdayThu, WeekdayFri, WeekdaySat, WeekdaySun:
		return nil
	default:
		return errors.New("invalid Weekday: " + string(e))
	}
}

// String returns e as a plain string.
func (e Weekday) String() string {
	return string(e)
}

// A sending agent and the counts of recipients assigned to it by status.
type BroadcastSender struct {
	AgentID  string `json:"agent_id"` // The sender agent.
	Position int    `json:"position"` // The sender's place in the broadcast's sender order.
	// lost: the sender was logged out, deleted or left the organization;
	// it is never fed again.
	State     BroadcastSenderState `json:"state"`
	Queued    int                  `json:"queued"`    // Recipients queued on this sender.
	Delivered int                  `json:"delivered"` // Recipients this sender delivered.
	Failed    int                  `json:"failed"`    // Recipients whose send failed on this sender.
}

// Whether the sender is active or permanently unavailable to this broadcast.
type BroadcastSenderState string

const (
	BroadcastSenderStateActive BroadcastSenderState = "active"
	BroadcastSenderStateLost   BroadcastSenderState = "lost"
)

// Values returns the valid BroadcastSenderState values.
func (BroadcastSenderState) Values() []string {
	return []string{
		string(BroadcastSenderStateActive),
		string(BroadcastSenderStateLost),
	}
}

// Validate reports whether e is a defined BroadcastSenderState value.
func (e BroadcastSenderState) Validate() error {
	switch e {
	case BroadcastSenderStateActive, BroadcastSenderStateLost:
		return nil
	default:
		return errors.New("invalid BroadcastSenderState: " + string(e))
	}
}

// String returns e as a plain string.
func (e BroadcastSenderState) String() string {
	return string(e)
}

// Number of broadcast recipients in total and by status.
type BroadcastProgress struct {
	Total      int `json:"total"`      // All recipients of the broadcast.
	Pending    int `json:"pending"`    // Recipients not yet handed to a sender.
	Queued     int `json:"queued"`     // Recipients whose message is queued on a sender.
	Delivered  int `json:"delivered"`  // Recipients whose message was sent to WhatsApp.
	Failed     int `json:"failed"`     // Recipients whose send failed.
	Expired    int `json:"expired"`    // Recipients not sent before the broadcast's not_after.
	Canceled   int `json:"canceled"`   // Recipients canceled with the broadcast.
	Suppressed int `json:"suppressed"` // Recipients skipped because their number is suppressed.
}

// Identifies the sender agent the broadcast cannot use.
type BroadcastSenderUnavailableDetails struct {
	AgentID string `json:"agent_id"` // The sender agent the broadcast cannot use.
}

type TemplateNotFoundDetails struct {
	TemplateID string `json:"template_id"` // The message template that was not found.
}

type CreateBroadcastInput struct {
	Purpose Patchable[SendPurpose] `json:"purpose,omitzero"` // The purpose of the broadcast and its sends. Set it explicitly; defaults to marketing when omitted.
	Name    string                 `json:"name"`             // Broadcast name.
	Content BroadcastContent       `json:"content"`          // The content every recipient receives.
	// Up to 20 sender agents. Setting them, start and resume require
	// whatsapp.message.send on every sender.
	SenderAgentIDs []string `json:"sender_agent_ids,omitzero"`
	// round_robin (default) takes turns; affinity prefers the sender that
	// last talked to the recipient.
	Distribution BroadcastDistribution `json:"distribution,omitzero"`
	// What happens to an affinity recipient whose sender is gone:
	// round_robin (default) moves it to the other senders, none fails it.
	AffinityFallback BroadcastAffinityFallback `json:"affinity_fallback,omitzero"`
	Interval         *BroadcastInterval        `json:"interval,omitzero"`           // Default 30 000 to 90 000 ms.
	SenderDailyLimit int                       `json:"sender_daily_limit,omitzero"` // Default 500, at most 2000.
	PriorityOffset   int8                      `json:"priority_offset,omitzero"`    // Orders the broadcast's messages within the broadcast class.
	SendWindow       *SendWindow               `json:"send_window,omitzero"`        // Messages are sent only while this recurring window is open.
	NotBefore        *time.Time                `json:"not_before,omitzero"`         // Sending does not start before this time.
	NotAfter         *time.Time                `json:"not_after,omitzero"`          // At most 30 days after the start; defaults to that at start.
}

type BroadcastOutput struct {
	Broadcast *Broadcast `json:"broadcast,omitzero"` // The broadcast.
}

// Identifies the broadcast that cannot be found.
type BroadcastNotFoundDetails struct {
	BroadcastID string `json:"broadcast_id"` // The broadcast that was not found.
}

// BroadcastPathInput documents its field with a description tag: the command
// inputs defined from it do not inherit field comments.
type BroadcastPathInput struct {
	BroadcastID string `json:"-"`
}

// The broadcast's current status, which does not allow the action.
type BroadcastStateConflictDetails struct {
	Status string `json:"status"` // The broadcast's current status.
}

type UpdateBroadcastInput struct {
	BroadcastID      string                               `json:"-"`                           // The draft broadcast to update.
	Name             Patchable[string]                    `json:"name,omitzero"`               // New broadcast name.
	Content          Patchable[BroadcastContent]          `json:"content,omitzero"`            // New content; replaces the content wholesale.
	SenderAgentIDs   Patchable[[]string]                  `json:"sender_agent_ids,omitzero"`   // New sender agents, up to 20; replaces the list. Requires whatsapp.message.send on every sender.
	Distribution     Patchable[BroadcastDistribution]     `json:"distribution,omitzero"`       // How recipients are spread across the senders.
	AffinityFallback Patchable[BroadcastAffinityFallback] `json:"affinity_fallback,omitzero"`  // What happens to an affinity recipient whose sender is gone.
	Interval         Patchable[BroadcastInterval]         `json:"interval,omitzero"`           // New cooldown range between a sender's broadcast messages.
	SenderDailyLimit Patchable[int]                       `json:"sender_daily_limit,omitzero"` // The most broadcast messages each sender sends in a rolling 24 hours, at most 2000.
	PriorityOffset   Patchable[int8]                      `json:"priority_offset,omitzero"`    // Orders the broadcast's messages within the broadcast class, -2 to 2.
	SendWindow       Patchable[*SendWindow]               `json:"send_window,omitzero"`        // Recurring send window; null removes it.
	NotBefore        Patchable[*time.Time]                `json:"not_before,omitzero"`         // Sending does not start before this time; null removes it.
	NotAfter         Patchable[*time.Time]                `json:"not_after,omitzero"`          // Recipients not sent by then expire, at most 30 days after the start; null restores the default.
}

// Each action has its own input so the SDK emits one entry per route.
type CancelBroadcastInput struct {
	BroadcastID string `json:"-"`
}

// Each action has its own input so the SDK emits one entry per route.
type PauseBroadcastInput struct {
	BroadcastID string `json:"-"`
}

type FetchBroadcastRecipientsInput struct {
	BroadcastID string `json:"-"` // The broadcast whose recipients to list.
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
	SortBy  string                   `json:"-"`
	Status  BroadcastRecipientStatus `json:"-"` // Only recipients in this status.
	AgentID string                   `json:"-"` // Only recipients assigned to this sender agent.
	To      string                   `json:"-"` // Only the recipient with this phone number.
}

type BroadcastRecipientStatus string

const (
	BroadcastRecipientStatusPending    BroadcastRecipientStatus = "pending"
	BroadcastRecipientStatusQueued     BroadcastRecipientStatus = "queued"
	BroadcastRecipientStatusDelivered  BroadcastRecipientStatus = "delivered"
	BroadcastRecipientStatusFailed     BroadcastRecipientStatus = "failed"
	BroadcastRecipientStatusExpired    BroadcastRecipientStatus = "expired"
	BroadcastRecipientStatusCanceled   BroadcastRecipientStatus = "canceled"
	BroadcastRecipientStatusSuppressed BroadcastRecipientStatus = "suppressed"
)

// Values returns the valid BroadcastRecipientStatus values.
func (BroadcastRecipientStatus) Values() []string {
	return []string{
		string(BroadcastRecipientStatusPending),
		string(BroadcastRecipientStatusQueued),
		string(BroadcastRecipientStatusDelivered),
		string(BroadcastRecipientStatusFailed),
		string(BroadcastRecipientStatusExpired),
		string(BroadcastRecipientStatusCanceled),
		string(BroadcastRecipientStatusSuppressed),
	}
}

// Validate reports whether e is a defined BroadcastRecipientStatus value.
func (e BroadcastRecipientStatus) Validate() error {
	switch e {
	case BroadcastRecipientStatusPending, BroadcastRecipientStatusQueued, BroadcastRecipientStatusDelivered, BroadcastRecipientStatusFailed, BroadcastRecipientStatusExpired, BroadcastRecipientStatusCanceled, BroadcastRecipientStatusSuppressed:
		return nil
	default:
		return errors.New("invalid BroadcastRecipientStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e BroadcastRecipientStatus) String() string {
	return string(e)
}

type FetchBroadcastRecipientsOutput struct {
	Recipients ListPageBroadcastRecipient `json:"recipients"` // Page of recipients.
}

// One page of a list, selected by page number or by cursor.
type ListPageBroadcastRecipient struct {
	Data     []BroadcastRecipient `json:"data"`      // Items of this page; never null.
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

type BroadcastRecipient struct {
	ID       string `json:"id"`       // Recipient ID.
	Position int    `json:"position"` // The recipient's place in upload order.
	To       string `json:"to"`       // The recipient's phone number.
	// The template values for this recipient, by parameter name; absent for
	// text content.
	Params           map[string]TemplateParamValue `json:"params,omitzero"`
	Status           BroadcastRecipientStatus      `json:"status"`                      // Delivery status.
	Error            *BroadcastRecipientError      `json:"error,omitzero"`              // Why a failed recipient failed.
	PreferredAgentID *string                       `json:"preferred_agent_id,omitzero"` // The sender the recipient last talked to (affinity), if any.
	AgentID          *string                       `json:"agent_id,omitzero"`           // The WhatsApp connection assigned to send to this recipient.
	MessageID        *string                       `json:"message_id,omitzero"`         // The message sent or scheduled for this recipient.
	SettledAt        *time.Time                    `json:"settled_at,omitzero"`         // When the recipient reached a final status.
	CreateAt         time.Time                     `json:"create_at"`                   // When the recipient was added.
	UpdateAt         time.Time                     `json:"update_at"`                   // When the recipient last changed.
}

type TemplateDateValue struct {
	Kind TemplateParamKind `json:"kind"` // Value kind: date.
	Date string            `json:"date"` // Calendar date, YYYY-MM-DD.
}

type TemplateParamKind string

const (
	TemplateParamKindText     TemplateParamKind = "text"
	TemplateParamKindMoney    TemplateParamKind = "money"
	TemplateParamKindDate     TemplateParamKind = "date"
	TemplateParamKindDatetime TemplateParamKind = "datetime"
)

// Values returns the valid TemplateParamKind values.
func (TemplateParamKind) Values() []string {
	return []string{
		string(TemplateParamKindText),
		string(TemplateParamKindMoney),
		string(TemplateParamKindDate),
		string(TemplateParamKindDatetime),
	}
}

// Validate reports whether e is a defined TemplateParamKind value.
func (e TemplateParamKind) Validate() error {
	switch e {
	case TemplateParamKindText, TemplateParamKindMoney, TemplateParamKindDate, TemplateParamKindDatetime:
		return nil
	default:
		return errors.New("invalid TemplateParamKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e TemplateParamKind) String() string {
	return string(e)
}

type TemplateDatetimeValue struct {
	Kind     TemplateParamKind `json:"kind"`     // Value kind: datetime.
	Datetime string            `json:"datetime"` // RFC 3339 instant, rendered in the template's timezone.
}

type TemplateMoneyValue struct {
	Kind     TemplateParamKind `json:"kind"`     // Value kind: money.
	Amount   string            `json:"amount"`   // Decimal amount.
	Currency string            `json:"currency"` // ISO 4217 currency code.
}

type TemplateTextValue struct {
	Kind TemplateParamKind `json:"kind"` // Value kind: text.
	Text string            `json:"text"` // The text to insert.
}

// The reason sending failed for this recipient.
type BroadcastRecipientError string

const (
	BroadcastRecipientErrorInvalidNumber BroadcastRecipientError = "invalid_number"
	BroadcastRecipientErrorSendFailed    BroadcastRecipientError = "send_failed"
	BroadcastRecipientErrorSendTimeout   BroadcastRecipientError = "send_timeout"
	BroadcastRecipientErrorRenderFailed  BroadcastRecipientError = "render_failed"
	BroadcastRecipientErrorNoSender      BroadcastRecipientError = "no_sender"
	BroadcastRecipientErrorSenderLost    BroadcastRecipientError = "sender_lost"
)

// Values returns the valid BroadcastRecipientError values.
func (BroadcastRecipientError) Values() []string {
	return []string{
		string(BroadcastRecipientErrorInvalidNumber),
		string(BroadcastRecipientErrorSendFailed),
		string(BroadcastRecipientErrorSendTimeout),
		string(BroadcastRecipientErrorRenderFailed),
		string(BroadcastRecipientErrorNoSender),
		string(BroadcastRecipientErrorSenderLost),
	}
}

// Validate reports whether e is a defined BroadcastRecipientError value.
func (e BroadcastRecipientError) Validate() error {
	switch e {
	case BroadcastRecipientErrorInvalidNumber, BroadcastRecipientErrorSendFailed, BroadcastRecipientErrorSendTimeout, BroadcastRecipientErrorRenderFailed, BroadcastRecipientErrorNoSender, BroadcastRecipientErrorSenderLost:
		return nil
	default:
		return errors.New("invalid BroadcastRecipientError: " + string(e))
	}
}

// String returns e as a plain string.
func (e BroadcastRecipientError) String() string {
	return string(e)
}

// The limit that was reached and the count it applies to.
type BroadcastLimitReachedDetails struct {
	Limit int `json:"limit"` // The limit that was reached.
	Count int `json:"count"` // The current count the limit applies to; for recipients, it includes the requested ones.
}

type TemplateRenderedTooLongDetails struct {
	Length    int    `json:"length"`     // Length of the rendered text.
	Limit     int    `json:"limit"`      // Maximum message length.
	VariantID string `json:"variant_id"` // The variant whose rendered text is too long.
}

type AddBroadcastRecipientsInput struct {
	BroadcastID string `json:"-"` // The draft broadcast to add recipients to.
	// Up to 1000 recipients; a number the broadcast already has is a
	// duplicate (the first wins).
	Recipients []BroadcastRecipientInput `json:"recipients"`
}

// One recipient in an upload batch. Provide the phone number and, for
// template messages only, the parameter values for this recipient.
type BroadcastRecipientInput struct {
	To string `json:"to"` // The recipient's phone number.
	// The template's values for this recipient, by parameter name; required
	// for template content, not allowed for text content.
	Params map[string]TemplateParamValue `json:"params,omitzero"`
}

type AddBroadcastRecipientsOutput struct {
	Added      int `json:"added"`      // Recipients added.
	Duplicates int `json:"duplicates"` // Recipients skipped as duplicates.
}

type DeleteBroadcastRecipientInput struct {
	BroadcastID string `json:"-"` // The draft broadcast.
	RecipientID string `json:"-"` // The recipient to remove.
}

// Each action has its own input so the SDK emits one entry per route.
type ResumeBroadcastInput struct {
	BroadcastID string `json:"-"`
}

// Each action has its own input so the SDK emits one entry per route.
type StartBroadcastInput struct {
	BroadcastID string `json:"-"`
}

type PollChatMessagesInput struct {
	AgentID string `json:"-"` // The WhatsApp connection whose chat messages to list.
	// Return messages whose revision is above this one; 0 starts from the
	// beginning.
	AfterRev int64 `json:"-"`
	Limit    int   `json:"-"` // At most this many messages (default 100).
}

type PollChatMessagesOutput struct {
	// New, changed and merged messages in revision order; a merged copy is
	// a tombstone (id, rev, merged_into_id).
	Messages []ChatMessage `json:"messages"`
	AfterRev int64         `json:"after_rev"` // Poll again with this after_rev.
	HasMore  bool          `json:"has_more"`  // More messages are ready now.
}

// A message in a WhatsApp conversation. A duplicate is returned as a
// tombstone with only `id`, `rev` and `merged_into_id` set.
type ChatMessage struct {
	ID string `json:"id"` // Chat message ID.
	// Message revision. Pass it as `after_rev` when polling
	// `GET /v1/chat-messages` for later changes.
	Rev          int64      `json:"rev"`
	MergedIntoID *string    `json:"merged_into_id,omitzero"` // Set on a tombstone: the message this copy was merged into.
	AgentID      string     `json:"agent_id,omitzero"`       // The agent whose ledger holds the message; absent on a tombstone.
	ChatID       string     `json:"chat_id,omitzero"`        // The chat the message belongs to; absent on a tombstone.
	Sender       *ChatParty `json:"sender,omitzero"`         // The author; absent on a system record without a known actor.
	// remote: received; api: sent through this API (the message shares its id
	// with the send); device: sent from another device of the account;
	// unknown: sent by the account, but not provably through this API or from
	// another device. Absent on a tombstone.
	Origin  ChatMessageOrigin `json:"origin,omitzero"`
	Source  ChatMessageSource `json:"source,omitzero"`  // How the message entered the ledger; absent on a tombstone.
	WID     string            `json:"wid,omitzero"`     // The WhatsApp message ID; absent on a tombstone.
	Content *Content          `json:"content,omitzero"` // Absent once the message was deleted for everyone or disappeared.
	// The message's media, also the image of a text's link preview; absent
	// without one or once the content is gone.
	Media      *ChatMessageMedia `json:"media,omitzero"`
	QuotedID   *string           `json:"quoted_id,omitzero"`    // The chat message this one replies to.
	TargetID   *string           `json:"target_id,omitzero"`    // The chat message a poll vote refers to.
	SentAt     *time.Time        `json:"sent_at,omitzero"`      // When the message was sent, as WhatsApp reports it.
	EditedAt   *time.Time        `json:"edited_at,omitzero"`    // When the message was last edited.
	RevokedAt  *time.Time        `json:"revoked_at,omitzero"`   // When the message was deleted for everyone.
	ExpiresAt  *time.Time        `json:"expires_at,omitzero"`   // When a disappearing message's content goes away.
	IsViewOnce bool              `json:"is_view_once,omitzero"` // True for a view-once message; absent otherwise.
	Reactions  []ChatReaction    `json:"reactions,omitzero"`    // Current reactions, one per reacting user; absent when there are none.
	Receipt    *MessageReceipt   `json:"receipt,omitzero"`      // The receipt state of the account's own messages.
}

// A WhatsApp user as seen by the agent's account.
type ChatParty struct {
	ID           string `json:"id"`                     // WhatsApp user ID in this service.
	LID          string `json:"lid,omitzero"`           // The user's LID (privacy identity), "<digits>@lid"; absent when unknown.
	Phone        string `json:"phone,omitzero"`         // The user's phone JID, "<digits>@s.whatsapp.net"; absent when unknown.
	IsSelf       bool   `json:"is_self"`                // Whether this is the agent's own account.
	PushName     string `json:"push_name,omitzero"`     // The name the user set on WhatsApp; absent when unknown.
	BusinessName string `json:"business_name,omitzero"` // The user's WhatsApp Business name; absent when not a business or unknown.
}

type ChatMessageOrigin string

const (
	ChatMessageOriginRemote  ChatMessageOrigin = "remote"
	ChatMessageOriginDevice  ChatMessageOrigin = "device"
	ChatMessageOriginAPI     ChatMessageOrigin = "api"
	ChatMessageOriginUnknown ChatMessageOrigin = "unknown"
)

// Values returns the valid ChatMessageOrigin values.
func (ChatMessageOrigin) Values() []string {
	return []string{
		string(ChatMessageOriginRemote),
		string(ChatMessageOriginDevice),
		string(ChatMessageOriginAPI),
		string(ChatMessageOriginUnknown),
	}
}

// Validate reports whether e is a defined ChatMessageOrigin value.
func (e ChatMessageOrigin) Validate() error {
	switch e {
	case ChatMessageOriginRemote, ChatMessageOriginDevice, ChatMessageOriginAPI, ChatMessageOriginUnknown:
		return nil
	default:
		return errors.New("invalid ChatMessageOrigin: " + string(e))
	}
}

// String returns e as a plain string.
func (e ChatMessageOrigin) String() string {
	return string(e)
}

type ChatMessageSource string

const (
	ChatMessageSourceLive     ChatMessageSource = "live"
	ChatMessageSourceHistory  ChatMessageSource = "history"
	ChatMessageSourceOnDemand ChatMessageSource = "on_demand"
	ChatMessageSourceBackfill ChatMessageSource = "backfill"
)

// Values returns the valid ChatMessageSource values.
func (ChatMessageSource) Values() []string {
	return []string{
		string(ChatMessageSourceLive),
		string(ChatMessageSourceHistory),
		string(ChatMessageSourceOnDemand),
		string(ChatMessageSourceBackfill),
	}
}

// Validate reports whether e is a defined ChatMessageSource value.
func (e ChatMessageSource) Validate() error {
	switch e {
	case ChatMessageSourceLive, ChatMessageSourceHistory, ChatMessageSourceOnDemand, ChatMessageSourceBackfill:
		return nil
	default:
		return errors.New("invalid ChatMessageSource: " + string(e))
	}
}

// String returns e as a plain string.
func (e ChatMessageSource) String() string {
	return string(e)
}

// Content is the content of a WhatsApp message. Set `type` and include
// exactly the content member with that name. For example, `type` set to
// `text` requires a `text` member. Any type may include `context`.
type Content struct {
	Type        ContentType         `json:"type"`                 // The content type; it names the one member that carries the content.
	Text        *ContentText        `json:"text,omitzero"`        // The text message; present when `type` is `text`.
	Image       *ContentImage       `json:"image,omitzero"`       // The image; present when `type` is `image`.
	Video       *ContentVideo       `json:"video,omitzero"`       // The video; present when `type` is `video`.
	Audio       *ContentAudio       `json:"audio,omitzero"`       // The audio file or voice note; present when `type` is `audio`.
	Document    *ContentDocument    `json:"document,omitzero"`    // The document; present when `type` is `document`.
	Sticker     *ContentSticker     `json:"sticker,omitzero"`     // The sticker; present when `type` is `sticker`.
	Location    *ContentLocation    `json:"location,omitzero"`    // The shared location; present when `type` is `location`.
	Contacts    *ContentContacts    `json:"contacts,omitzero"`    // The shared contact cards; present when `type` is `contacts`.
	Poll        *ContentPoll        `json:"poll,omitzero"`        // The poll; present when `type` is `poll`.
	PollVote    *ContentPollVote    `json:"poll_vote,omitzero"`   // The poll vote; present when `type` is `poll_vote`.
	Interactive *ContentInteractive `json:"interactive,omitzero"` // The interactive message; present when `type` is `interactive`.
	// The reply to an interactive message; present when `type` is
	// `interactive_reply`.
	InteractiveReply *ContentInteractiveReply `json:"interactive_reply,omitzero"`
	System           *ContentSystem           `json:"system,omitzero"`      // The chat event; present when `type` is `system`.
	Call             *ContentCall             `json:"call,omitzero"`        // The missed call; present when `type` is `call`.
	Unavailable      *ContentUnavailable      `json:"unavailable,omitzero"` // Why the content is unavailable; present when `type` is `unavailable`.
	// Why the content is not represented; present when `type` is
	// `unsupported`.
	Unsupported *ContentUnsupported `json:"unsupported,omitzero"`
	// The quoted message, mentions and forwarding flag; absent when the
	// message has none of them.
	Context *ContentContext `json:"context,omitzero"`
}

// ContentType is the discriminator of Content. Each value is also the JSON
// name of the one member that carries the content.
type ContentType string

const (
	ContentTypeText             ContentType = "text"
	ContentTypeImage            ContentType = "image"
	ContentTypeVideo            ContentType = "video"
	ContentTypeAudio            ContentType = "audio"
	ContentTypeDocument         ContentType = "document"
	ContentTypeSticker          ContentType = "sticker"
	ContentTypeLocation         ContentType = "location"
	ContentTypeContacts         ContentType = "contacts"
	ContentTypePoll             ContentType = "poll"
	ContentTypePollVote         ContentType = "poll_vote"
	ContentTypeInteractive      ContentType = "interactive"
	ContentTypeInteractiveReply ContentType = "interactive_reply"
	ContentTypeSystem           ContentType = "system"
	ContentTypeCall             ContentType = "call"
	ContentTypeUnavailable      ContentType = "unavailable"
	ContentTypeUnsupported      ContentType = "unsupported"
)

// Values returns the valid ContentType values.
func (ContentType) Values() []string {
	return []string{
		string(ContentTypeText),
		string(ContentTypeImage),
		string(ContentTypeVideo),
		string(ContentTypeAudio),
		string(ContentTypeDocument),
		string(ContentTypeSticker),
		string(ContentTypeLocation),
		string(ContentTypeContacts),
		string(ContentTypePoll),
		string(ContentTypePollVote),
		string(ContentTypeInteractive),
		string(ContentTypeInteractiveReply),
		string(ContentTypeSystem),
		string(ContentTypeCall),
		string(ContentTypeUnavailable),
		string(ContentTypeUnsupported),
	}
}

// Validate reports whether e is a defined ContentType value.
func (e ContentType) Validate() error {
	switch e {
	case ContentTypeText, ContentTypeImage, ContentTypeVideo, ContentTypeAudio, ContentTypeDocument, ContentTypeSticker, ContentTypeLocation, ContentTypeContacts, ContentTypePoll, ContentTypePollVote, ContentTypeInteractive, ContentTypeInteractiveReply, ContentTypeSystem, ContentTypeCall, ContentTypeUnavailable, ContentTypeUnsupported:
		return nil
	default:
		return errors.New("invalid ContentType: " + string(e))
	}
}

// ContentText contains a plain or extended text message in `body`.
type ContentText struct {
	Body    string              `json:"body"`             // The message text.
	Preview *ContentLinkPreview `json:"preview,omitzero"` // The link preview WhatsApp attached; absent when there is none.
}

// ContentLinkPreview contains the link details WhatsApp attached to a text
// message. The preview omits the thumbnail.
type ContentLinkPreview struct {
	URL         string `json:"url,omitzero"`         // The previewed link; absent when WhatsApp sent none.
	Title       string `json:"title,omitzero"`       // The page title; absent when WhatsApp sent none.
	Description string `json:"description,omitzero"` // The page description; absent when WhatsApp sent none.
}

// ContentImage is an image with an optional `caption`.
type ContentImage struct {
	Caption string    `json:"caption,omitzero"` // The image caption; absent when there is none.
	Media   MediaMeta `json:"media"`            // The image file metadata.
}

// MediaMeta describes a media file with metadata such as its size or MIME type.
type MediaMeta struct {
	Mimetype string `json:"mimetype,omitzero"` // The MIME type, such as `image/jpeg`; absent when WhatsApp sent none.
	Size     uint64 `json:"size,omitzero"`     // File length in bytes before encryption; absent when unknown.
	// SHA-256 hash of the file before encryption, encoded as lowercase hex;
	// absent when unknown.
	SHA256          string `json:"sha256,omitzero"`
	FileName        string `json:"file_name,omitzero"`        // The original file name; absent when the sender supplied none.
	Width           uint32 `json:"width,omitzero"`            // Width in pixels of an image, video or sticker; absent when unknown.
	Height          uint32 `json:"height,omitzero"`           // Height in pixels of an image, video or sticker; absent when unknown.
	DurationSeconds uint32 `json:"duration_seconds,omitzero"` // Duration in seconds of a video or audio file; absent when unknown.
}

// ContentVideo is a video. `gif_playback` marks a GIF and `video_note` marks
// a round video note.
type ContentVideo struct {
	Caption     string    `json:"caption,omitzero"`      // The video caption; absent when there is none.
	Media       MediaMeta `json:"media"`                 // The video file metadata.
	GIFPlayback bool      `json:"gif_playback,omitzero"` // True when the video plays as a GIF; absent when false.
	VideoNote   bool      `json:"video_note,omitzero"`   // True when the video is a round video note; absent when false.
}

// ContentAudio is an audio file. `voice_note` marks a push-to-talk note.
type ContentAudio struct {
	Media     MediaMeta `json:"media"`               // The audio file metadata.
	VoiceNote bool      `json:"voice_note,omitzero"` // True when the audio is a push-to-talk voice note; absent when false.
}

// ContentDocument is a document with an optional `caption`. Its file name
// is available in `media.file_name` when supplied.
type ContentDocument struct {
	Caption   string    `json:"caption,omitzero"`    // The document caption; absent when there is none.
	Title     string    `json:"title,omitzero"`      // The document title; absent when the sender supplied none.
	PageCount uint32    `json:"page_count,omitzero"` // The number of pages; absent when unknown.
	Media     MediaMeta `json:"media"`               // The document file metadata.
}

// ContentSticker is a sticker, including Lottie stickers.
type ContentSticker struct {
	Media    MediaMeta `json:"media"`             // The sticker file metadata.
	Animated bool      `json:"animated,omitzero"` // True for an animated sticker; absent when false.
}

// ContentLocation is a shared location. When `live` is true, the coordinates
// represent the initial point of a live location.
type ContentLocation struct {
	Latitude  float64 `json:"latitude"`         // Latitude in degrees, from -90 to 90.
	Longitude float64 `json:"longitude"`        // Longitude in degrees, from -180 to 180.
	Name      string  `json:"name,omitzero"`    // The place name; absent when there is none.
	Address   string  `json:"address,omitzero"` // The place address; absent when there is none.
	URL       string  `json:"url,omitzero"`     // A link for the place; absent when there is none.
	Caption   string  `json:"caption,omitzero"` // The location caption; absent when there is none.
	// True when the location is the start of a live location; absent when
	// false.
	Live bool `json:"live,omitzero"`
}

// ContentContacts contains one or more shared contact cards in `contacts`.
type ContentContacts struct {
	Contacts []ContactCard `json:"contacts"` // The shared contact cards, 1 to 256.
}

// ContactCard is one shared contact.
type ContactCard struct {
	DisplayName string `json:"display_name,omitzero"` // The name shown for the contact; absent when the sender supplied none.
	VCard       string `json:"vcard"`                 // The contact as a vCard.
}

// ContentPoll is a poll. `selectable_count` limits the number of options a
// voter may select. Zero allows any number.
type ContentPoll struct {
	Question string   `json:"question"` // The poll question.
	Options  []string `json:"options"`  // The option labels, 1 to 64 distinct values.
	// The most options a voter may select; absent when any number is
	// allowed.
	SelectableCount uint32 `json:"selectable_count,omitzero"`
}

// ContentPollVote records a vote on the poll identified by `target`.
// `option_hashes` contains lowercase hexadecimal SHA-256 hashes of the
// selected option labels. An empty list clears the vote. A vote that could
// not be decrypted appears as `unavailable`, with the poll in `target`.
type ContentPollVote struct {
	Target MessageKey `json:"target"` // The poll this vote is for.
	// Lowercase hex SHA-256 hashes of the selected option labels, at most
	// 64; absent when the vote clears an earlier one.
	OptionHashes []string `json:"option_hashes,omitzero"`
}

// MessageKey identifies a WhatsApp message by `chat`, the original author
// in `sender`, and the WhatsApp message ID in `wid`. `sender.self` marks
// messages authored by the receiving account.
type MessageKey struct {
	Chat   ChatRef `json:"chat"`   // The chat the message belongs to.
	Sender Party   `json:"sender"` // The original author of the message.
	WID    string  `json:"wid"`    // The WhatsApp message ID, not a UUID.
}

// ChatRef identifies a chat from the receiving account's perspective. Set
// exactly one of `group_jid` (a group address ending in `@g.us`) and `user`
// (the direct counterpart, which can be the account itself in a notes chat).
// Announcement and community subgroups are supported. Community parents,
// broadcast lists, status, newsletters, and interop chats are excluded.
//
// When present, `send_jid` is the sending address. It must equal `group_jid`
// or match one of the JIDs in `user`, depending on the chat type.
type ChatRef struct {
	GroupJID string `json:"group_jid,omitzero"` // The group JID ending in `@g.us`; absent for a direct chat.
	User     *Party `json:"user,omitzero"`      // The direct counterpart; absent for a group chat.
	SendJID  string `json:"send_jid,omitzero"`  // The address messages to the chat are sent to; absent when unknown.
}

// Party identifies a WhatsApp user from the receiving account's perspective.
// Both aliases are device-less JIDs (`<digits>@<server>`). `lid` is required
// except for the account itself and a bot: a phone number can later belong to
// another person, so it never names one alone.
//
//   - `lid` is the canonical identity: server `lid`, or `hosted.lid` for a
//     Cloud-API-hosted business account (it behaves like a LID).
//   - `phone` is the non-LID alias: server `s.whatsapp.net`, `hosted` (a hosted
//     account's phone alias) or `bot` (Meta AI and other WhatsApp bots, which
//     have no LID).
//
// `self` marks the receiving account itself.
type Party struct {
	// The user's LID JID (`<digits>@lid` or `<digits>@hosted.lid`); absent
	// only for the account itself or a bot.
	LID string `json:"lid,omitzero"`
	// The user's phone JID (`<digits>@s.whatsapp.net`, `@hosted` or
	// `@bot`); absent when unknown.
	Phone string `json:"phone,omitzero"`
	// True when the party is the receiving account itself; absent when
	// false.
	Self bool `json:"self,omitzero"`
}

// ContentInteractive is a best-effort rendering of a buttons, list, template,
// interactive or highly structured message: its texts and its buttons (list
// rows included).
type ContentInteractive struct {
	Title   string          `json:"title,omitzero"`   // The message title; absent when there is none.
	Body    string          `json:"body,omitzero"`    // The message body; absent when there is none.
	Footer  string          `json:"footer,omitzero"`  // The message footer; absent when there is none.
	Buttons []ContentButton `json:"buttons,omitzero"` // The buttons and list rows, at most 64; absent when there are none.
}

// ContentButton is one button or list row. `id` is the reply identifier.
type ContentButton struct {
	// The WhatsApp reply identifier of the button, not a UUID; absent when
	// the message gave none.
	ID   string `json:"id,omitzero"`
	Text string `json:"text"` // The button or row label.
}

// ContentInteractiveReply is a reply to an interactive message, including
// buttons, lists, and templates. `selected_id` identifies the user's choice
// and `text` gives the text they saw. `context.quoted` identifies the
// original message.
type ContentInteractiveReply struct {
	// The WhatsApp reply identifier of the chosen button or row, not a
	// UUID; absent when WhatsApp sent none. At least one of `selected_id`
	// and `text` is present.
	SelectedID string `json:"selected_id,omitzero"`
	Text       string `json:"text,omitzero"` // The label the user saw; absent when WhatsApp sent none.
}

// ContentSystem describes a chat event, such as a group change. The message
// key's `sender` identifies the actor when WhatsApp reports one. `event`
// determines which fields have values.
//
//   - `ephemeral_changed` uses `ephemeral_seconds`. Zero disables the timer.
//   - `group_name_changed` uses `name` and `group_topic_changed` uses `topic`.
//     An empty topic indicates removal.
//   - `group_participants_*` uses `participants`, with at least one entry.
//   - `group_announce_changed` and `group_locked_changed` use `enabled`.
//   - `encryption_notice` uses no field.
//   - `block_changed` uses `is_blocked`.
//   - `unsupported` uses `stub_type` and optionally `stub_parameters`.
type ContentSystem struct {
	Event SystemEvent `json:"event"` // The kind of chat event; it determines which other fields are present.
	// The new disappearing-message timer in seconds for
	// `ephemeral_changed`; zero disables it. Absent for other events.
	EphemeralSeconds *uint32 `json:"ephemeral_seconds,omitzero"`
	Name             string  `json:"name,omitzero"` // The new group name for `group_name_changed`; absent for other events.
	// The new group topic for `group_topic_changed`; absent for other
	// events and when the topic was removed.
	Topic string `json:"topic,omitzero"`
	// The affected participants for `group_participants_*`, 1 to 1,024;
	// absent for other events.
	Participants []Party `json:"participants,omitzero"`
	// The new setting for `group_announce_changed` (only admins may send)
	// and `group_locked_changed` (only admins may edit group info); absent
	// for other events.
	Enabled   *bool `json:"enabled,omitzero"`
	IsBlocked *bool `json:"is_blocked,omitzero"` // The new block state for `block_changed`; absent for other events.
	// The WhatsApp stub type name, such as `CHANGE_EPHEMERAL_SETTING`, for
	// `unsupported`, at most 256 bytes; absent for other events.
	StubType string `json:"stub_type,omitzero"`
	// The stub's parameters in WhatsApp's order for `unsupported`, at most
	// 16; empty values are kept. Absent for other events and when WhatsApp
	// sent none.
	StubParameters []string `json:"stub_parameters,omitzero"`
}

// SystemEvent identifies the kind of system event that occurred in a chat.
type SystemEvent string

// ContentCall records an unanswered incoming call.
type ContentCall struct {
	CallID string `json:"call_id"`        // The WhatsApp call identifier, not a UUID.
	Video  bool   `json:"video,omitzero"` // True for a video call; absent for a voice call.
}

// ContentUnavailable indicates that message content is unavailable. When
// known, `expected_type` names the format, such as `image` for a view-once
// photo. If a poll vote could not be decrypted, `target` identifies the poll.
type ContentUnavailable struct {
	Reason       UnavailableReason `json:"reason"`                 // Why the content is unavailable.
	ExpectedType ContentType       `json:"expected_type,omitzero"` // The content type the message would have had; absent when unknown.
	Target       *MessageKey       `json:"target,omitzero"`        // The poll of a vote that could not be decrypted; absent otherwise.
}

// UnavailableReason explains why a message's content is unavailable.
type UnavailableReason string

// ContentUnsupported indicates that a message's content could not be
// represented. Read `reason` for the cause.
type ContentUnsupported struct {
	// The WhatsApp protocol field that carried the content; absent when no
	// known field was set.
	ProtoField string `json:"proto_field,omitzero"`
	// The protocol field number of `proto_field`; absent when no known
	// field was set.
	FieldNumber int32             `json:"field_number,omitzero"`
	Reason      UnsupportedReason `json:"reason"` // Why the content is not represented.
}

// UnsupportedReason explains why a message's content could not be represented.
type UnsupportedReason string

// ContentContext is the context shared by every content type: the quoted
// message, mentions, whether the message was forwarded and the ad or post it
// came from.
type ContentContext struct {
	Quoted    *MessageKey      `json:"quoted,omitzero"`    // The message this one quotes; absent when it quotes none.
	Mentions  []Party          `json:"mentions,omitzero"`  // The mentioned users, at most 1,024; absent when there are none.
	Forwarded bool             `json:"forwarded,omitzero"` // True when the message was forwarded; absent when false.
	Referral  *ContentReferral `json:"referral,omitzero"`  // The ad or post the message came from; absent when there is none.
}

// ContentReferral describes the ad or post a message came from, such as a
// click-to-WhatsApp ad. Its texts are written by whoever ran the ad, and its
// links are never fetched automatically. The sender's client supplies every
// field, so a referral is the sender's claim, not proof of an ad or a
// click. Each text and link is the sender's value, cut only to its byte
// bound; a link is not checked to be a URL, so a consumer judges it before
// use.
type ContentReferral struct {
	// The kind of source, such as `ad` or `post`, as WhatsApp sent it;
	// absent when WhatsApp sent none.
	SourceType string `json:"source_type,omitzero"`
	// The WhatsApp identifier of the source, not a UUID; absent when
	// WhatsApp sent none.
	SourceID string `json:"source_id,omitzero"`
	// The app the source ran in, such as `facebook`; absent when WhatsApp
	// sent none.
	SourceApp    string            `json:"source_app,omitzero"`
	SourceURL    string            `json:"source_url,omitzero"`    // A link to the source; absent when WhatsApp sent none.
	Title        string            `json:"title,omitzero"`         // The source's title; absent when there is none.
	Body         string            `json:"body,omitzero"`          // The source's text; absent when there is none.
	MediaType    ReferralMediaType `json:"media_type,omitzero"`    // The type of the source's preview media; absent when it has none.
	MediaURL     string            `json:"media_url,omitzero"`     // A link to the source's preview media; absent when there is none.
	ThumbnailURL string            `json:"thumbnail_url,omitzero"` // A link to the preview media's thumbnail; absent when there is none.
}

// ReferralMediaType is the kind of a referral's preview media.
type ReferralMediaType string

// Status of a message's media file. Status changes do not change the
// message revision. To check the latest status, read the message again
// or repeat the fetch with the same `Idempotency-Key`.
type ChatMessageMedia struct {
	MediaID string `json:"media_id"` // The media of the message.
	// available: not fetched; requested: the fetch is running; stored: the
	// file is ready to read; failed: fetch it again; unavailable or purging:
	// it can no longer be fetched.
	Status MessageMediaStatus `json:"status"`
	// The media's last stored file, kept while a newer fetch runs or after it
	// failed. Read it with files.read, which needs storage.file.read; storage
	// decides who may read it, and it may since have been removed.
	FileID *string `json:"file_id,omitzero"`
}

type MessageMediaStatus string

const (
	MessageMediaStatusAvailable   MessageMediaStatus = "available"
	MessageMediaStatusRequested   MessageMediaStatus = "requested"
	MessageMediaStatusStored      MessageMediaStatus = "stored"
	MessageMediaStatusFailed      MessageMediaStatus = "failed"
	MessageMediaStatusUnavailable MessageMediaStatus = "unavailable"
	MessageMediaStatusPurging     MessageMediaStatus = "purging"
)

// Values returns the valid MessageMediaStatus values.
func (MessageMediaStatus) Values() []string {
	return []string{
		string(MessageMediaStatusAvailable),
		string(MessageMediaStatusRequested),
		string(MessageMediaStatusStored),
		string(MessageMediaStatusFailed),
		string(MessageMediaStatusUnavailable),
		string(MessageMediaStatusPurging),
	}
}

// String returns e as a plain string.
func (e MessageMediaStatus) String() string {
	return string(e)
}

// A user's current reaction to a chat message.
type ChatReaction struct {
	UserID    string    `json:"user_id"`    // The reacting WhatsApp user.
	Emoji     string    `json:"emoji"`      // The reaction emoji.
	ReactedAt time.Time `json:"reacted_at"` // When the user reacted.
}

// WhatsApp delivery and read status for a sent message. Receipts are best
// effort: recipients who disable read receipts never report a read.
type MessageReceipt struct {
	Status      MessageReceiptStatus `json:"status"`                // The highest receipt level reported.
	SentAt      *time.Time           `json:"sent_at,omitzero"`      // When WhatsApp accepted the message.
	DeliveredAt *time.Time           `json:"delivered_at,omitzero"` // When the recipient's device reported delivery.
	ReadAt      *time.Time           `json:"read_at,omitzero"`      // When the recipient reported reading it.
	PlayedAt    *time.Time           `json:"played_at,omitzero"`    // When the recipient played a voice or video note.
}

// How far WhatsApp confirmed a sent message.
type MessageReceiptStatus string

const (
	MessageReceiptStatusPending   MessageReceiptStatus = "pending"
	MessageReceiptStatusSent      MessageReceiptStatus = "sent"
	MessageReceiptStatusDelivered MessageReceiptStatus = "delivered"
	MessageReceiptStatusRead      MessageReceiptStatus = "read"
	MessageReceiptStatusPlayed    MessageReceiptStatus = "played"
)

// Values returns the valid MessageReceiptStatus values.
func (MessageReceiptStatus) Values() []string {
	return []string{
		string(MessageReceiptStatusPending),
		string(MessageReceiptStatusSent),
		string(MessageReceiptStatusDelivered),
		string(MessageReceiptStatusRead),
		string(MessageReceiptStatusPlayed),
	}
}

// Validate reports whether e is a defined MessageReceiptStatus value.
func (e MessageReceiptStatus) Validate() error {
	switch e {
	case MessageReceiptStatusPending, MessageReceiptStatusSent, MessageReceiptStatusDelivered, MessageReceiptStatusRead, MessageReceiptStatusPlayed:
		return nil
	default:
		return errors.New("invalid MessageReceiptStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e MessageReceiptStatus) String() string {
	return string(e)
}

type FetchChatMessageInput struct {
	ID string `json:"-"` // The chat message to read.
}

type FetchChatMessageOutput struct {
	Message *ChatMessage `json:"message,omitzero"` // The chat message.
}

type GroupInboxOffDetails struct {
	ChatID string           `json:"chat_id"` // The ID of the group chat whose inbox is disabled.
	Level  GroupInboxSource `json:"level"`   // The level that disables the inbox for this chat (agent, outlet or organization).
}

type GroupInboxSource string

const (
	GroupInboxSourceAgent        GroupInboxSource = "agent"
	GroupInboxSourceOutlet       GroupInboxSource = "outlet"
	GroupInboxSourceOrganization GroupInboxSource = "organization"
	GroupInboxSourceDefault      GroupInboxSource = "default"
)

// Values returns the valid GroupInboxSource values.
func (GroupInboxSource) Values() []string {
	return []string{
		string(GroupInboxSourceAgent),
		string(GroupInboxSourceOutlet),
		string(GroupInboxSourceOrganization),
		string(GroupInboxSourceDefault),
	}
}

// Validate reports whether e is a defined GroupInboxSource value.
func (e GroupInboxSource) Validate() error {
	switch e {
	case GroupInboxSourceAgent, GroupInboxSourceOutlet, GroupInboxSourceOrganization, GroupInboxSourceDefault:
		return nil
	default:
		return errors.New("invalid GroupInboxSource: " + string(e))
	}
}

// String returns e as a plain string.
func (e GroupInboxSource) String() string {
	return string(e)
}

type FetchChatMessageMediaInput struct {
	MessageID string `json:"-"` // The chat message whose media to fetch.
}

type FetchChatMessageMediaOutput struct {
	MessageID string            `json:"message_id"`     // The chat message.
	Media     *ChatMessageMedia `json:"media,omitzero"` // The media's current state.
}

type FetchChatsInput struct {
	AgentID string `json:"-"` // The agent whose chats to list.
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
}

type FetchChatsOutput struct {
	Chats ListPageChat `json:"chats"` // Page of the agent's chats.
}

// One page of a list, selected by page number or by cursor.
type ListPageChat struct {
	Data     []Chat `json:"data"`      // Items of this page; never null.
	PageSize int    `json:"page_size"` // Effective page size after defaults and clamping.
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

// A WhatsApp conversation on the agent's account.
type Chat struct {
	Group            *ChatGroup `json:"group,omitzero"`           // Group details and inbox settings. Absent for direct chats.
	ID               string     `json:"id"`                       // Chat ID.
	AgentID          string     `json:"agent_id"`                 // The agent whose chat this is.
	Type             ChatType   `json:"type"`                     // Direct or group chat.
	User             *ChatParty `json:"user,omitzero"`            // The direct counterpart; absent for a group.
	GroupJID         string     `json:"group_jid,omitzero"`       // The group JID, "<id>@g.us"; absent for a direct chat.
	Name             string     `json:"name,omitzero"`            // The group subject; absent for a direct chat or an unnamed group.
	EphemeralSeconds uint32     `json:"ephemeral_seconds"`        // The disappearing-message timer, in seconds; 0 when off.
	LastMessageAt    *time.Time `json:"last_message_at,omitzero"` // When the chat's latest message was sent; absent before any message.
	// Set when this chat was found to be the same conversation as another;
	// read that chat instead.
	MergedIntoID *string   `json:"merged_into_id,omitzero"`
	CreateAt     time.Time `json:"create_at"` // When the chat was first seen.
	UpdateAt     time.Time `json:"update_at"` // When the chat last changed.
}

type ChatGroup struct {
	Description    string          `json:"description,omitzero"`      // The group's WhatsApp description. Absent when empty or unknown.
	IsAnnounceOnly *bool           `json:"is_announce_only,omitzero"` // Whether only admins can send messages. Absent when unknown.
	IsLocked       *bool           `json:"is_locked,omitzero"`        // Whether only admins can edit group information. Absent when unknown.
	Membership     GroupMembership `json:"membership,omitzero"`       // The agent account's membership status. Absent before the first group sync.
	Role           GroupRole       `json:"role,omitzero"`             // The agent account's role in the group. Absent when the account has left or its role is unknown.
	CommunityJID   string          `json:"community_jid,omitzero"`    // The WhatsApp JID of the parent community. Absent when the group has no known parent community.
	CreateAt       *time.Time      `json:"create_at,omitzero"`        // When the group was created on WhatsApp. Absent when WhatsApp supplies no creation time.
	SyncedAt       *time.Time      `json:"synced_at,omitzero"`        // When the service last synced the group. Absent before the first sync.
	Inbox          GroupInbox      `json:"inbox"`                     // The effective group inbox setting and its source, even before the first group sync.
}

type GroupMembership string

const (
	GroupMembershipJoined GroupMembership = "joined"
	GroupMembershipLeft   GroupMembership = "left"
)

// Values returns the valid GroupMembership values.
func (GroupMembership) Values() []string {
	return []string{
		string(GroupMembershipJoined),
		string(GroupMembershipLeft),
	}
}

// Validate reports whether e is a defined GroupMembership value.
func (e GroupMembership) Validate() error {
	switch e {
	case GroupMembershipJoined, GroupMembershipLeft:
		return nil
	default:
		return errors.New("invalid GroupMembership: " + string(e))
	}
}

// String returns e as a plain string.
func (e GroupMembership) String() string {
	return string(e)
}

type GroupRole string

const (
	GroupRoleMember     GroupRole = "member"
	GroupRoleAdmin      GroupRole = "admin"
	GroupRoleSuperadmin GroupRole = "superadmin"
)

// Values returns the valid GroupRole values.
func (GroupRole) Values() []string {
	return []string{
		string(GroupRoleMember),
		string(GroupRoleAdmin),
		string(GroupRoleSuperadmin),
	}
}

// Validate reports whether e is a defined GroupRole value.
func (e GroupRole) Validate() error {
	switch e {
	case GroupRoleMember, GroupRoleAdmin, GroupRoleSuperadmin:
		return nil
	default:
		return errors.New("invalid GroupRole: " + string(e))
	}
}

// String returns e as a plain string.
func (e GroupRole) String() string {
	return string(e)
}

type GroupInbox struct {
	IsEnabled bool             `json:"is_enabled"` // Whether the inbox records group messages.
	Source    GroupInboxSource `json:"source"`     // The level that sets the effective value, or default when no level overrides it.
}

type ChatType string

const (
	ChatTypeDirect ChatType = "direct"
	ChatTypeGroup  ChatType = "group"
)

// Values returns the valid ChatType values.
func (ChatType) Values() []string {
	return []string{
		string(ChatTypeDirect),
		string(ChatTypeGroup),
	}
}

// Validate reports whether e is a defined ChatType value.
func (e ChatType) Validate() error {
	switch e {
	case ChatTypeDirect, ChatTypeGroup:
		return nil
	default:
		return errors.New("invalid ChatType: " + string(e))
	}
}

// String returns e as a plain string.
func (e ChatType) String() string {
	return string(e)
}

type ChatNotFoundDetails struct {
	ChatID string `json:"chat_id"` // The chat that was not found.
}

type ChatPathInput struct {
	ChatID string `json:"-"` // The chat.
}

type FetchChatOutput struct {
	Chat *Chat `json:"chat,omitzero"` // The chat.
}

type FetchChatMembersInput struct {
	ChatID string `json:"-"` // The chat whose members to list.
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
}

type FetchChatMembersOutput struct {
	Members ListPageChatMember `json:"members"` // Page of the chat's members.
}

// One page of a list, selected by page number or by cursor.
type ListPageChatMember struct {
	Data     []ChatMember `json:"data"`      // Items of this page; never null.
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

type ChatMember struct {
	ID       string    `json:"id"`                 // The ID of this membership in the group.
	UserID   *string   `json:"user_id,omitzero"`   // The WhatsApp user ID that appears as sender.id on messages. Absent when no user matches the member's LID.
	LID      string    `json:"lid,omitzero"`       // The member's WhatsApp privacy ID (LID). Absent when WhatsApp supplies only a phone JID.
	Phone    string    `json:"phone,omitzero"`     // The member's WhatsApp phone JID. Absent when WhatsApp supplies only a LID.
	PushName string    `json:"push_name,omitzero"` // The name the member sets on WhatsApp. Absent when unknown.
	Role     GroupRole `json:"role"`               // The member's role in the group.
	IsSelf   bool      `json:"is_self"`            // Whether the member is the agent's own WhatsApp account.
}

type FetchChatMessagesInput struct {
	ChatID string `json:"-"` // The chat whose messages to list.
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
}

type FetchChatMessagesOutput struct {
	Messages ListPageChatMessage `json:"messages"` // Page of the chat's messages.
}

// One page of a list, selected by page number or by cursor.
type ListPageChatMessage struct {
	Data     []ChatMessage `json:"data"`      // Items of this page; never null.
	PageSize int           `json:"page_size"` // Effective page size after defaults and clamping.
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

type ChatOperationNotAllowedDetails struct {
	ChatID string               `json:"chat_id"` // The chat the operation names.
	Reason ChatOperationRefusal `json:"reason"`  // Why the operation is refused.
}

// Why an operation on a chat is refused.
type ChatOperationRefusal string

const (
	ChatOperationRefusalNotMember     ChatOperationRefusal = "not_member"
	ChatOperationRefusalAnnounceOnly  ChatOperationRefusal = "announce_only"
	ChatOperationRefusalNoMessages    ChatOperationRefusal = "no_messages"
	ChatOperationRefusalPhoneInactive ChatOperationRefusal = "phone_inactive"
	ChatOperationRefusalUnaddressable ChatOperationRefusal = "unaddressable"
)

// Values returns the valid ChatOperationRefusal values.
func (ChatOperationRefusal) Values() []string {
	return []string{
		string(ChatOperationRefusalNotMember),
		string(ChatOperationRefusalAnnounceOnly),
		string(ChatOperationRefusalNoMessages),
		string(ChatOperationRefusalPhoneInactive),
		string(ChatOperationRefusalUnaddressable),
	}
}

// Validate reports whether e is a defined ChatOperationRefusal value.
func (e ChatOperationRefusal) Validate() error {
	switch e {
	case ChatOperationRefusalNotMember, ChatOperationRefusalAnnounceOnly, ChatOperationRefusalNoMessages, ChatOperationRefusalPhoneInactive, ChatOperationRefusalUnaddressable:
		return nil
	default:
		return errors.New("invalid ChatOperationRefusal: " + string(e))
	}
}

// String returns e as a plain string.
func (e ChatOperationRefusal) String() string {
	return string(e)
}

type GroupRequestLimitDetails struct {
	Limit     int `json:"limit"`     // Maximum number of members, creates or renames in 24 hours.
	Used      int `json:"used"`      // Units accepted during the previous 24 hours.
	Requested int `json:"requested"` // Units this request would consume.
}

type CreateGroupRequestInput struct {
	Type                 GroupRequestType `json:"type"`                            // Operation to perform. Supply only the matching object.
	Create               *GroupCreate     `json:"create,omitzero"`                 // Agent, name and initial members for a new group.
	AddMembers           *GroupAddMembers `json:"add_members,omitzero"`            // Members to add to an existing group.
	Rename               *GroupRename     `json:"rename,omitzero"`                 // New name for an existing group.
	ExpectedReviewDigest string           `json:"expected_review_digest,omitzero"` // Digest returned by preview. If supplied, changed facts prevent the write.
}

type GroupRequestType string

const (
	GroupRequestTypeCreate     GroupRequestType = "create"
	GroupRequestTypeAddMembers GroupRequestType = "add_members"
	GroupRequestTypeRename     GroupRequestType = "rename"
)

// Values returns the valid GroupRequestType values.
func (GroupRequestType) Values() []string {
	return []string{
		string(GroupRequestTypeCreate),
		string(GroupRequestTypeAddMembers),
		string(GroupRequestTypeRename),
	}
}

// Validate reports whether e is a defined GroupRequestType value.
func (e GroupRequestType) Validate() error {
	switch e {
	case GroupRequestTypeCreate, GroupRequestTypeAddMembers, GroupRequestTypeRename:
		return nil
	default:
		return errors.New("invalid GroupRequestType: " + string(e))
	}
}

// String returns e as a plain string.
func (e GroupRequestType) String() string {
	return string(e)
}

type GroupCreate struct {
	AgentID string   `json:"agent_id"` // Agent that will create the group.
	Name    string   `json:"name"`     // Group name, 1 to 25 characters after trimming.
	Members []string `json:"members"`  // One to 20 distinct E.164 numbers, excluding the agent's own number.
}

type GroupAddMembers struct {
	ChatID  string   `json:"chat_id"` // Existing group to receive the members.
	Members []string `json:"members"` // One to 20 distinct E.164 numbers, excluding the agent's own number.
}

type GroupRename struct {
	ChatID string `json:"chat_id"` // Existing group to rename.
	Name   string `json:"name"`    // New name, 1 to 25 characters after trimming.
}

type CreateGroupRequestOutput struct {
	GroupRequest GroupRequestReceipt `json:"group_request"` // Current acknowledgment, including on replay.
}

type GroupRequestReceipt struct {
	ID     string             `json:"id"`     // Request ID to use when polling for the result.
	Status GroupRequestStatus `json:"status"` // Current status. Poll while pending. After unknown, check chats first. A new key can create a duplicate group.
}

type GroupRequestStatus string

const (
	GroupRequestStatusPending   GroupRequestStatus = "pending"
	GroupRequestStatusCompleted GroupRequestStatus = "completed"
	GroupRequestStatusFailed    GroupRequestStatus = "failed"
	GroupRequestStatusUnknown   GroupRequestStatus = "unknown"
)

// Values returns the valid GroupRequestStatus values.
func (GroupRequestStatus) Values() []string {
	return []string{
		string(GroupRequestStatusPending),
		string(GroupRequestStatusCompleted),
		string(GroupRequestStatusFailed),
		string(GroupRequestStatusUnknown),
	}
}

// Validate reports whether e is a defined GroupRequestStatus value.
func (e GroupRequestStatus) Validate() error {
	switch e {
	case GroupRequestStatusPending, GroupRequestStatusCompleted, GroupRequestStatusFailed, GroupRequestStatusUnknown:
		return nil
	default:
		return errors.New("invalid GroupRequestStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e GroupRequestStatus) String() string {
	return string(e)
}

type GetGroupRequestInput struct {
	GroupRequestID string `json:"-"` // Request ID returned by the write.
}

type GetGroupRequestOutput struct {
	GroupRequest GroupRequest `json:"group_request"` // The requested change and its latest outcome.
}

type GroupRequest struct {
	ID      string           `json:"id"`               // ID returned when the request was accepted.
	AgentID string           `json:"agent_id"`         // Agent that received the request.
	Type    GroupRequestType `json:"type"`             // Operation requested on the group.
	ChatID  *string          `json:"chat_id,omitzero"` // Target chat. For a create, available only after confirmed success.
	Name    string           `json:"name,omitzero"`    // Requested group name. Read the chat for its current name.
	// Poll while pending. Completed means WhatsApp accepted the operation, even if no member joined.
	// Failed means nothing changed. Unknown may still settle. Check the app or list the agent's chats before trying again. A new key can create a duplicate group.
	Status   GroupRequestStatus   `json:"status"`
	Error    *GroupRequestError   `json:"error,omitzero"` // Reason the request failed or could not be confirmed.
	Members  []GroupRequestMember `json:"members"`        // Individual outcomes in request order. Empty for a rename.
	CreateAt time.Time            `json:"create_at"`      // Time the service accepted this request.
	UpdateAt time.Time            `json:"update_at"`      // Time of the last request update.
}

type GroupRequestError struct {
	Code         string `json:"code"`                   // Stable reason code. New codes may appear.
	Detail       string `json:"detail"`                 // Explanation of the outcome.
	ProviderCode int    `json:"provider_code,omitzero"` // Numeric refusal returned by WhatsApp, when supplied.
}

type GroupRequestMember struct {
	Phone  string             `json:"phone"`          // Requested phone number in compact E.164 form.
	Status GroupMemberStatus  `json:"status"`         // Whether the member was added. Unknown means there is no confirmation for this number.
	Error  *GroupRequestError `json:"error,omitzero"` // Reason the member was skipped, refused or unconfirmed.
}

type GroupMemberStatus string

const (
	GroupMemberStatusPending  GroupMemberStatus = "pending"
	GroupMemberStatusAdded    GroupMemberStatus = "added"
	GroupMemberStatusNotAdded GroupMemberStatus = "not_added"
	GroupMemberStatusUnknown  GroupMemberStatus = "unknown"
)

// Values returns the valid GroupMemberStatus values.
func (GroupMemberStatus) Values() []string {
	return []string{
		string(GroupMemberStatusPending),
		string(GroupMemberStatusAdded),
		string(GroupMemberStatusNotAdded),
		string(GroupMemberStatusUnknown),
	}
}

// Validate reports whether e is a defined GroupMemberStatus value.
func (e GroupMemberStatus) Validate() error {
	switch e {
	case GroupMemberStatusPending, GroupMemberStatusAdded, GroupMemberStatusNotAdded, GroupMemberStatusUnknown:
		return nil
	default:
		return errors.New("invalid GroupMemberStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e GroupMemberStatus) String() string {
	return string(e)
}

type PreviewCreateGroupRequestInput struct {
	Type       GroupRequestType `json:"type"`                 // Operation to perform. Supply only the matching object.
	Create     *GroupCreate     `json:"create,omitzero"`      // Agent, name and initial members for a new group.
	AddMembers *GroupAddMembers `json:"add_members,omitzero"` // Members to add to an existing group.
	Rename     *GroupRename     `json:"rename,omitzero"`      // New name for an existing group.
}

type PreviewCreateGroupRequestOutput struct {
	Review      GroupRequestReview      `json:"review"`       // Facts to confirm before performing the operation.
	Labels      GroupRequestLabels      `json:"labels"`       // Display labels excluded from the digest.
	WriteInputs GroupRequestWriteInputs `json:"write_inputs"` // Additional fields to include with the confirmed write.
}

type GroupRequestReview struct {
	Type    GroupRequestType    `json:"type"`             // Operation that will run on the account.
	AgentID string              `json:"agent_id"`         // Agent that will perform the operation.
	ChatID  string              `json:"chat_id,omitzero"` // Existing group for an add or rename.
	Members []GroupMemberReview `json:"members"`          // Requested numbers and their eligibility. Empty for a rename.
}

type GroupMemberReview struct {
	Phone        string `json:"phone"`         // Requested phone number in compact E.164 form.
	IsSuppressed bool   `json:"is_suppressed"` // True when the organization blocks contact with this number. The agent will skip it.
}

type GroupRequestLabels struct {
	AgentName     string `json:"agent_name"`              // Display name of the agent.
	ChatName      string `json:"chat_name,omitzero"`      // Current group name when known.
	RequestedName string `json:"requested_name,omitzero"` // Name requested for a create or rename.
}

type GroupRequestWriteInputs struct {
	ExpectedReviewDigest string `json:"expected_review_digest"` // Pass this digest with the write to require the reviewed facts.
}

type FetchMessageTemplatesInput struct {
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
	Name   string `json:"-"` // Only templates whose name starts with this prefix.
}

type FetchMessageTemplatesOutput struct {
	Templates ListPageMessageTemplate `json:"templates"` // Page of message templates.
}

// One page of a list, selected by page number or by cursor.
type ListPageMessageTemplate struct {
	Data     []MessageTemplate `json:"data"`      // Items of this page; never null.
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

type MessageTemplate struct {
	ID             string            `json:"id"`              // Template ID.
	OrganizationID string            `json:"organization_id"` // Organization that owns the template.
	Name           string            `json:"name"`            // Template name.
	Description    string            `json:"description"`     // Free-text description; empty when none.
	Locale         TemplateLocale    `json:"locale"`          // Locale used to format money, date and datetime values.
	Timezone       string            `json:"timezone"`        // IANA timezone that date and datetime values render in.
	Params         []TemplateParam   `json:"params"`          // The parameters each send supplies.
	Variants       []TemplateVariant `json:"variants"`        // The text variants; each send uses one enabled variant.
	CreateAt       time.Time         `json:"create_at"`       // When the template was created.
	UpdateAt       time.Time         `json:"update_at"`       // When the template was last changed.
}

type TemplateLocale string

const (
	TemplateLocaleEn     TemplateLocale = "en"
	TemplateLocaleMs     TemplateLocale = "ms"
	TemplateLocaleZhHans TemplateLocale = "zh-Hans"
	TemplateLocaleZhHant TemplateLocale = "zh-Hant"
)

// Values returns the valid TemplateLocale values.
func (TemplateLocale) Values() []string {
	return []string{
		string(TemplateLocaleEn),
		string(TemplateLocaleMs),
		string(TemplateLocaleZhHans),
		string(TemplateLocaleZhHant),
	}
}

// Validate reports whether e is a defined TemplateLocale value.
func (e TemplateLocale) Validate() error {
	switch e {
	case TemplateLocaleEn, TemplateLocaleMs, TemplateLocaleZhHans, TemplateLocaleZhHant:
		return nil
	default:
		return errors.New("invalid TemplateLocale: " + string(e))
	}
}

// String returns e as a plain string.
func (e TemplateLocale) String() string {
	return string(e)
}

type TemplateParam struct {
	Name string            `json:"name"` // Parameter name, referenced as {{name}} in variant texts.
	Kind TemplateParamKind `json:"kind"` // Value kind each send supplies for the parameter.
}

// One version of the text in a message template.
type TemplateVariant struct {
	ID        string `json:"id"`         // Variant ID.
	Text      string `json:"text"`       // Variant text with {{name}} parameter placeholders.
	IsEnabled bool   `json:"is_enabled"` // Whether the variant is used for sends.
}

type TemplateLimitReachedDetails struct {
	Limit int `json:"limit"` // Maximum message templates allowed for the organization.
}

type CreateMessageTemplateInput struct {
	Name        string                 `json:"name"`                 // Template name, at most 64 characters.
	Description string                 `json:"description,omitzero"` // Free-text description, at most 255 characters.
	Locale      TemplateLocale         `json:"locale"`               // Locale used to format money, date and datetime values.
	Timezone    string                 `json:"timezone"`             // IANA timezone that date and datetime values render in.
	Params      []TemplateParam        `json:"params"`               // The parameters each send supplies, at most 20.
	Variants    []TemplateVariantInput `json:"variants"`             // The text variants, at most 20; at least one must be enabled.
}

type TemplateVariantInput struct {
	// The variant's ID, a UUID unique among the organization's template
	// variants; omit it to have one assigned.
	ID        *string `json:"id,omitzero"`
	Text      string  `json:"text"`       // Variant text with {{name}} parameter placeholders.
	IsEnabled bool    `json:"is_enabled"` // Whether the variant is used for sends.
}

type MessageTemplateOutput struct {
	Template *MessageTemplate `json:"template,omitzero"` // The message template.
}

type DeleteMessageTemplateInput struct {
	TemplateID string `json:"-"` // The message template to delete.
}

type FetchMessageTemplateInput struct {
	TemplateID string `json:"-"` // The message template to read.
}

type ReplaceMessageTemplateInput struct {
	TemplateID  string          `json:"-"`                    // The message template to replace.
	Name        string          `json:"name"`                 // Template name, at most 64 characters.
	Description string          `json:"description,omitzero"` // Free-text description, at most 255 characters.
	Locale      TemplateLocale  `json:"locale"`               // Locale used to format money, date and datetime values.
	Timezone    string          `json:"timezone"`             // IANA timezone that date and datetime values render in.
	Params      []TemplateParam `json:"params"`               // The parameters each send supplies, at most 20.
	// The complete set of text variants, at most 20; at least one must be
	// enabled. Variants absent from the list are removed.
	Variants []ReplaceTemplateVariantInput `json:"variants"`
}

type ReplaceTemplateVariantInput struct {
	// The variant's ID: an existing variant's ID keeps that variant; a new
	// UUID you generate adds one. IDs of another template's variants are
	// rejected.
	ID        string `json:"id"`
	Text      string `json:"text"`       // Variant text with {{name}} parameter placeholders.
	IsEnabled bool   `json:"is_enabled"` // Whether the variant is used for sends.
}

type PreviewMessageTemplateInput struct {
	TemplateID string                        `json:"-"`      // The message template to render.
	Params     map[string]TemplateParamValue `json:"params"` // A value for every template parameter, by parameter name.
}

type PreviewMessageTemplateOutput struct {
	Variants []RenderedTemplateVariant `json:"variants"` // Every variant rendered with the given values.
}

type RenderedTemplateVariant struct {
	VariantID string `json:"variant_id"` // The template variant rendered.
	IsEnabled bool   `json:"is_enabled"` // Whether the variant is used for sends.
	Text      string `json:"text"`       // The rendered message text.
	Length    int    `json:"length"`     // Length of the rendered text, in characters.
	// Whether the rendered variant exceeds the message length limit, even
	// when the variant is disabled.
	IsTooLong bool `json:"is_too_long"`
}

type FetchMessagesInput struct {
	OutletID *string `json:"-"` // Only messages sent by agents of this outlet.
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
	SortBy      string        `json:"-"`
	AgentID     string        `json:"-"` // Only messages sent by this agent.
	Status      MessageStatus `json:"-"` // Only messages in this status.
	To          string        `json:"-"` // Only messages to this phone number.
	From        string        `json:"-"` // Only messages from this sender phone number.
	CreateAtGTE *time.Time    `json:"-"` // Only messages accepted at or after this time.
	CreateAtLTE *time.Time    `json:"-"` // Only messages accepted at or before this time.
}

// The sending status of a WhatsApp message.
type MessageStatus string

const (
	MessageStatusPending   MessageStatus = "pending"
	MessageStatusDelivered MessageStatus = "delivered"
	MessageStatusCancelled MessageStatus = "cancelled"
	MessageStatusError     MessageStatus = "error"
	MessageStatusExpired   MessageStatus = "expired"
)

// Values returns the valid MessageStatus values.
func (MessageStatus) Values() []string {
	return []string{
		string(MessageStatusPending),
		string(MessageStatusDelivered),
		string(MessageStatusCancelled),
		string(MessageStatusError),
		string(MessageStatusExpired),
	}
}

// Validate reports whether e is a defined MessageStatus value.
func (e MessageStatus) Validate() error {
	switch e {
	case MessageStatusPending, MessageStatusDelivered, MessageStatusCancelled, MessageStatusError, MessageStatusExpired:
		return nil
	default:
		return errors.New("invalid MessageStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e MessageStatus) String() string {
	return string(e)
}

type FetchMessagesOutput struct {
	Messages ListPageMessage `json:"messages"` // Page of sent messages.
}

// One page of a list, selected by page number or by cursor.
type ListPageMessage struct {
	Data     []Message `json:"data"`      // Items of this page; never null.
	PageSize int       `json:"page_size"` // Effective page size after defaults and clamping.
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

type Message struct {
	Template       *MessageTemplateReference `json:"template,omitzero"`        // The template a template send rendered.
	ID             string                    `json:"id"`                       // Message ID.
	AgentID        string                    `json:"agent_id"`                 // The agent sending the message.
	OrganizationID string                    `json:"organization_id,omitzero"` // Organization of the sending agent; absent when the agent is hidden.
	From           string                    `json:"from,omitzero"`            // The agent's current phone number, which may differ from its number when the message was sent.
	ChatID         *string                   `json:"chat_id,omitzero"`         // The destination of a chat-addressed send.
	To             string                    `json:"to,omitzero"`              // The recipient phone, absent for groups and phone-less direct chats.
	Type           MessageKind               `json:"type"`                     // What the message does: a text or template send, or a reaction, edit or revoke.
	Purpose        SendPurpose               `json:"purpose"`                  // The purpose recorded when the message was accepted.
	Text           *MessageText              `json:"text,omitzero"`            // The body of a text send, or the new body of an edit.
	ReplyToID      *string                   `json:"reply_to_id,omitzero"`     // The chat message a reply quotes.
	TargetID       *string                   `json:"target_id,omitzero"`       // The chat message a reaction, edit or revoke changes.
	Reaction       *MessageReactionEmoji     `json:"reaction,omitzero"`        // The emoji a reaction send sets.
	IsRedacted     bool                      `json:"is_redacted"`              // Whether the message text is withheld from this response.
	// Message sending status; delivered does not confirm receipt by the recipient.
	// expired means the service stopped scheduling the message at not_after
	// before it could confirm a send. It is not proof the message was not sent:
	// a send already started can still report and turn it delivered, so do not
	// treat expired as safe to resend.
	Status     MessageStatus `json:"status"`
	SendWindow *SendWindow   `json:"send_window,omitzero"` // The window the message was accepted with; it is sent only while open.
	NotBefore  *time.Time    `json:"not_before,omitzero"`  // The message is not sent before this time.
	NotAfter   *time.Time    `json:"not_after,omitzero"`   // The service stops trying to send the message after this time.
	// Send priority class the message was accepted with; absent only for a
	// stored priority outside every class.
	Priority       SendPriorityClass `json:"priority,omitzero"`
	PriorityOffset int8              `json:"priority_offset"` // Priority offset within the class the message was accepted with.
	Error          *MessageError     `json:"error,omitzero"`  // Why the send failed; set when status is error.
	CreateAt       time.Time         `json:"create_at"`       // When the message was accepted.
	UpdateAt       time.Time         `json:"update_at"`       // When the message last changed.
	// When the message was sent to WhatsApp (single tick); it does not
	// confirm receipt by the recipient: see receipt. Absent until sent.
	DeliveredAt time.Time       `json:"delivered_at,omitzero"`
	Receipt     *MessageReceipt `json:"receipt,omitzero"`      // WhatsApp receipt state, read-only; set on GET responses.
	BroadcastID *string         `json:"broadcast_id,omitzero"` // The broadcast the message was sent for.
}

type MessageTemplateReference struct {
	ID        string `json:"id"`         // The message template rendered.
	VariantID string `json:"variant_id"` // The template variant sent.
}

// The content type of a WhatsApp message, or the operation a send performs
// on an earlier message (reaction, edit, revoke).
type MessageKind string

const (
	MessageKindText     MessageKind = "text"
	MessageKindImage    MessageKind = "image"
	MessageKindVideo    MessageKind = "video"
	MessageKindAudio    MessageKind = "audio"
	MessageKindDocument MessageKind = "document"
	MessageKindSticker  MessageKind = "sticker"
	MessageKindLocation MessageKind = "location"
	MessageKindContact  MessageKind = "contact"
	MessageKindRevoke   MessageKind = "revoke"
	MessageKindReaction MessageKind = "reaction"
	MessageKindEdit     MessageKind = "edit"
	MessageKindUnknown  MessageKind = "unknown"
)

// Values returns the valid MessageKind values.
func (MessageKind) Values() []string {
	return []string{
		string(MessageKindText),
		string(MessageKindImage),
		string(MessageKindVideo),
		string(MessageKindAudio),
		string(MessageKindDocument),
		string(MessageKindSticker),
		string(MessageKindLocation),
		string(MessageKindContact),
		string(MessageKindRevoke),
		string(MessageKindReaction),
		string(MessageKindEdit),
		string(MessageKindUnknown),
	}
}

// Validate reports whether e is a defined MessageKind value.
func (e MessageKind) Validate() error {
	switch e {
	case MessageKindText, MessageKindImage, MessageKindVideo, MessageKindAudio, MessageKindDocument, MessageKindSticker, MessageKindLocation, MessageKindContact, MessageKindRevoke, MessageKindReaction, MessageKindEdit, MessageKindUnknown:
		return nil
	default:
		return errors.New("invalid MessageKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e MessageKind) String() string {
	return string(e)
}

// The emoji used for the agent's reaction, or an empty string to remove it.
type MessageReactionEmoji struct {
	Emoji string `json:"emoji"` // Empty when the send removes the agent's reaction.
}

// A priority band for sending messages. An offset adjusts priority
// within the selected class.
type SendPriorityClass string

const (
	SendPriorityClassCritical    SendPriorityClass = "critical"
	SendPriorityClassInteraction SendPriorityClass = "interaction"
	SendPriorityClassNormal      SendPriorityClass = "normal"
	SendPriorityClassBroadcast   SendPriorityClass = "broadcast"
	SendPriorityClassBackground  SendPriorityClass = "background"
)

// Values returns the valid SendPriorityClass values.
func (SendPriorityClass) Values() []string {
	return []string{
		string(SendPriorityClassCritical),
		string(SendPriorityClassInteraction),
		string(SendPriorityClassNormal),
		string(SendPriorityClassBroadcast),
		string(SendPriorityClassBackground),
	}
}

// Validate reports whether e is a defined SendPriorityClass value.
func (e SendPriorityClass) Validate() error {
	switch e {
	case SendPriorityClassCritical, SendPriorityClassInteraction, SendPriorityClassNormal, SendPriorityClassBroadcast, SendPriorityClassBackground:
		return nil
	default:
		return errors.New("invalid SendPriorityClass: " + string(e))
	}
}

// String returns e as a plain string.
func (e SendPriorityClass) String() string {
	return string(e)
}

type MessageError struct {
	Code   string            `json:"code"`            // Stable failure code.
	Detail string            `json:"detail"`          // Human-readable failure description.
	Reason SendFailureReason `json:"reason,omitzero"` // Dispatch refusal, when applicable.
}

type SendFailureReason string

const (
	SendFailureReasonSenderOutletChanged SendFailureReason = "sender_outlet_changed"
	SendFailureReasonAuthorityLost       SendFailureReason = "authority_lost"
)

// Values returns the valid SendFailureReason values.
func (SendFailureReason) Values() []string {
	return []string{
		string(SendFailureReasonSenderOutletChanged),
		string(SendFailureReasonAuthorityLost),
	}
}

// Validate reports whether e is a defined SendFailureReason value.
func (e SendFailureReason) Validate() error {
	switch e {
	case SendFailureReasonSenderOutletChanged, SendFailureReasonAuthorityLost:
		return nil
	default:
		return errors.New("invalid SendFailureReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e SendFailureReason) String() string {
	return string(e)
}

// Identifies the chat message targeted by the request.
type MessageTargetDetails struct {
	TargetID string `json:"target_id"` // ID of the chat message specified by `reply_to_id` or `target_id`.
}

type MessageOperationNotAllowedDetails struct {
	TargetID string                  `json:"target_id"` // The chat message the operation names.
	Reason   MessageOperationRefusal `json:"reason"`    // Why the operation is refused.
}

// Why an operation on a chat message is refused.
type MessageOperationRefusal string

const (
	MessageOperationRefusalNotMember     MessageOperationRefusal = "not_member"
	MessageOperationRefusalAnnounceOnly  MessageOperationRefusal = "announce_only"
	MessageOperationRefusalNotOwn        MessageOperationRefusal = "not_own"
	MessageOperationRefusalRevoked       MessageOperationRefusal = "revoked"
	MessageOperationRefusalNotText       MessageOperationRefusal = "not_text"
	MessageOperationRefusalWindowClosed  MessageOperationRefusal = "window_closed"
	MessageOperationRefusalUnaddressable MessageOperationRefusal = "unaddressable"
)

// Values returns the valid MessageOperationRefusal values.
func (MessageOperationRefusal) Values() []string {
	return []string{
		string(MessageOperationRefusalNotMember),
		string(MessageOperationRefusalAnnounceOnly),
		string(MessageOperationRefusalNotOwn),
		string(MessageOperationRefusalRevoked),
		string(MessageOperationRefusalNotText),
		string(MessageOperationRefusalWindowClosed),
		string(MessageOperationRefusalUnaddressable),
	}
}

// Validate reports whether e is a defined MessageOperationRefusal value.
func (e MessageOperationRefusal) Validate() error {
	switch e {
	case MessageOperationRefusalNotMember, MessageOperationRefusalAnnounceOnly, MessageOperationRefusalNotOwn, MessageOperationRefusalRevoked, MessageOperationRefusalNotText, MessageOperationRefusalWindowClosed, MessageOperationRefusalUnaddressable:
		return nil
	default:
		return errors.New("invalid MessageOperationRefusal: " + string(e))
	}
}

// String returns e as a plain string.
func (e MessageOperationRefusal) String() string {
	return string(e)
}

// The size limit a media file exceeded.
type FileTooLargeDetails struct {
	MaxBytes int64 `json:"max_bytes"` // Largest file of the message type, in bytes.
}

type CreateMessageInput struct {
	// The sending agent. When a chat or message determines the agent,
	// an optional agent_id must match. Organization phone sends require it.
	AgentID string `json:"agent_id,omitzero"`
	ChatID  string `json:"chat_id,omitzero"` // The destination for a text, template or media message. Excludes to, strategy and reply_to_id.
	// Required for phone sends. For replies and operations an optional
	// phone must match the chat. Omit it when specifying chat_id.
	To string `json:"to,omitzero"`
	// What to send: text, template, image, video, audio (a voice note),
	// document, reaction, edit or revoke; the member of the same name carries
	// its content.
	Type     CreateMessageType      `json:"type"`
	Purpose  Patchable[SendPurpose] `json:"purpose,omitzero"`  // The purpose of the send. Set it explicitly; defaults to service when omitted.
	Text     *MessageText           `json:"text,omitzero"`     // The text to send, for a text message.
	Template *SendMessageTemplate   `json:"template,omitzero"` // Template sends render server-side; replies may use them too.
	// Media messages send a storage file of the account's organization, of
	// its outlet or of no outlet, and also require storage.file.read on the
	// account's outlet. They cannot reply to a message.
	Image    *MessageImage    `json:"image,omitzero"`
	Video    *MessageVideo    `json:"video,omitzero"`    // The video, for a video message.
	Audio    *MessageAudio    `json:"audio,omitzero"`    // The audio, for an audio message.
	Document *MessageDocument `json:"document,omitzero"` // The document, for a document message.
	// Reaction, edit and revoke change an earlier message in a
	// chat. Edit and revoke apply to the agent's own messages and require
	// whatsapp.message.write.
	Reaction *MessageReaction `json:"reaction,omitzero"`
	Edit     *MessageEdit     `json:"edit,omitzero"`   // The edit, for an edit operation.
	Revoke   *MessageRevoke   `json:"revoke,omitzero"` // The message to delete for everyone, for a revoke operation.
	// Makes a text or template send a reply quoting that chat message.
	// Quoting a received message also requires
	// whatsapp.chat.read.
	ReplyToID string `json:"reply_to_id,omitzero"`
	// How the recipient phone is resolved; not allowed with chat_id, reply_to_id or
	// an operation, which send to the message's chat.
	Strategy SendMessageStrategy `json:"strategy,omitzero"`
	// Send priority class. Defaults to normal.
	// Organization callers may request up to interaction; critical is refused with 403.
	// Priority orders an agent's queue only; it never changes pacing.
	Priority       SendPriorityClass `json:"priority,omitzero"`
	PriorityOffset int8              `json:"priority_offset,omitzero"` // Orders messages within the class; higher is sent first.
	// A recurring local window in which the message may be sent; outside it
	// the message waits for the next opening.
	SendWindow *SendWindow `json:"send_window,omitzero"`
	NotBefore  *time.Time  `json:"not_before,omitzero"` // Scheduled send: the message is not sent before this time.
	// After this time the service stops trying to send the message and it
	// ends expired. Must be in the future, after not_before, and after the
	// window's first opening.
	NotAfter *time.Time `json:"not_after,omitzero"`
}

type CreateMessageType string

const (
	CreateMessageTypeText     CreateMessageType = "text"
	CreateMessageTypeTemplate CreateMessageType = "template"
	CreateMessageTypeReaction CreateMessageType = "reaction"
	CreateMessageTypeEdit     CreateMessageType = "edit"
	CreateMessageTypeRevoke   CreateMessageType = "revoke"
	CreateMessageTypeImage    CreateMessageType = "image"
	CreateMessageTypeVideo    CreateMessageType = "video"
	CreateMessageTypeAudio    CreateMessageType = "audio"
	CreateMessageTypeDocument CreateMessageType = "document"
)

// Values returns the valid CreateMessageType values.
func (CreateMessageType) Values() []string {
	return []string{
		string(CreateMessageTypeText),
		string(CreateMessageTypeTemplate),
		string(CreateMessageTypeReaction),
		string(CreateMessageTypeEdit),
		string(CreateMessageTypeRevoke),
		string(CreateMessageTypeImage),
		string(CreateMessageTypeVideo),
		string(CreateMessageTypeAudio),
		string(CreateMessageTypeDocument),
	}
}

// Validate reports whether e is a defined CreateMessageType value.
func (e CreateMessageType) Validate() error {
	switch e {
	case CreateMessageTypeText, CreateMessageTypeTemplate, CreateMessageTypeReaction, CreateMessageTypeEdit, CreateMessageTypeRevoke, CreateMessageTypeImage, CreateMessageTypeVideo, CreateMessageTypeAudio, CreateMessageTypeDocument:
		return nil
	default:
		return errors.New("invalid CreateMessageType: " + string(e))
	}
}

// String returns e as a plain string.
func (e CreateMessageType) String() string {
	return string(e)
}

type SendMessageTemplate struct {
	ID     string                        `json:"id"`     // The message template to render.
	Params map[string]TemplateParamValue `json:"params"` // A value for every template parameter, by parameter name.
}

// An image to send with an optional caption.
type MessageImage struct {
	FileID  string `json:"file_id"`          // The storage file to send, at most 16 MiB.
	Caption string `json:"caption,omitzero"` // Text shown with the image.
}

// A video to send with an optional caption.
type MessageVideo struct {
	FileID  string `json:"file_id"`          // The storage file to send, at most 32 MiB.
	Caption string `json:"caption,omitzero"` // Text shown with the video.
}

// An audio file to send as a voice note.
type MessageAudio struct {
	FileID string `json:"file_id"` // The storage file to send, at most 16 MiB.
}

// A file to send as a document.
type MessageDocument struct {
	FileID   string `json:"file_id"`            // The storage file to send, at most 100 MiB.
	Caption  string `json:"caption,omitzero"`   // Text shown with the document.
	FileName string `json:"file_name,omitzero"` // Name shown to the recipient; defaults to the file's name.
}

// Set or remove the agent's reaction to a chat message.
type MessageReaction struct {
	// ID of the chat message to react to. A message sent through the API
	// can be identified by its message ID. Reacting to a received message
	// requires `whatsapp.chat.read`.
	TargetID string `json:"target_id"`
	Emoji    string `json:"emoji,omitzero"` // One emoji; an empty string removes the agent's reaction.
}

// Replace the text of a message the agent sent as text. WhatsApp must
// receive the edit within 20 minutes of the original send. The service
// reserves the last minute for delivery.
type MessageEdit struct {
	TargetID string `json:"target_id"` // The chat message to edit.
	Body     string `json:"body"`      // The new message text.
}

// Delete a message for everyone within 48 hours of sending it.
// The agent can delete only its own messages.
type MessageRevoke struct {
	TargetID string `json:"target_id"` // The chat message to delete for everyone.
}

// How the recipient is resolved before sending a message.
type SendMessageStrategy string

const (
	SendMessageStrategyOnlyPhone   SendMessageStrategy = "only_phone"
	SendMessageStrategyPreferPhone SendMessageStrategy = "prefer_phone"
	SendMessageStrategyOnlyLid     SendMessageStrategy = "only_lid"
	SendMessageStrategyPreferLid   SendMessageStrategy = "prefer_lid"
)

// Values returns the valid SendMessageStrategy values.
func (SendMessageStrategy) Values() []string {
	return []string{
		string(SendMessageStrategyOnlyPhone),
		string(SendMessageStrategyPreferPhone),
		string(SendMessageStrategyOnlyLid),
		string(SendMessageStrategyPreferLid),
	}
}

// Validate reports whether e is a defined SendMessageStrategy value.
func (e SendMessageStrategy) Validate() error {
	switch e {
	case SendMessageStrategyOnlyPhone, SendMessageStrategyPreferPhone, SendMessageStrategyOnlyLid, SendMessageStrategyPreferLid:
		return nil
	default:
		return errors.New("invalid SendMessageStrategy: " + string(e))
	}
}

// String returns e as a plain string.
func (e SendMessageStrategy) String() string {
	return string(e)
}

type CreateMessageOutput struct {
	Message *Message `json:"message,omitzero"` // The accepted message.
}

type FetchMessageInput struct {
	MessageID string `json:"-"` // The message to read.
}

type FetchMessageOutput struct {
	Message *Message `json:"message,omitzero"` // The message with its receipt state.
}

// TemplateParamValue is the "kind"-discriminated union (date|datetime|money|text). Set exactly one member.
type TemplateParamValue struct {
	Date     *TemplateDateValue     // "date"
	Datetime *TemplateDatetimeValue // "datetime"
	Money    *TemplateMoneyValue    // "money"
	Text     *TemplateTextValue     // "text"
}

// MarshalJSON encodes the set member with its "kind" pinned.
func (u TemplateParamValue) MarshalJSON() ([]byte, error) {
	set := 0
	if u.Date != nil {
		set++
	}
	if u.Datetime != nil {
		set++
	}
	if u.Money != nil {
		set++
	}
	if u.Text != nil {
		set++
	}
	if set != 1 {
		return nil, errors.New("TemplateParamValue: set exactly one member")
	}
	if u.Date != nil {
		m := *u.Date
		m.Kind = "date"
		return json.Marshal(m)
	}
	if u.Datetime != nil {
		m := *u.Datetime
		m.Kind = "datetime"
		return json.Marshal(m)
	}
	if u.Money != nil {
		m := *u.Money
		m.Kind = "money"
		return json.Marshal(m)
	}
	m := *u.Text
	m.Kind = "text"
	return json.Marshal(m)
}

// UnmarshalJSON decodes the member selected by "kind".
func (u *TemplateParamValue) UnmarshalJSON(data []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return errors.New("TemplateParamValue: want a JSON object")
	}
	var kind string
	if err := json.Unmarshal(object["kind"], &kind); err != nil {
		return errors.New("TemplateParamValue: kind must be a string")
	}
	*u = TemplateParamValue{}
	switch kind {
	case "date":
		if v, ok := object["date"]; !ok || string(v) == "null" {
			return errors.New("TemplateParamValue: date: date is required")
		}
		u.Date = new(TemplateDateValue)
		if err := json.Unmarshal(data, u.Date); err != nil {
			return fmt.Errorf("TemplateParamValue: date: %w", err)
		}
	case "datetime":
		if v, ok := object["datetime"]; !ok || string(v) == "null" {
			return errors.New("TemplateParamValue: datetime: datetime is required")
		}
		u.Datetime = new(TemplateDatetimeValue)
		if err := json.Unmarshal(data, u.Datetime); err != nil {
			return fmt.Errorf("TemplateParamValue: datetime: %w", err)
		}
	case "money":
		if v, ok := object["amount"]; !ok || string(v) == "null" {
			return errors.New("TemplateParamValue: money: amount is required")
		}
		if v, ok := object["currency"]; !ok || string(v) == "null" {
			return errors.New("TemplateParamValue: money: currency is required")
		}
		u.Money = new(TemplateMoneyValue)
		if err := json.Unmarshal(data, u.Money); err != nil {
			return fmt.Errorf("TemplateParamValue: money: %w", err)
		}
	case "text":
		if v, ok := object["text"]; !ok || string(v) == "null" {
			return errors.New("TemplateParamValue: text: text is required")
		}
		u.Text = new(TemplateTextValue)
		if err := json.Unmarshal(data, u.Text); err != nil {
			return fmt.Errorf("TemplateParamValue: text: %w", err)
		}
	default:
		return fmt.Errorf("TemplateParamValue: unknown kind %q", kind)
	}
	return nil
}
