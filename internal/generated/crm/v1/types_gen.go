// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:cf2e43e19f083b0ce1bd88c9072cae77bdfdb669c87eeddf8946678b547103ad.
package crmv1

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

type ListContactDuplicatesInput struct {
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

type ListContactDuplicatesOutput struct {
	ContactDuplicates ListPageContactDuplicate `json:"contact_duplicates"` // Page of open contact duplicate candidates for review.
}

// One page of a list, selected by page number or by cursor.
type ListPageContactDuplicate struct {
	Data     []ContactDuplicate `json:"data"`      // Items of this page; never null.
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

type ContactDuplicate struct {
	ID         string                 `json:"id"`                      // Record identifier.
	ContactAID string                 `json:"contact_a_id"`            // First contact in the canonical candidate pair.
	ContactBID string                 `json:"contact_b_id"`            // Second contact in the canonical candidate pair.
	Reason     ContactDuplicateReason `json:"reason"`                  // Reason this pair was recorded as a duplicate candidate.
	Status     ContactDuplicateStatus `json:"status"`                  // Current processing state.
	Evidence   string                 `json:"evidence"`                // Recorded evidence for manual review.
	ResolvedBy string                 `json:"resolved_by_id,omitzero"` // Identifier of the most recent reviewer.
}

type ContactDuplicateReason string

const (
	ContactDuplicateReasonSamePhone       ContactDuplicateReason = "same_phone"
	ContactDuplicateReasonChannelAlias    ContactDuplicateReason = "channel_alias"
	ContactDuplicateReasonChannelPhone    ContactDuplicateReason = "channel_phone"
	ContactDuplicateReasonMessagingRelink ContactDuplicateReason = "messaging_relink"
)

// Values returns the valid ContactDuplicateReason values.
func (ContactDuplicateReason) Values() []string {
	return []string{
		string(ContactDuplicateReasonSamePhone),
		string(ContactDuplicateReasonChannelAlias),
		string(ContactDuplicateReasonChannelPhone),
		string(ContactDuplicateReasonMessagingRelink),
	}
}

// Validate reports whether e is a defined ContactDuplicateReason value.
func (e ContactDuplicateReason) Validate() error {
	switch e {
	case ContactDuplicateReasonSamePhone, ContactDuplicateReasonChannelAlias, ContactDuplicateReasonChannelPhone, ContactDuplicateReasonMessagingRelink:
		return nil
	default:
		return errors.New("invalid ContactDuplicateReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactDuplicateReason) String() string {
	return string(e)
}

type ContactDuplicateStatus string

const (
	ContactDuplicateStatusOpen      ContactDuplicateStatus = "open"
	ContactDuplicateStatusMerged    ContactDuplicateStatus = "merged"
	ContactDuplicateStatusDismissed ContactDuplicateStatus = "dismissed"
)

// Values returns the valid ContactDuplicateStatus values.
func (ContactDuplicateStatus) Values() []string {
	return []string{
		string(ContactDuplicateStatusOpen),
		string(ContactDuplicateStatusMerged),
		string(ContactDuplicateStatusDismissed),
	}
}

// Validate reports whether e is a defined ContactDuplicateStatus value.
func (e ContactDuplicateStatus) Validate() error {
	switch e {
	case ContactDuplicateStatusOpen, ContactDuplicateStatusMerged, ContactDuplicateStatusDismissed:
		return nil
	default:
		return errors.New("invalid ContactDuplicateStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactDuplicateStatus) String() string {
	return string(e)
}

type GetContactDuplicateInput struct {
	ID string `json:"-"` // Duplicate candidate identifier.
}

type GetContactDuplicateOutput struct {
	ContactDuplicate ContactDuplicate `json:"contact_duplicate"` // Duplicate candidate and its review state.
}

type DismissContactDuplicateInput struct {
	ID       string `json:"-"`        // Duplicate candidate identifier.
	Evidence string `json:"evidence"` // Reason for dismissing this candidate.
}

// KeyedAcknowledgment confirms a keyed write and names the resource it
// affected. Retrying the write with the same idempotency key returns the same
// acknowledgment.
type KeyedAcknowledgment struct {
	ID string `json:"id"`
}

type ListContactExternalEventsInput struct {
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
	SortBy        string    `json:"-"`
	ContactID     string    `json:"-"` // Live CRM contact whose external events to list.
	OccurredAtGTE time.Time `json:"-"` // Include events with occurred_at at or after this RFC 3339 instant.
}

type ListContactExternalEventsOutput struct {
	ExternalEvents ListPageContactExternalEvent `json:"external_events"` // Page of events recorded for the selected contact.
}

// One page of a list, selected by page number or by cursor.
type ListPageContactExternalEvent struct {
	Data     []ContactExternalEvent `json:"data"`      // Items of this page; never null.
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

type ContactExternalEvent struct {
	ID             string                         `json:"id"`                 // Recorded event ID.
	OrganizationID string                         `json:"organization_id"`    // Owning organization.
	OutletID       string                         `json:"outlet_id,omitzero"` // Contact's home when the event was recorded.
	ContactID      string                         `json:"contact_id"`         // Contact the event belongs to.
	TypeKey        string                         `json:"type_key"`           // Tenant-defined type key.
	ExternalID     string                         `json:"external_id"`        // Source system's event ID.
	OccurredAt     time.Time                      `json:"occurred_at"`        // When the event happened in the source system.
	RecordedAt     time.Time                      `json:"recorded_at"`        // When CRM recorded the event.
	Data           map[string]ExternalEventScalar `json:"data"`               // Field values, indexed by schema field name.
	Actor          ExternalEventActor             `json:"actor"`              // Credential or staff user that recorded the event.
}

type ExternalEventBoolean struct {
	Kind   string `json:"kind"`    // Boolean value discriminator.
	IsTrue bool   `json:"is_true"` // Boolean value.
}

type ExternalEventNumber struct {
	Kind  string `json:"kind"`  // Number value discriminator.
	Value string `json:"value"` // Exact JSON number represented as decimal text.
}

type ExternalEventString struct {
	Kind  string `json:"kind"`  // String value discriminator.
	Value string `json:"value"` // Text, enum choice, or ISO calendar date.
}

type ExternalEventActor struct {
	Kind ExternalEventActorKind `json:"kind"` // Kind of principal that recorded the event.
}

type ExternalEventActorKind string

const (
	ExternalEventActorKindUser         ExternalEventActorKind = "user"
	ExternalEventActorKindOrganization ExternalEventActorKind = "organization"
)

// Values returns the valid ExternalEventActorKind values.
func (ExternalEventActorKind) Values() []string {
	return []string{
		string(ExternalEventActorKindUser),
		string(ExternalEventActorKindOrganization),
	}
}

// Details of the QUOTA_EXCEEDED error.
type QuotaExceededDetails struct {
	Quota     string `json:"quota"`     // Quota code, as the owning service declares it (for example "contacts").
	Limit     int64  `json:"limit"`     // The organization's limit.
	Used      int64  `json:"used"`      // Usage before this request.
	Requested int64  `json:"requested"` // Amount this request would have added.
}

type RecordContactExternalEventInput struct {
	ContactID  string                     `json:"contact_id"`  // Live CRM contact that the source event belongs to.
	TypeKey    string                     `json:"type_key"`    // Tenant-defined event type key.
	ExternalID string                     `json:"external_id"` // Event identifier assigned by the source system.
	OccurredAt time.Time                  `json:"occurred_at"` // Time the source event occurred, as an RFC 3339 instant.
	Data       map[string]json.RawMessage `json:"data"`        // Object of source event values, validated against the selected type. Maximum 16 KiB.
}

type ListContactLinkConflictsInput struct {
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

type ListContactLinkConflictsOutput struct {
	ContactLinkConflicts ListPageContactLinkConflict `json:"contact_link_conflicts"` // Page of open link conflicts.
}

// One page of a list, selected by page number or by cursor.
type ListPageContactLinkConflict struct {
	Data     []ContactLinkConflict `json:"data"`      // Items of this page; never null.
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

// ContactLinkConflict is an account without a contact that waits for staff.
type ContactLinkConflict struct {
	ID    string                   `json:"id"`    // Link conflict identifier.
	Cause ContactLinkConflictCause `json:"cause"` // Why the account has no contact.
	// Contact that holds the phone's history now, after any merge; absent when
	// no contact holds the number.
	ContactID string `json:"contact_id,omitzero"`
	HasOwner  bool   `json:"has_owner"` // Whether that contact belongs to an account now.
	// Whether that contact was deleted: same_person then needs
	// target_contact_id, which only an unlinked conflict takes.
	IsContactDeleted      bool      `json:"is_contact_deleted"`
	IsPhoneOnOtherAccount bool      `json:"is_phone_on_other_account"` // Whether the account's phone is on a contact of another account now.
	LinkRevision          int64     `json:"link_revision"`             // Revision of that contact's account link.
	IsFormerContact       bool      `json:"is_former_contact"`         // Whether the new account had that contact, or one merged into it, before.
	UserID                string    `json:"user_id"`                   // Account without a contact.
	Name                  string    `json:"name"`                      // Name of the account.
	Phone                 string    `json:"phone,omitzero"`            // Phone of the account.
	CreateAt              time.Time `json:"create_at"`                 // When the account was left without the contact.
}

// ContactLinkConflictCause is why an account has no contact.
type ContactLinkConflictCause string

const (
	ContactLinkConflictCauseLinkedBefore  ContactLinkConflictCause = "linked_before"
	ContactLinkConflictCauseFurtherPhone  ContactLinkConflictCause = "further_phone"
	ContactLinkConflictCausePhoneOccupied ContactLinkConflictCause = "phone_occupied"
	ContactLinkConflictCauseNoHeadOffice  ContactLinkConflictCause = "no_head_office"
	ContactLinkConflictCauseNoPhone       ContactLinkConflictCause = "no_phone"
	ContactLinkConflictCauseUnlinked      ContactLinkConflictCause = "unlinked"
)

// Values returns the valid ContactLinkConflictCause values.
func (ContactLinkConflictCause) Values() []string {
	return []string{
		string(ContactLinkConflictCauseLinkedBefore),
		string(ContactLinkConflictCauseFurtherPhone),
		string(ContactLinkConflictCausePhoneOccupied),
		string(ContactLinkConflictCauseNoHeadOffice),
		string(ContactLinkConflictCauseNoPhone),
		string(ContactLinkConflictCauseUnlinked),
	}
}

// String returns e as a plain string.
func (e ContactLinkConflictCause) String() string {
	return string(e)
}

type ResolveContactLinkConflictInput struct {
	ID           string                `json:"-"`                   // Link conflict identifier.
	Resolution   ContactLinkResolution `json:"resolution"`          // Whether the new account belongs to the person behind the contact.
	ContactID    string                `json:"contact_id,omitzero"` // Contact the list showed, if any.
	LinkRevision int64                 `json:"link_revision"`       // Its revision as the list showed it; 0 without contact.
	Reason       string                `json:"reason,omitzero"`     // Why; required for same_person.
	// With same_person on an unlinked conflict: another contact, without an
	// account, to link instead of contact_id.
	TargetContactID string `json:"target_contact_id,omitzero"`
}

// ContactLinkResolution is what staff decided about the person behind the new
// account.
type ContactLinkResolution string

const (
	ContactLinkResolutionSamePerson      ContactLinkResolution = "same_person"
	ContactLinkResolutionDifferentPerson ContactLinkResolution = "different_person"
)

// Values returns the valid ContactLinkResolution values.
func (ContactLinkResolution) Values() []string {
	return []string{
		string(ContactLinkResolutionSamePerson),
		string(ContactLinkResolutionDifferentPerson),
	}
}

// Validate reports whether e is a defined ContactLinkResolution value.
func (e ContactLinkResolution) Validate() error {
	switch e {
	case ContactLinkResolutionSamePerson, ContactLinkResolutionDifferentPerson:
		return nil
	default:
		return errors.New("invalid ContactLinkResolution: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactLinkResolution) String() string {
	return string(e)
}

// ResolveContactLinkConflictOutput is what a resolution did.
type ResolveContactLinkConflictOutput struct {
	ID string `json:"id"` // Link conflict identifier.
	// Whether this decision left the account's phone on a contact of another
	// account that still has the number.
	IsPhoneKept bool `json:"is_phone_kept"`
	// Whether this decision moved the account's phone from one contact to
	// another.
	IsPhoneMoved   bool `json:"is_phone_moved"`
	IsConsentEnded bool `json:"is_consent_ended"` // Whether this decision ended a granted consent of the number.
}

type FetchContactLogsInput struct {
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
	Filter    *Group `json:"-"`
	ContactID string `json:"-"` // Contact whose notes to list.
	Query     string `json:"-"` // Case-insensitive substring of note content.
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

type FetchContactLogsOutput struct {
	ContactLogs ListPageContactLogBrief `json:"contact_logs"` // Page of notes belonging to the contact.
}

// One page of a list, selected by page number or by cursor.
type ListPageContactLogBrief struct {
	Data     []ContactLogBrief `json:"data"`      // Items of this page; never null.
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

type ContactLogBrief struct {
	ID             string    `json:"id"`                         // Identifier of the contact note.
	ContactID      string    `json:"contact_id"`                 // Identifier of the contact the note belongs to.
	CreateAt       time.Time `json:"create_at"`                  // When the note was created.
	UpdateAt       time.Time `json:"update_at"`                  // When the note was last updated.
	Content        string    `json:"content"`                    // Full note text, which may be empty on historical notes.
	CreateByUserID string    `json:"create_by_user_id,omitzero"` // Identifier of the recorded author when available.
}

// ReferenceNotFoundDetails locates a failed reference supplied in the request.
type ReferenceNotFoundDetails struct {
	Pointer *string `json:"pointer,omitzero"`
}

type CreateContactLogInput struct {
	ContactID string `json:"contact_id"` // Contact to record the note against.
	Content   string `json:"content"`    // Nonblank note text. Whitespace in the submitted text is preserved.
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
type BatchInputBatchCreateContactLogItem struct {
	Items []BatchCreateContactLogItem `json:"items"`
}

// BatchCreateContactLogItem is one note of contact_logs.batch_create: the
// single create's fields without attachments.
type BatchCreateContactLogItem struct {
	ContactID string `json:"contact_id"` // Contact to record the note against.
	Content   string `json:"content"`    // Nonblank note text. Whitespace in the submitted text is preserved.
}

// BatchOutput is the 200 body of a batch write: results[i] is the receipt of
// items[i], exactly one per item.
type BatchOutputKeyedAcknowledgment struct {
	Results []KeyedAcknowledgment `json:"results"`
}

type ListContactMergesInput struct {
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

type ListContactMergesOutput struct {
	ContactMerges ListPageContactMerge `json:"contact_merges"` // Page of contact merges and their participant acknowledgements.
}

// One page of a list, selected by page number or by cursor.
type ListPageContactMerge struct {
	Data     []ContactMerge `json:"data"`      // Items of this page; never null.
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

type ContactMerge struct {
	ID                  string                     `json:"id"`                             // Record identifier.
	SurvivorID          string                     `json:"survivor_id"`                    // Identifier of the surviving contact.
	LoserID             string                     `json:"loser_id"`                       // Identifier of the merged contact.
	Status              ContactMergeStatus         `json:"status"`                         // Current processing state.
	Survivor            ContactMergeContact        `json:"survivor"`                       // Surviving contact as it is now.
	Loser               ContactMergeContact        `json:"loser"`                          // Merged contact as it is now.
	RequestedBy         string                     `json:"requested_by_id"`                // Identifier of the requesting user, or of the organization key.
	Requester           ContactMergeRequester      `json:"requester"`                      // Who that is.
	ImpersonatorUserID  string                     `json:"impersonator_user_id,omitzero"`  // Operator who acted as the requesting user.
	Reason              string                     `json:"reason,omitzero"`                // How the requester knew both are the same person.
	DroppedValues       []ContactMergeDroppedValue `json:"dropped_values"`                 // Names of the values that were not kept.
	DroppedValuesHidden int                        `json:"dropped_values_hidden,omitzero"` // Further values that were not kept, whose names need crm.sensitive_field.read.
	LateCheck           ContactMergeLateCheck      `json:"late_check"`                     // Records found on the merged contact after the merge.
	CompletedAt         *time.Time                 `json:"completed_at,omitzero"`          // Instant when every participant had finished.
	Participants        []ContactMergeParticipant  `json:"participants"`                   // Acknowledgement state of each registered participant.
}

type ContactMergeStatus string

const (
	ContactMergeStatusPending   ContactMergeStatus = "pending"
	ContactMergeStatusBlocked   ContactMergeStatus = "blocked"
	ContactMergeStatusCompleted ContactMergeStatus = "completed"
)

// Values returns the valid ContactMergeStatus values.
func (ContactMergeStatus) Values() []string {
	return []string{
		string(ContactMergeStatusPending),
		string(ContactMergeStatusBlocked),
		string(ContactMergeStatusCompleted),
	}
}

// Validate reports whether e is a defined ContactMergeStatus value.
func (e ContactMergeStatus) Validate() error {
	switch e {
	case ContactMergeStatusPending, ContactMergeStatusBlocked, ContactMergeStatusCompleted:
		return nil
	default:
		return errors.New("invalid ContactMergeStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactMergeStatus) String() string {
	return string(e)
}

// ContactMergeContact shows one contact of a merge as it is stored now.
type ContactMergeContact struct {
	Name       string `json:"name,omitzero"`          // Current name; absent when the contact is restricted or erased.
	Restricted bool   `json:"is_restricted,omitzero"` // The caller may not see this contact.
	Erased     bool   `json:"is_erased,omitzero"`     // The contact was deleted with its data.
}

// ContactMergeRequester is who asked for a merge.
type ContactMergeRequester struct {
	Kind ContactMergeRequesterKind `json:"kind,omitzero"` // User or organization key; absent when an old merge does not tell.
	Name string                    `json:"name,omitzero"` // Name of the user, or of the key at that time.
}

// ContactMergeRequesterKind is who asked for a merge.
type ContactMergeRequesterKind string

const (
	ContactMergeRequesterKindUser            ContactMergeRequesterKind = "user"
	ContactMergeRequesterKindOrganizationKey ContactMergeRequesterKind = "organization_key"
)

// Values returns the valid ContactMergeRequesterKind values.
func (ContactMergeRequesterKind) Values() []string {
	return []string{
		string(ContactMergeRequesterKindUser),
		string(ContactMergeRequesterKindOrganizationKey),
	}
}

// Validate reports whether e is a defined ContactMergeRequesterKind value.
func (e ContactMergeRequesterKind) Validate() error {
	switch e {
	case ContactMergeRequesterKindUser, ContactMergeRequesterKindOrganizationKey:
		return nil
	default:
		return errors.New("invalid ContactMergeRequesterKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactMergeRequesterKind) String() string {
	return string(e)
}

// ContactMergeDroppedValue names a value a merge does not keep, never the value.
type ContactMergeDroppedValue struct {
	Kind      ContactMergeValueKind `json:"kind"`                  // Where the value is kept.
	Name      string                `json:"name"`                  // Property name, custom field key, identifier type or relation.
	ContactID string                `json:"contact_id,omitzero"`   // The other contact, for a value that points to one the caller may see.
	Count     int                   `json:"count,omitzero"`        // How many of them go; absent for a single value.
	Sensitive bool                  `json:"is_sensitive,omitzero"` // Custom field classified sensitive; only callers who may read it get its name.
}

// ContactMergeValueKind names where a value is kept on a contact.
type ContactMergeValueKind string

const (
	ContactMergeValueKindProfile       ContactMergeValueKind = "profile"
	ContactMergeValueKindField         ContactMergeValueKind = "field"
	ContactMergeValueKindIdentifier    ContactMergeValueKind = "identifier"
	ContactMergeValueKindRelationship  ContactMergeValueKind = "relationship"
	ContactMergeValueKindCompany       ContactMergeValueKind = "company"
	ContactMergeValueKindStatementLink ContactMergeValueKind = "statement_link"
	ContactMergeValueKindCustomerShare ContactMergeValueKind = "customer_share"
)

// Values returns the valid ContactMergeValueKind values.
func (ContactMergeValueKind) Values() []string {
	return []string{
		string(ContactMergeValueKindProfile),
		string(ContactMergeValueKindField),
		string(ContactMergeValueKindIdentifier),
		string(ContactMergeValueKindRelationship),
		string(ContactMergeValueKindCompany),
		string(ContactMergeValueKindStatementLink),
		string(ContactMergeValueKindCustomerShare),
	}
}

// Validate reports whether e is a defined ContactMergeValueKind value.
func (e ContactMergeValueKind) Validate() error {
	switch e {
	case ContactMergeValueKindProfile, ContactMergeValueKindField, ContactMergeValueKindIdentifier, ContactMergeValueKindRelationship, ContactMergeValueKindCompany, ContactMergeValueKindStatementLink, ContactMergeValueKindCustomerShare:
		return nil
	default:
		return errors.New("invalid ContactMergeValueKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactMergeValueKind) String() string {
	return string(e)
}

// ContactMergeLateCheck tells staff whether records reached the merged contact
// after the gate looked. It is information, not a safety mechanism.
type ContactMergeLateCheck struct {
	DueAt              *time.Time                     `json:"due_at,omitzero"`               // Instant of the one automatic check that is still to run.
	CheckedAt          *time.Time                     `json:"checked_at,omitzero"`           // Instant of the last check.
	RequestedBy        string                         `json:"requested_by_id,omitzero"`      // Who asked for the last check; absent when it was the automatic one.
	ImpersonatorUserID string                         `json:"impersonator_user_id,omitzero"` // Operator who acted as that user.
	Services           []ContactMergeLateCheckService `json:"services"`                      // Outcome per asked service; empty before the first check.
}

type ContactMergeLateCheckService struct {
	Service ContactMergeService         `json:"service"` // Service that was asked.
	Status  ContactMergeLateCheckStatus `json:"status"`  // Outcome for this service.
	Count   int64                       `json:"count"`   // Records that stay on the merged contact.
}

type ContactMergeService string

const (
	ContactMergeServiceMessaging   ContactMergeService = "messaging"
	ContactMergeServiceAppointment ContactMergeService = "appointment"
	ContactMergeServiceMarketing   ContactMergeService = "marketing"
	ContactMergeServiceECommerce   ContactMergeService = "ecommerce"
	ContactMergeServiceBilling     ContactMergeService = "billing"
	ContactMergeServicePOS         ContactMergeService = "pos"
	ContactMergeServiceCommission  ContactMergeService = "commission"
	ContactMergeServiceAgentic     ContactMergeService = "agentic"
)

// Values returns the valid ContactMergeService values.
func (ContactMergeService) Values() []string {
	return []string{
		string(ContactMergeServiceMessaging),
		string(ContactMergeServiceAppointment),
		string(ContactMergeServiceMarketing),
		string(ContactMergeServiceECommerce),
		string(ContactMergeServiceBilling),
		string(ContactMergeServicePOS),
		string(ContactMergeServiceCommission),
		string(ContactMergeServiceAgentic),
	}
}

// Validate reports whether e is a defined ContactMergeService value.
func (e ContactMergeService) Validate() error {
	switch e {
	case ContactMergeServiceMessaging, ContactMergeServiceAppointment, ContactMergeServiceMarketing, ContactMergeServiceECommerce, ContactMergeServiceBilling, ContactMergeServicePOS, ContactMergeServiceCommission, ContactMergeServiceAgentic:
		return nil
	default:
		return errors.New("invalid ContactMergeService: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactMergeService) String() string {
	return string(e)
}

// ContactMergeLateCheckStatus is what the late check found in one service.
type ContactMergeLateCheckStatus string

const (
	ContactMergeLateCheckStatusClear          ContactMergeLateCheckStatus = "clear"
	ContactMergeLateCheckStatusNeedsAttention ContactMergeLateCheckStatus = "needs_attention"
	ContactMergeLateCheckStatusNotChecked     ContactMergeLateCheckStatus = "not_checked"
)

// Values returns the valid ContactMergeLateCheckStatus values.
func (ContactMergeLateCheckStatus) Values() []string {
	return []string{
		string(ContactMergeLateCheckStatusClear),
		string(ContactMergeLateCheckStatusNeedsAttention),
		string(ContactMergeLateCheckStatusNotChecked),
	}
}

// Validate reports whether e is a defined ContactMergeLateCheckStatus value.
func (e ContactMergeLateCheckStatus) Validate() error {
	switch e {
	case ContactMergeLateCheckStatusClear, ContactMergeLateCheckStatusNeedsAttention, ContactMergeLateCheckStatusNotChecked:
		return nil
	default:
		return errors.New("invalid ContactMergeLateCheckStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactMergeLateCheckStatus) String() string {
	return string(e)
}

type ContactMergeParticipant struct {
	Service   ContactMergeService           `json:"service"`             // Bare name of the participant service.
	Status    ContactMergeParticipantStatus `json:"status"`              // Current processing state.
	Attempt   uint32                        `json:"attempt"`             // Current attempt number; a retry increments it.
	Reason    ContactMergeParticipantReason `json:"reason,omitzero"`     // Why the participant failed or was rejected.
	Moved     int                           `json:"moved"`               // Number of references moved by the participant.
	Held      *int64                        `json:"held,omitzero"`       // Messages placed under review by this transfer.
	AppliedAt *time.Time                    `json:"applied_at,omitzero"` // Instant when the participant applied the merge.
}

type ContactMergeParticipantStatus string

const (
	ContactMergeParticipantStatusPending  ContactMergeParticipantStatus = "pending"
	ContactMergeParticipantStatusAccepted ContactMergeParticipantStatus = "accepted"
	ContactMergeParticipantStatusApplied  ContactMergeParticipantStatus = "applied"
	ContactMergeParticipantStatusFailed   ContactMergeParticipantStatus = "failed"
	ContactMergeParticipantStatusRejected ContactMergeParticipantStatus = "rejected"
)

// Values returns the valid ContactMergeParticipantStatus values.
func (ContactMergeParticipantStatus) Values() []string {
	return []string{
		string(ContactMergeParticipantStatusPending),
		string(ContactMergeParticipantStatusAccepted),
		string(ContactMergeParticipantStatusApplied),
		string(ContactMergeParticipantStatusFailed),
		string(ContactMergeParticipantStatusRejected),
	}
}

// Validate reports whether e is a defined ContactMergeParticipantStatus value.
func (e ContactMergeParticipantStatus) Validate() error {
	switch e {
	case ContactMergeParticipantStatusPending, ContactMergeParticipantStatusAccepted, ContactMergeParticipantStatusApplied, ContactMergeParticipantStatusFailed, ContactMergeParticipantStatusRejected:
		return nil
	default:
		return errors.New("invalid ContactMergeParticipantStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactMergeParticipantStatus) String() string {
	return string(e)
}

// ContactMergeParticipantReason is why a participant is failed or rejected.
type ContactMergeParticipantReason string

const (
	ContactMergeParticipantReasonPendingExhausted ContactMergeParticipantReason = "pending_exhausted"
	ContactMergeParticipantReasonJobExhausted     ContactMergeParticipantReason = "job_exhausted"
	ContactMergeParticipantReasonFenced           ContactMergeParticipantReason = "fenced"
)

// Values returns the valid ContactMergeParticipantReason values.
func (ContactMergeParticipantReason) Values() []string {
	return []string{
		string(ContactMergeParticipantReasonPendingExhausted),
		string(ContactMergeParticipantReasonJobExhausted),
		string(ContactMergeParticipantReasonFenced),
	}
}

// Validate reports whether e is a defined ContactMergeParticipantReason value.
func (e ContactMergeParticipantReason) Validate() error {
	switch e {
	case ContactMergeParticipantReasonPendingExhausted, ContactMergeParticipantReasonJobExhausted, ContactMergeParticipantReasonFenced:
		return nil
	default:
		return errors.New("invalid ContactMergeParticipantReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactMergeParticipantReason) String() string {
	return string(e)
}

// ContactMergeContactDetails names the contact a merge refusal is about.
type ContactMergeContactDetails struct {
	ContactID string `json:"contact_id"` // Contact of the request that is the reason.
}

type ContactMergeHoldingDetails struct {
	Service ContactMergeArea `json:"service"` // Who holds the records or value; crm is this service.
	Count   int64            `json:"count"`   // How many the contact to merge holds there.
}

// ContactMergeArea names who holds records of a contact.
type ContactMergeArea string

const (
	ContactMergeAreaCRM         ContactMergeArea = "crm"
	ContactMergeAreaBilling     ContactMergeArea = "billing"
	ContactMergeAreaMarketing   ContactMergeArea = "marketing"
	ContactMergeAreaAppointment ContactMergeArea = "appointment"
	ContactMergeAreaMessaging   ContactMergeArea = "messaging"
	ContactMergeAreaAgentic     ContactMergeArea = "agentic"
)

// Values returns the valid ContactMergeArea values.
func (ContactMergeArea) Values() []string {
	return []string{
		string(ContactMergeAreaCRM),
		string(ContactMergeAreaBilling),
		string(ContactMergeAreaMarketing),
		string(ContactMergeAreaAppointment),
		string(ContactMergeAreaMessaging),
		string(ContactMergeAreaAgentic),
	}
}

// Validate reports whether e is a defined ContactMergeArea value.
func (e ContactMergeArea) Validate() error {
	switch e {
	case ContactMergeAreaCRM, ContactMergeAreaBilling, ContactMergeAreaMarketing, ContactMergeAreaAppointment, ContactMergeAreaMessaging, ContactMergeAreaAgentic:
		return nil
	default:
		return errors.New("invalid ContactMergeArea: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactMergeArea) String() string {
	return string(e)
}

type ContactMergeAttributeConflictDetails struct {
	Attributes []string `json:"attributes"` // Names of the custom attributes; no values.
}

type ContactMergeUnavailableDetails struct {
	Service ContactMergeArea `json:"service"` // Service that did not answer or did not report a needed count.
}

type ContactMergeIdentifierConflictDetails struct {
	Types []ContactIdentifierType `json:"types"` // Types both contacts hold with different values; no values.
}

// ContactIdentifierType names a sealed platform-defined identifier.
type ContactIdentifierType string

const (
	ContactIdentifierTypeMyNric     ContactIdentifierType = "my_nric"
	ContactIdentifierTypeMyPassport ContactIdentifierType = "my_passport"
	ContactIdentifierTypeMyBrn      ContactIdentifierType = "my_brn"
	ContactIdentifierTypeMyLhdnTin  ContactIdentifierType = "my_lhdn_tin"
)

// Values returns the valid ContactIdentifierType values.
func (ContactIdentifierType) Values() []string {
	return []string{
		string(ContactIdentifierTypeMyNric),
		string(ContactIdentifierTypeMyPassport),
		string(ContactIdentifierTypeMyBrn),
		string(ContactIdentifierTypeMyLhdnTin),
	}
}

// Validate reports whether e is a defined ContactIdentifierType value.
func (e ContactIdentifierType) Validate() error {
	switch e {
	case ContactIdentifierTypeMyNric, ContactIdentifierTypeMyPassport, ContactIdentifierTypeMyBrn, ContactIdentifierTypeMyLhdnTin:
		return nil
	default:
		return errors.New("invalid ContactIdentifierType: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactIdentifierType) String() string {
	return string(e)
}

type ContactIdentifierNotApplicableDetails struct {
	IdentifierType ContactIdentifierType `json:"identifier_type"` // Identifier type the request cannot set or keep.
	State          IdentifierState       `json:"state"`           // Why: insufficient_data or not_applicable.
}

// IdentifierState is a type's applicability to one contact: applicable,
// insufficient_data or not_applicable.
type IdentifierState string

const (
	IdentifierStateApplicable       IdentifierState = "applicable"
	IdentifierStateInsufficientData IdentifierState = "insufficient_data"
	IdentifierStateNotApplicable    IdentifierState = "not_applicable"
)

// Values returns the valid IdentifierState values.
func (IdentifierState) Values() []string {
	return []string{
		string(IdentifierStateApplicable),
		string(IdentifierStateInsufficientData),
		string(IdentifierStateNotApplicable),
	}
}

// Validate reports whether e is a defined IdentifierState value.
func (e IdentifierState) Validate() error {
	switch e {
	case IdentifierStateApplicable, IdentifierStateInsufficientData, IdentifierStateNotApplicable:
		return nil
	default:
		return errors.New("invalid IdentifierState: " + string(e))
	}
}

// String returns e as a plain string.
func (e IdentifierState) String() string {
	return string(e)
}

// ContactMergeSubject is the ordered pair a merge finding is about.
type ContactMergeSubject struct {
	SurvivorID string `json:"survivor_id"` // Contact to keep.
	LoserID    string `json:"loser_id"`    // Contact to merge away.
}

// ContactMergeFindingDetails is what a merge finding shows; its code decides
// which list is set.
type ContactMergeFindingDetails struct {
	OutletIDs   []string                   `json:"outlet_ids,omitzero"`   // Outlets that will newly see the surviving contact, with CRM_CONTACT_MERGE_NEW_OUTLETS.
	Values      []ContactMergeDroppedValue `json:"values,omitzero"`       // Values that are not kept, with CRM_CONTACT_MERGE_VALUES_DROPPED.
	HiddenCount int                        `json:"hidden_count,omitzero"` // Sensitive custom fields that both contacts hold, equal or not, for a caller without crm.sensitive_field.read.
}

type CreateContactMergeRequest struct {
	SurvivorID     string   `json:"survivor_id"`               // Live contact to keep.
	LoserID        string   `json:"loser_id"`                  // Live contact to redirect.
	ShareOutletIDs []string `json:"share_outlet_ids,omitzero"` // Additional authorized outlets from the losing contact.
	CandidateID    string   `json:"candidate_id,omitzero"`     // CandidateID is the open duplicate candidate under review, if there is one. It is the one the preview named.
	PreviewVersion string   `json:"preview_version,omitzero"`  // PreviewVersion is the version a merge preview of this pair returned, required for staff; a local change since then answers 409.
	Reason         string   `json:"reason,omitzero"`           // How the requester knows that both are the same person, at most 500 characters. Staff must send it.
	// IdentifierResolutions picks the side whose value is kept for each identifier
	// type both contacts hold with different values. It names exactly those types:
	// a missing one answers 409, an extra one 422.
	IdentifierResolutions *IdentifierResolutions `json:"identifier_resolutions,omitzero"`
}

// IdentifierResolutions is the client's choice per identifier type.
type IdentifierResolutions struct {
	MyNRIC     IdentifierResolution `json:"my_nric,omitzero"`     // Side kept for a conflicting NRIC.
	MyPassport IdentifierResolution `json:"my_passport,omitzero"` // Side kept for a conflicting passport.
	MyBRN      IdentifierResolution `json:"my_brn,omitzero"`      // Side kept for a conflicting BRN.
	MyLHDNTIN  IdentifierResolution `json:"my_lhdn_tin,omitzero"` // Side kept for a conflicting LHDN TIN.
}

// IdentifierResolution names the contact whose identifier value survives the merge.
type IdentifierResolution string

const (
	IdentifierResolutionSurvivor IdentifierResolution = "survivor"
	IdentifierResolutionLoser    IdentifierResolution = "loser"
)

// Values returns the valid IdentifierResolution values.
func (IdentifierResolution) Values() []string {
	return []string{
		string(IdentifierResolutionSurvivor),
		string(IdentifierResolutionLoser),
	}
}

// Validate reports whether e is a defined IdentifierResolution value.
func (e IdentifierResolution) Validate() error {
	switch e {
	case IdentifierResolutionSurvivor, IdentifierResolutionLoser:
		return nil
	default:
		return errors.New("invalid IdentifierResolution: " + string(e))
	}
}

// String returns e as a plain string.
func (e IdentifierResolution) String() string {
	return string(e)
}

type GetContactMergeInput struct {
	ID string `json:"-"` // Merge identifier.
}

type GetContactMergeOutput struct {
	ContactMerge ContactMerge `json:"contact_merge"` // Merge progress and acknowledgements.
}

// BatchInput is the request body of an atomic batch write: the items, each
// the single operation's body restricted to the fields it writes in the same
// transaction. Results and item errors refer to items by index.
type BatchInputBatchAddContactTagAssignmentItem struct {
	Items []BatchAddContactTagAssignmentItem `json:"items"`
}

type BatchAddContactTagAssignmentItem struct {
	ContactID string `json:"contact_id"` // Contact whose membership to change.
	TagID     string `json:"tag_id"`     // Organization tag to add or remove.
}

// BatchOutput is the 200 body of a batch write: results[i] is the receipt of
// items[i], exactly one per item.
type BatchOutputContactTagAddResult struct {
	Results []ContactTagAddResult `json:"results"`
}

// ContactTagAddResult reports one pair of contact_tag_assignments.batch_add.
type ContactTagAddResult struct {
	Outcome ContactTagAddOutcome `json:"outcome"` // added: the contact now has the tag; unchanged: it already had it.
}

// ContactTagAddOutcome is what contact_tag_assignments.batch_add did to one pair.
type ContactTagAddOutcome string

const (
	ContactTagAddOutcomeAdded     ContactTagAddOutcome = "added"
	ContactTagAddOutcomeUnchanged ContactTagAddOutcome = "unchanged"
)

// Values returns the valid ContactTagAddOutcome values.
func (ContactTagAddOutcome) Values() []string {
	return []string{
		string(ContactTagAddOutcomeAdded),
		string(ContactTagAddOutcomeUnchanged),
	}
}

// BatchInput is the request body of an atomic batch write: the items, each
// the single operation's body restricted to the fields it writes in the same
// transaction. Results and item errors refer to items by index.
type BatchInputBatchRemoveContactTagAssignmentItem struct {
	Items []BatchRemoveContactTagAssignmentItem `json:"items"`
}

type BatchRemoveContactTagAssignmentItem struct {
	ContactID string `json:"contact_id"` // Contact whose membership to change.
	TagID     string `json:"tag_id"`     // Organization tag to add or remove.
}

// BatchOutput is the 200 body of a batch write: results[i] is the receipt of
// items[i], exactly one per item.
type BatchOutputContactTagRemoveResult struct {
	Results []ContactTagRemoveResult `json:"results"`
}

// ContactTagRemoveResult reports one pair of contact_tag_assignments.batch_remove.
type ContactTagRemoveResult struct {
	Outcome ContactTagRemoveOutcome `json:"outcome"` // removed: the contact no longer has the tag; unchanged: it did not have it.
}

// ContactTagRemoveOutcome is what contact_tag_assignments.batch_remove did to one pair.
type ContactTagRemoveOutcome string

const (
	ContactTagRemoveOutcomeRemoved   ContactTagRemoveOutcome = "removed"
	ContactTagRemoveOutcomeUnchanged ContactTagRemoveOutcome = "unchanged"
)

// Values returns the valid ContactTagRemoveOutcome values.
func (ContactTagRemoveOutcome) Values() []string {
	return []string{
		string(ContactTagRemoveOutcomeRemoved),
		string(ContactTagRemoveOutcomeUnchanged),
	}
}

type FetchContactTagGroupsInput struct {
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
}

type FetchContactTagGroupsOutput struct {
	Groups *ListPageContactTagGroup `json:"groups,omitzero"` // Groups ordered by sort, then by ID.
}

// One page of a list, selected by page number or by cursor.
type ListPageContactTagGroup struct {
	Data     []ContactTagGroup `json:"data"`      // Items of this page; never null.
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

type ContactTagGroup struct {
	ID             string                   `json:"id"`              // Group identifier.
	OrganizationID string                   `json:"organization_id"` // Organization that owns the group.
	Name           string                   `json:"name"`            // Name of the group.
	Selection      ContactTagGroupSelection `json:"selection"`       // How many tags from the group each contact may hold.
	IsArchive      bool                     `json:"is_archive"`      // Whether the group is archived.
	Sort           int                      `json:"sort"`            // Position in the group list. Lower numbers appear first.
	CreateAt       time.Time                `json:"create_at"`       // When the group was created.
	UpdateAt       time.Time                `json:"update_at"`       // When the group was last updated.
}

type ContactTagGroupSelection string

const (
	ContactTagGroupSelectionSingle   ContactTagGroupSelection = "single"
	ContactTagGroupSelectionMultiple ContactTagGroupSelection = "multiple"
)

// Values returns the valid ContactTagGroupSelection values.
func (ContactTagGroupSelection) Values() []string {
	return []string{
		string(ContactTagGroupSelectionSingle),
		string(ContactTagGroupSelectionMultiple),
	}
}

// Validate reports whether e is a defined ContactTagGroupSelection value.
func (e ContactTagGroupSelection) Validate() error {
	switch e {
	case ContactTagGroupSelectionSingle, ContactTagGroupSelectionMultiple:
		return nil
	default:
		return errors.New("invalid ContactTagGroupSelection: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactTagGroupSelection) String() string {
	return string(e)
}

type CreateContactTagGroupInput struct {
	Name      string                   `json:"name"`          // Group name, unique in the organization.
	Selection ContactTagGroupSelection `json:"selection"`     // Selection mode.
	Sort      int                      `json:"sort,omitzero"` // Lower numbers appear first.
}

type ArchiveContactTagGroupInput struct {
	ID string `json:"-"` // Group to archive.
}

type GetContactTagGroupInput struct {
	ID string `json:"-"` // Group to retrieve.
}

type GetContactTagGroupOutput struct {
	Group ContactTagGroup `json:"group"` // Contact tag group.
}

type ContactTagGroupConflictDetails struct {
	ConflictingContacts int `json:"conflicting_contacts"` // Contacts holding more than one tag that would be in the single-selection group.
}

type UpdateContactTagGroupInput struct {
	ID        string                              `json:"-"`                  // Group to update.
	Name      Patchable[string]                   `json:"name,omitzero"`      // New group name.
	Selection Patchable[ContactTagGroupSelection] `json:"selection,omitzero"` // New selection mode.
	Sort      Patchable[int]                      `json:"sort,omitzero"`      // New sort order.
}

type FetchContactTagsInput struct {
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
	Total      TotalMode `json:"-"`
	SearchTerm string    `json:"-"` // Free-text search query matched against searchable fields.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
	// Filter is the client-supplied filter group. Query and form parameters
	// use unpadded base64url-encoded JSON; JSON bodies use an object.
	Filter *Group `json:"-"`
}

type FetchContactTagsOutput struct {
	Tags ListPageContactTagListBrief `json:"tags"` // Page of contact tag definitions.
}

// One page of a list, selected by page number or by cursor.
type ListPageContactTagListBrief struct {
	Data     []ContactTagListBrief `json:"data"`      // Items of this page; never null.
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

type ContactTagListBrief struct {
	ID             string                    `json:"id"`                       // Tag identifier.
	Name           string                    `json:"name"`                     // Tag name.
	Description    string                    `json:"description"`              // Tag description, or empty when unset.
	IsArchive      bool                      `json:"is_archived"`              // Whether the tag is archived.
	CreateAt       time.Time                 `json:"create_at"`                // When the tag was created.
	UpdateAt       time.Time                 `json:"update_at"`                // When the tag was last updated.
	GroupID        *string                   `json:"group_id,omitzero"`        // Group identifier, when the tag belongs to a group.
	GroupSelection *ContactTagGroupSelection `json:"group_selection,omitzero"` // Selection mode of the tag's group.
}

type CreateContactTagInput struct {
	Name        string  `json:"name"`                 // Unique tag name.
	Description string  `json:"description,omitzero"` // Optional tag description.
	GroupID     *string `json:"group_id,omitzero"`    // Same-organization group.
}

// BatchInput is the request body of an atomic batch write: the items, each
// the single operation's body restricted to the fields it writes in the same
// transaction. Results and item errors refer to items by index.
type BatchInputBatchCreateContactTagItem struct {
	Items []BatchCreateContactTagItem `json:"items"`
}

// BatchCreateContactTagItem is one definition of contact_tags.batch_create.
type BatchCreateContactTagItem struct {
	Name        string  `json:"name"`                 // Unique tag name.
	Description string  `json:"description,omitzero"` // Optional tag description.
	GroupID     *string `json:"group_id,omitzero"`    // Same-organization group.
}

type ContactExpansionLimitDetails struct {
	Expansion string `json:"expansion"` // Query parameter requesting the oversized expansion.
	Limit     int    `json:"limit"`     // Maximum items per contact.
}

type FetchContactsInput struct {
	IDs               []string     `json:"-"` // Include only these contact identifiers.
	ExcludeIDs        []string     `json:"-"` // Exclude these contact identifiers.
	Kind              ContactKind  `json:"-"` // Filter by contact kind.
	IsVerified        *bool        `json:"-"` // Filter by whether the contact is linked to a verified account.
	Name              *string      `json:"-"` // Match contacts whose name contains this text.
	Phone             *string      `json:"-"` // Match primary phone numbers containing this text.
	PhoneExact        *string      `json:"-"` // Match the normalized primary phone exactly.
	HasPhone          *bool        `json:"-"` // Filter by whether a contact has any phone records.
	Email             *string      `json:"-"` // Match primary email addresses containing this text.
	TagIDs            []string     `json:"-"` // Match contacts assigned one or more of these tag identifiers.
	TagIDsConjunction *Conjunction `json:"-"` // Combine tag identifiers with OR or AND.
	SearchTerm        string       `json:"-"` // Free-text search query matched against searchable fields.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
	// Filter is the client-supplied filter group. Query and form parameters
	// use unpadded base64url-encoded JSON; JSON bodies use an object.
	Filter    *Group    `json:"-"`
	StartTime time.Time `json:"-"` // Include contacts created at or after this instant.
	EndTime   time.Time `json:"-"` // Include contacts created at or before this instant.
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
	Total          TotalMode `json:"-"`
	WithPhones     bool      `json:"-"` // Include each contact's primary phone.
	WithEmails     bool      `json:"-"` // Include each contact's primary email.
	WithTags       bool      `json:"-"` // Include each contact's tags and assignment details.
	WithAttributes bool      `json:"-"` // Include each contact's attributes.
}

// ContactKind represents the kind of contact (personal vs company).
type ContactKind string

const (
	ContactKindPersonal ContactKind = "personal"
	ContactKindCompany  ContactKind = "company"
)

// Values returns the valid ContactKind values.
func (ContactKind) Values() []string {
	return []string{
		string(ContactKindPersonal),
		string(ContactKindCompany),
	}
}

// Validate reports whether e is a defined ContactKind value.
func (e ContactKind) Validate() error {
	switch e {
	case ContactKindPersonal, ContactKindCompany:
		return nil
	default:
		return errors.New("invalid ContactKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactKind) String() string {
	return string(e)
}

type FetchContactsOutput struct {
	Contacts ListPageContactView `json:"contacts"` // Page of visible contacts.
}

// One page of a list, selected by page number or by cursor.
type ListPageContactView struct {
	Data     []ContactView `json:"data"`      // Items of this page; never null.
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

// Contact details returned by the contact list and detail endpoints.
type ContactView struct {
	ID             string      `json:"id"`                         // Contact identifier.
	CreateAt       time.Time   `json:"create_at"`                  // When the contact was created.
	UpdateAt       time.Time   `json:"update_at"`                  // When the contact was last updated.
	DeleteAt       time.Time   `json:"delete_at,omitzero"`         // When the contact was deleted, if applicable.
	OrganizationID string      `json:"organization_id"`            // Organization that owns the contact.
	OutletID       string      `json:"outlet_id,omitzero"`         // Home outlet, when assigned.
	CreateByUserID string      `json:"create_by_user_id,omitzero"` // User who created the contact, when recorded.
	Kind           ContactKind `json:"kind"`                       // Class of contact, which determines its profile.
	Name           string      `json:"name"`                       // Contact display name: the organization's label for the contact.
	UserName       string      `json:"user_name,omitzero"`         // Linked account's name, synced from identity; read-only.
	// Name to address the customer by: the account name of a verified
	// contact; absent otherwise, never the organization's label.
	AddressingName    string                  `json:"addressing_name,omitzero"`
	ProfileImage      string                  `json:"profile_image,omitzero"` // Reference to the contact's profile image, when set.
	Remark            string                  `json:"remark"`                 // Contact remark.
	LhdnMsic          string                  `json:"lhdn_msic,omitzero"`     // Five-digit MSIC code; company contacts only, absent when unset.
	PreferredLanguage string                  `json:"preferred_language"`     // Preferred language code, or empty when unset.
	IsVerified        bool                    `json:"is_verified"`            // Whether the contact is linked to a verified account.
	UserID            string                  `json:"user_id,omitzero"`       // Linked user account, when present.
	ReferrerID        string                  `json:"referrer_id,omitzero"`   // Referring contact, when present.
	Tags              []ContactTagAssignment  `json:"tags,omitzero"`          // Up to 100 visible tag assignments.
	Phones            []ContactPhoneBrief     `json:"phones,omitzero"`        // Primary phone, when present.
	Emails            []ContactEmailBrief     `json:"emails,omitzero"`        // Primary email, when present.
	Attributes        []ContactAttributeBrief `json:"attributes,omitzero"`    // Up to 100 visible attribute associations and definitions.
	Person            *ContactPersonProfile   `json:"person,omitzero"`        // Profile of a personal contact.
	Company           *ContactCompanyProfile  `json:"company,omitzero"`       // Profile of a company contact.
	// Tenant-defined field values by field key. Archived fields are omitted,
	// and sensitive fields appear only with crm.sensitive_field.read on the
	// contact's outlets.
	Fields       map[string]Value        `json:"fields,omitzero"`
	Capabilities ContactViewCapabilities `json:"capabilities"` // Row actions authorized for this caller.
}

type ContactTagAssignment struct {
	ID         string    `json:"id"`          // Assigned tag identifier.
	Name       string    `json:"name"`        // Assigned tag name.
	AssignedAt time.Time `json:"assigned_at"` // When the tag was assigned.
}

type ContactPhoneBrief struct {
	ID        string    `json:"id"`         // Phone record identifier.
	CreateAt  time.Time `json:"create_at"`  // When the phone record was created.
	UpdateAt  time.Time `json:"update_at"`  // When the phone record was last updated.
	Phone     string    `json:"phone"`      // Phone number with dialing code.
	IsPrimary bool      `json:"is_primary"` // Whether this is the primary phone.
	ContactID string    `json:"contact_id"` // Contact that owns the phone record.
}

type ContactEmailBrief struct {
	ID        string    `json:"id"`         // Email record identifier.
	CreateAt  time.Time `json:"create_at"`  // When the email record was created.
	UpdateAt  time.Time `json:"update_at"`  // When the email record was last updated.
	Email     string    `json:"email"`      // Email address.
	IsPrimary bool      `json:"is_primary"` // Whether this is the primary email.
	ContactID string    `json:"contact_id"` // Contact that owns the email record.
}

type ContactAttributeBrief struct {
	ID          string                     `json:"id"`           // Attribute association identifier.
	CreateAt    time.Time                  `json:"create_at"`    // When the attribute was assigned.
	UpdateAt    time.Time                  `json:"update_at"`    // When the association was last updated.
	ContactID   string                     `json:"contact_id"`   // Contact holding the attribute.
	AttributeID string                     `json:"attribute_id"` // Attribute definition identifier.
	Attribute   ContactAttributeDefinition `json:"attribute"`    // Definition of the assigned attribute.
}

type ContactAttributeDefinition struct {
	ID             string                    `json:"id"`              // Definition identifier.
	CreateAt       time.Time                 `json:"create_at"`       // When the definition was created.
	UpdateAt       time.Time                 `json:"update_at"`       // When the definition was last updated.
	OrganizationID string                    `json:"organization_id"` // Organization that owns the definition.
	Namespace      ContactAttributeNamespace `json:"namespace"`       // Namespace governing the definition.
	Kind           ContactAttributeKind      `json:"kind"`            // Attribute value kind.
	Name           string                    `json:"name"`            // Definition display name.
	IsEnabled      bool                      `json:"is_enabled"`      // Whether the definition is enabled.
	IsRequired     bool                      `json:"is_required"`     // Whether the definition is required.
	IsUnique       bool                      `json:"is_unique"`       // Whether values must be unique.
}

// ContactAttributeNamespace partitions attributes between built-in
// system attributes and tenant-defined custom attributes.
type ContactAttributeNamespace string

const (
	ContactAttributeNamespaceSystem ContactAttributeNamespace = "system"
	ContactAttributeNamespaceCustom ContactAttributeNamespace = "custom"
)

// Values returns the valid ContactAttributeNamespace values.
func (ContactAttributeNamespace) Values() []string {
	return []string{
		string(ContactAttributeNamespaceSystem),
		string(ContactAttributeNamespaceCustom),
	}
}

// Validate reports whether e is a defined ContactAttributeNamespace value.
func (e ContactAttributeNamespace) Validate() error {
	switch e {
	case ContactAttributeNamespaceSystem, ContactAttributeNamespaceCustom:
		return nil
	default:
		return errors.New("invalid ContactAttributeNamespace: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactAttributeNamespace) String() string {
	return string(e)
}

// The kind of value an attribute accepts: text, number, or a selection.
type ContactAttributeKind string

const (
	ContactAttributeKindText   ContactAttributeKind = "text"
	ContactAttributeKindNumber ContactAttributeKind = "number"
	ContactAttributeKindSelect ContactAttributeKind = "select"
)

// Values returns the valid ContactAttributeKind values.
func (ContactAttributeKind) Values() []string {
	return []string{
		string(ContactAttributeKindText),
		string(ContactAttributeKindNumber),
		string(ContactAttributeKindSelect),
	}
}

// Validate reports whether e is a defined ContactAttributeKind value.
func (e ContactAttributeKind) Validate() error {
	switch e {
	case ContactAttributeKindText, ContactAttributeKindNumber, ContactAttributeKindSelect:
		return nil
	default:
		return errors.New("invalid ContactAttributeKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactAttributeKind) String() string {
	return string(e)
}

type ContactPersonProfile struct {
	Birthday           string       `json:"birthday,omitzero"`            // Date of birth, when available.
	Gender             PersonGender `json:"gender,omitzero"`              // Recorded gender, when specified.
	Nationality        string       `json:"nationality,omitzero"`         // Nationality country code, when specified.
	CitizenshipCountry string       `json:"citizenship_country,omitzero"` // Citizenship country code, when specified.
	Ethnicity          string       `json:"ethnicity"`                    // Recorded ethnicity, or empty when unspecified.
}

// PersonGender records the contact's reported gender.
type PersonGender string

const (
	PersonGenderMale           PersonGender = "male"
	PersonGenderFemale         PersonGender = "female"
	PersonGenderNonBinary      PersonGender = "non_binary"
	PersonGenderOther          PersonGender = "other"
	PersonGenderPreferNotToSay PersonGender = "prefer_not_to_say"
)

// Values returns the valid PersonGender values.
func (PersonGender) Values() []string {
	return []string{
		string(PersonGenderMale),
		string(PersonGenderFemale),
		string(PersonGenderNonBinary),
		string(PersonGenderOther),
		string(PersonGenderPreferNotToSay),
	}
}

// Validate reports whether e is a defined PersonGender value.
func (e PersonGender) Validate() error {
	switch e {
	case PersonGenderMale, PersonGenderFemale, PersonGenderNonBinary, PersonGenderOther, PersonGenderPreferNotToSay:
		return nil
	default:
		return errors.New("invalid PersonGender: " + string(e))
	}
}

// String returns e as a plain string.
func (e PersonGender) String() string {
	return string(e)
}

type ContactCompanyProfile struct {
	IncorporationCountry string `json:"incorporation_country,omitzero"` // Incorporation country code, when specified.
}

type BooleanValue struct {
	Kind  Kind `json:"kind"`  // Always boolean.
	Value bool `json:"value"` // The answer.
}

// Kind identifies a scalar spec and its corresponding value.
type Kind string

// A calendar date written as YYYY-MM-DD.
type DateValue struct {
	Kind  Kind `json:"kind"`  // Always date.
	Value Date `json:"value"` // The calendar date.
}

// Date is a YYYY-MM-DD calendar date, year 0001 through 9999.
type Date string

// A decimal number written as text, for example "12.50", without a trailing point.
// A minus sign is allowed and leading zeros are not: "-5" and "12.50" are valid,
// "012" and "12." are not. The number of fractional digits is preserved.
type DecimalValue struct {
	Kind  Kind    `json:"kind"`  // Always decimal.
	Value Decimal `json:"value"` // The decimal in its submitted scale.
}

// Decimal is a plain decimal string: -?(0|[1-9][0-9]*)(\.[0-9]+)?, with no
// exponent, plus sign, leading zeros or negative zero. The submitted scale is
// part of the value.
type Decimal string

type EmailValue struct {
	Kind  Kind   `json:"kind"`  // Always email.
	Value string `json:"value"` // The email address.
}

type IntegerValue struct {
	Kind  Kind  `json:"kind"`  // Always integer.
	Value int64 `json:"value"` // The whole number.
}

// Order does not matter. Send an empty array for no selections.
type MultiChoiceValue struct {
	Kind  Kind     `json:"kind"`  // Always multi_choice.
	Value []string `json:"value"` // The selected option IDs, unordered.
}

type PhoneValue struct {
	Kind  Kind   `json:"kind"`  // Always phone.
	Value string `json:"value"` // The phone number. Include the calling code unless the question has a default region.
}

type SingleChoiceValue struct {
	Kind  Kind     `json:"kind"`  // Always single_choice.
	Value OptionID `json:"value"` // The selected option ID.
}

// OptionID is an opaque identifier scoped to a field and stable across
// revisions that preserve the option's meaning.
type OptionID string

type TextValue struct {
	Kind  Kind   `json:"kind"`  // Always text.
	Value string `json:"value"` // The text.
}

type ContactViewCapabilities struct {
	ID                     string `json:"id"`                        // Contact identifier.
	CanAttachmentReadStaff bool   `json:"can_attachment_read_staff"` // Whether staff attachments may be read.
	CanAttachmentShare     bool   `json:"can_attachment_share"`      // Whether contact attachments may be shared.
	CanCustomerRead        bool   `json:"can_customer_read"`         // Whether the caller may read the customer information for this contact.
	CanDelete              bool   `json:"can_delete"`                // Whether the caller may delete the contact.
	CanRead                bool   `json:"can_read"`                  // Whether the caller may read the contact.
	CanReference           bool   `json:"can_reference"`             // Whether the caller may reference the contact.
	CanStatementRead       bool   `json:"can_statement_read"`        // Whether the caller may read the contact statement.
	CanStatementShare      bool   `json:"can_statement_share"`       // Whether the caller may share the contact statement.
	CanUpdate              bool   `json:"can_update"`                // Whether the caller may update the contact.
	CanUpdateIdentity      bool   `json:"can_update_identity"`       // Whether the caller may update the contact's identity.
}

type ContactFieldArchivedDetails struct {
	FieldKey string `json:"field_key"` // Key of the archived field in the request.
}

type ContactFieldValueOccupiedDetails struct {
	FieldKey string `json:"field_key"` // Key of the unique field whose value another contact holds.
}

// Supply `person` or `company` to set profile details for the matching
// `kind`. Omitting profile details creates an empty profile.
type CreateContactInput struct {
	Kind              ContactKind `json:"kind"`                        // Person or company profile to create.
	Name              string      `json:"name"`                        // Contact display name.
	Remark            string      `json:"remark,omitzero"`             // Contact remark.
	LhdnMsic          string      `json:"lhdn_msic,omitzero"`          // Five-digit MSIC code; company contacts only.
	PreferredLanguage Language    `json:"preferred_language,omitzero"` // Preferred language tag.
	Phone             string      `json:"phone,omitzero"`              // Primary phone number.
	Email             string      `json:"email,omitzero"`              // Primary email address.
	// Tenant-defined field values by field key. Every active required field
	// needs a value.
	Fields      map[string]Value `json:"fields,omitzero"`
	Identifiers *IdentifierInput `json:"identifiers,omitzero"` // Sensitive identifiers by type. Needs crm.contact_identifier.write.
}

// IdentifierInput holds the sensitive identifiers to set on create. Needs
// crm.contact_identifier.write; responses never carry the values.
type IdentifierInput struct {
	MyNRIC     *string `json:"my_nric,omitzero"`     // Malaysian NRIC number.
	MyPassport *string `json:"my_passport,omitzero"` // Passport number, or COUNTRY:NUMBER when the issuing country is known.
	MyBRN      *string `json:"my_brn,omitzero"`      // Malaysian business registration number.
	MyLHDNTIN  *string `json:"my_lhdn_tin,omitzero"` // LHDN tax identification number.
}

// ContactMergedDetails identifies the surviving contact for CRM_CONTACT_MERGED.
type ContactMergedDetails struct {
	MergedInto   string  `json:"merged_into"`             // MergedInto is the stable public field.
	MergedIntoID *string `json:"merged_into_id,omitzero"` // MergedIntoID is an equivalent alias that the server always populates.
}

type RemoveContactTagAssignmentInput struct {
	ContactID string `json:"-"` // Contact whose membership to remove.
	TagID     string `json:"-"` // Organization tag to remove.
}

type AddContactTagAssignmentInput struct {
	ContactID string `json:"-"` // Contact to receive the tag.
	TagID     string `json:"-"` // Organization tag to assign.
}

type FetchContactByIDInput struct {
	ID             string `json:"-"` // Contact identifier.
	WithPhones     bool   `json:"-"` // Include the contact's primary phone.
	WithEmails     bool   `json:"-"` // Include the contact's primary email.
	WithTags       bool   `json:"-"` // Include the contact's tags and assignment details.
	WithAttributes bool   `json:"-"` // Include the contact's attributes.
}

type FetchContactByIDOutput struct {
	Contact ContactView `json:"contact"` // Visible contact.
}

// Omitted fields keep their values. Null clears the primary phone, email,
// remark or preferred language. The contact name must remain nonempty.
type PartialUpdateContactByIDInput struct {
	ID                string               `json:"-"`                           // Contact identifier.
	Name              Patchable[string]    `json:"name,omitzero"`               // Nonempty contact display name.
	Remark            Patchable[*string]   `json:"remark,omitzero"`             // Contact remark. Pass null to clear.
	LhdnMsic          Patchable[*string]   `json:"lhdn_msic,omitzero"`          // Company MSIC code. Pass null to clear.
	PreferredLanguage Patchable[*Language] `json:"preferred_language,omitzero"` // Language tag, or null to clear.
	Phone             Patchable[*string]   `json:"phone,omitzero"`              // Primary phone. Pass null to remove.
	Email             Patchable[*string]   `json:"email,omitzero"`              // Primary email. Pass null to remove.
	// Tenant-defined field values to set, by field key. Omitted fields keep
	// their values; a key cannot also appear in unset_fields.
	Fields      Patchable[map[string]Value] `json:"fields,omitzero"`
	UnsetFields Patchable[[]string]         `json:"unset_fields,omitzero"` // Keys of tenant-defined fields to clear. A required field cannot be cleared.
	// Sensitive identifiers as a JSON Merge Patch: a value sets its type, a
	// member null clears that type, and null clears every type. Needs
	// crm.contact_identifier.write.
	Identifiers Patchable[*IdentifierPatchInput] `json:"identifiers,omitzero"`
}

// IdentifierPatchInput is the merge patch of the identifiers: a value sets its
// type and a member null clears it.
type IdentifierPatchInput struct {
	MyNRIC     Patchable[*string] `json:"my_nric,omitzero"`     // Malaysian NRIC number.
	MyPassport Patchable[*string] `json:"my_passport,omitzero"` // Passport number, or COUNTRY:NUMBER when the issuing country is known.
	MyBRN      Patchable[*string] `json:"my_brn,omitzero"`      // Malaysian business registration number.
	MyLHDNTIN  Patchable[*string] `json:"my_lhdn_tin,omitzero"` // LHDN tax identification number.
}

type UnlinkContactAccountInput struct {
	ID     string `json:"-"`      // Contact identifier.
	Reason string `json:"reason"` // Why the account is taken off.
}

// BatchInput is the request body of an atomic batch write: the items, each
// the single operation's body restricted to the fields it writes in the same
// transaction. Results and item errors refer to items by index.
type BatchInputBatchCreateContactItem struct {
	Items []BatchCreateContactItem `json:"items"`
}

// BatchCreateContactItem is one contact of contacts.batch_create: the single
// create's fields without the profile image and attributes.
type BatchCreateContactItem struct {
	Kind              ContactKind `json:"kind"`                        // Person or company profile to create.
	Name              string      `json:"name"`                        // Contact display name.
	Remark            string      `json:"remark,omitzero"`             // Contact remark.
	LhdnMsic          string      `json:"lhdn_msic,omitzero"`          // Five-digit MSIC code; company contacts only.
	PreferredLanguage Language    `json:"preferred_language,omitzero"` // Preferred language tag.
	Phone             string      `json:"phone,omitzero"`              // Primary phone number.
	Email             string      `json:"email,omitzero"`              // Primary email address.
	// Tenant-defined field values by field key. Every active required field
	// needs a value.
	Fields map[string]Value `json:"fields,omitzero"`
}

type ListDealsInput struct {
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
	Filter     *Group  `json:"-"`
	PipelineID *string `json:"-"` // List deals in this pipeline. Supply at most once.
	StageID    *string `json:"-"` // List deals in this stage. Supply at most once.
	Query      string  `json:"-"` // Case-insensitive substring of the deal, visible pipeline, or visible stage name.
}

type ListDealsOutput struct {
	Deals ListPageDealBrief `json:"deals"` // Page of deals in the caller's scope.
}

// One page of a list, selected by page number or by cursor.
type ListPageDealBrief struct {
	Data     []DealBrief `json:"data"`      // Items of this page; never null.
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

type DealBrief struct {
	SourceLeadID *string                      `json:"source_lead_id,omitzero"` // Source lead, when readable.
	ID           string                       `json:"id"`                      // Deal identifier.
	Name         string                       `json:"name"`                    // Deal name.
	PipelineID   string                       `json:"pipeline_id"`             // ID of the pipeline containing the deal.
	StageID      string                       `json:"stage_id"`                // ID of the deal's current stage.
	Pipeline     DealPipeline                 `json:"pipeline"`                // Current pipeline reference.
	Stage        DealStage                    `json:"stage"`                   // Current stage reference within the pipeline.
	Type         SalesPipelineDealType        `json:"type,omitzero"`           // New or existing business, when specified.
	Priority     SalesPipelineDealPriority    `json:"priority,omitzero"`       // Deal priority, when specified.
	Currency     *string                      `json:"currency"`                // ISO 4217 currency of the deal.
	Amount       string                       `json:"amount,omitzero"`         // Amount in the deal's currency, when set.
	CloseDate    string                       `json:"close_date,omitzero"`     // Expected close date, when set.
	Outcome      SalesPipelineOutcome         `json:"outcome"`                 // Whether the deal is open, won or lost.
	LostReason   *SalesPipelineDealLostReason `json:"lost_reason,omitzero"`    // Why the deal was lost, when recorded.
	ClosedAt     *time.Time                   `json:"closed_at,omitzero"`      // Time the deal was won or lost, in UTC.
	OwnerID      string                       `json:"owner_id,omitzero"`       // User ID of the staff member who owns the deal.
	OutletID     string                       `json:"outlet_id,omitzero"`      // Home outlet; absent for an organization-wide deal.
	CreateAt     time.Time                    `json:"create_at"`               // Creation time in UTC.
	UpdateAt     time.Time                    `json:"update_at"`               // Last update time in UTC.
	// Revision is the deal's opaque strong entity tag, quotes included. Send it
	// unchanged as If-Match to update the deal; any write to the deal changes
	// it.
	Revision string `json:"revision"`
}

type DealPipeline struct {
	ID   string `json:"id"`   // ID of the deal's pipeline.
	Name string `json:"name"` // Current pipeline name.
}

type DealStage struct {
	ID       string `json:"id"`       // ID of the deal's stage.
	Name     string `json:"name"`     // Current stage name.
	Sequence uint64 `json:"sequence"` // Zero-based position within the pipeline.
}

// SalesPipelineDealType distinguishes new acquisitions from
// existing-customer expansion deals.
type SalesPipelineDealType string

const (
	SalesPipelineDealTypeNew      SalesPipelineDealType = "new"
	SalesPipelineDealTypeExisting SalesPipelineDealType = "existing"
)

// Values returns the valid SalesPipelineDealType values.
func (SalesPipelineDealType) Values() []string {
	return []string{
		string(SalesPipelineDealTypeNew),
		string(SalesPipelineDealTypeExisting),
	}
}

// Validate reports whether e is a defined SalesPipelineDealType value.
func (e SalesPipelineDealType) Validate() error {
	switch e {
	case SalesPipelineDealTypeNew, SalesPipelineDealTypeExisting:
		return nil
	default:
		return errors.New("invalid SalesPipelineDealType: " + string(e))
	}
}

// String returns e as a plain string.
func (e SalesPipelineDealType) String() string {
	return string(e)
}

// SalesPipelineDealPriority is the urgency level applied to a deal.
type SalesPipelineDealPriority string

const (
	SalesPipelineDealPriorityLow    SalesPipelineDealPriority = "low"
	SalesPipelineDealPriorityMedium SalesPipelineDealPriority = "medium"
	SalesPipelineDealPriorityHigh   SalesPipelineDealPriority = "high"
)

// Values returns the valid SalesPipelineDealPriority values.
func (SalesPipelineDealPriority) Values() []string {
	return []string{
		string(SalesPipelineDealPriorityLow),
		string(SalesPipelineDealPriorityMedium),
		string(SalesPipelineDealPriorityHigh),
	}
}

// Validate reports whether e is a defined SalesPipelineDealPriority value.
func (e SalesPipelineDealPriority) Validate() error {
	switch e {
	case SalesPipelineDealPriorityLow, SalesPipelineDealPriorityMedium, SalesPipelineDealPriorityHigh:
		return nil
	default:
		return errors.New("invalid SalesPipelineDealPriority: " + string(e))
	}
}

// String returns e as a plain string.
func (e SalesPipelineDealPriority) String() string {
	return string(e)
}

// SalesPipelineOutcome is set by the stage and copied to each deal on placement.
type SalesPipelineOutcome string

const (
	SalesPipelineOutcomeOpen SalesPipelineOutcome = "open"
	SalesPipelineOutcomeWon  SalesPipelineOutcome = "won"
	SalesPipelineOutcomeLost SalesPipelineOutcome = "lost"
)

// Values returns the valid SalesPipelineOutcome values.
func (SalesPipelineOutcome) Values() []string {
	return []string{
		string(SalesPipelineOutcomeOpen),
		string(SalesPipelineOutcomeWon),
		string(SalesPipelineOutcomeLost),
	}
}

// Validate reports whether e is a defined SalesPipelineOutcome value.
func (e SalesPipelineOutcome) Validate() error {
	switch e {
	case SalesPipelineOutcomeOpen, SalesPipelineOutcomeWon, SalesPipelineOutcomeLost:
		return nil
	default:
		return errors.New("invalid SalesPipelineOutcome: " + string(e))
	}
}

// String returns e as a plain string.
func (e SalesPipelineOutcome) String() string {
	return string(e)
}

// SalesPipelineDealLostReason is optional even for lost deals classified in bulk.
type SalesPipelineDealLostReason string

const (
	SalesPipelineDealLostReasonPrice      SalesPipelineDealLostReason = "price"
	SalesPipelineDealLostReasonCompetitor SalesPipelineDealLostReason = "competitor"
	SalesPipelineDealLostReasonTiming     SalesPipelineDealLostReason = "timing"
	SalesPipelineDealLostReasonNoResponse SalesPipelineDealLostReason = "no_response"
	SalesPipelineDealLostReasonNotAFit    SalesPipelineDealLostReason = "not_a_fit"
	SalesPipelineDealLostReasonOther      SalesPipelineDealLostReason = "other"
)

// Values returns the valid SalesPipelineDealLostReason values.
func (SalesPipelineDealLostReason) Values() []string {
	return []string{
		string(SalesPipelineDealLostReasonPrice),
		string(SalesPipelineDealLostReasonCompetitor),
		string(SalesPipelineDealLostReasonTiming),
		string(SalesPipelineDealLostReasonNoResponse),
		string(SalesPipelineDealLostReasonNotAFit),
		string(SalesPipelineDealLostReasonOther),
	}
}

// Validate reports whether e is a defined SalesPipelineDealLostReason value.
func (e SalesPipelineDealLostReason) Validate() error {
	switch e {
	case SalesPipelineDealLostReasonPrice, SalesPipelineDealLostReasonCompetitor, SalesPipelineDealLostReasonTiming, SalesPipelineDealLostReasonNoResponse, SalesPipelineDealLostReasonNotAFit, SalesPipelineDealLostReasonOther:
		return nil
	default:
		return errors.New("invalid SalesPipelineDealLostReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e SalesPipelineDealLostReason) String() string {
	return string(e)
}

// OutletRequiredDetails locates the outlet a request must name.
type OutletRequiredDetails struct {
	Pointer *string `json:"pointer,omitzero"`
}

// The deal is homed at the selected outlet, or at the caller's only deal-write
// outlet when none is selected.
type CreateSalesPipelineDealInput struct {
	PipelineID string                    `json:"pipeline_id"`       // Pipeline that holds the deal.
	StageID    string                    `json:"stage_id"`          // Initial stage; it must belong to the pipeline.
	Currency   *string                   `json:"currency,omitzero"` // ISO 4217 code. Defaults to the organization currency or MYR.
	Type       SalesPipelineDealType     `json:"type,omitzero"`     // New or existing business.
	Priority   SalesPipelineDealPriority `json:"priority,omitzero"` // Deal priority.
	Remark     string                    `json:"remark,omitzero"`   // Deal remark of at most 500 characters.
	// The deal's home outlet. Required if the caller can write deals at several
	// outlets and has not selected one.
	OutletID string `json:"outlet_id,omitzero"`
}

type GetDealInput struct {
	ID string `json:"-"` // Deal identifier.
}

type GetDealOutput struct {
	Deal Deal `json:"deal"` // Deal with its current pipeline and stage.
}

type Deal struct {
	SourceLeadID *string                      `json:"source_lead_id,omitzero"` // Source lead, when readable.
	ID           string                       `json:"id"`                      // Deal identifier.
	Name         string                       `json:"name"`                    // Deal name.
	PipelineID   string                       `json:"pipeline_id"`             // ID of the pipeline containing the deal.
	StageID      string                       `json:"stage_id"`                // ID of the deal's current stage.
	Pipeline     DealPipeline                 `json:"pipeline"`                // Current pipeline reference.
	Stage        DealStage                    `json:"stage"`                   // Current stage reference within the pipeline.
	Type         SalesPipelineDealType        `json:"type,omitzero"`           // New or existing business, when specified.
	Priority     SalesPipelineDealPriority    `json:"priority,omitzero"`       // Deal priority, when specified.
	Currency     *string                      `json:"currency"`                // ISO 4217 currency of the deal.
	Amount       string                       `json:"amount,omitzero"`         // Amount in the deal's currency, when set.
	CloseDate    string                       `json:"close_date,omitzero"`     // Expected close date, when set.
	Outcome      SalesPipelineOutcome         `json:"outcome"`                 // Whether the deal is open, won or lost.
	LostReason   *SalesPipelineDealLostReason `json:"lost_reason,omitzero"`    // Why the deal was lost, when recorded.
	ClosedAt     *time.Time                   `json:"closed_at,omitzero"`      // Time the deal was won or lost, in UTC.
	OwnerID      string                       `json:"owner_id,omitzero"`       // User ID of the staff member who owns the deal.
	OutletID     string                       `json:"outlet_id,omitzero"`      // Home outlet; absent for an organization-wide deal.
	CreateAt     time.Time                    `json:"create_at"`               // Creation time in UTC.
	UpdateAt     time.Time                    `json:"update_at"`               // Last update time in UTC.
	// Revision is the deal's opaque strong entity tag, quotes included. Send it
	// unchanged as If-Match to update the deal; any write to the deal changes
	// it.
	Revision string `json:"revision"`
	Remark   string `json:"remark,omitzero"` // Deal remark, when present.
}

// An omitted field keeps its value and null clears it. A remark keeps 1 to 500
// characters after trimming each line.
type UpdateDealInput struct {
	ID       string                                `json:"-"`                 // Deal identifier.
	StageID  Patchable[string]                     `json:"stage_id,omitzero"` // Target stage; it must belong to the deal's current pipeline.
	Priority Patchable[*SalesPipelineDealPriority] `json:"priority,omitzero"` // Deal priority; null clears it.
	Type     Patchable[*SalesPipelineDealType]     `json:"type,omitzero"`     // New or existing business; null clears it.
	Remark   Patchable[*string]                    `json:"remark,omitzero"`   // Deal remark; null clears it.
	Currency Patchable[*string]                    `json:"currency,omitzero"` // Supplying a different currency or null fails validation.
}

type DealRevisionOutput struct {
	Revision string `json:"revision"` // The deal's revision after the request, for the next If-Match.
}

type ListDealContactsInput struct {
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
	ID     string `json:"-"` // Deal identifier.
}

type ListDealContactsOutput struct {
	Contacts *ListPageDealContact `json:"contacts,omitzero"` // Linked contacts the caller may read.
}

// One page of a list, selected by page number or by cursor.
type ListPageDealContact struct {
	Data     []DealContact `json:"data"`      // Items of this page; never null.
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

// DealContact is a contact linked to a deal.
type DealContact struct {
	ContactID string `json:"contact_id"` // Linked contact.
	Name      string `json:"name"`       // Contact's current name.
}

// FeedParams is the input of a feed route: the selected types, by exact name. Repeat the parameter or separate names with commas. A run route's
// input embeds it (FeedHandlerOf).
type FeedParams struct {
	Types []string `json:"-"`
}

type ContactCreated struct {
	ID             string          `json:"id"`
	Type           string          `json:"type"`
	Timestamp      time.Time       `json:"timestamp"`
	OrganizationID string          `json:"organization_id"`
	Data           ContactSnapshot `json:"data"`
}

type ContactSnapshot struct {
	ID         string      `json:"id"`                   // Contact identifier.
	Revision   int64       `json:"revision"`             // Monotonic feed revision.
	Kind       ContactKind `json:"kind"`                 // Personal or company contact.
	Archived   bool        `json:"is_archived"`          // Whether the contact is archived.
	MergeCount int64       `json:"merge_count,omitzero"` // Number of merges directly into this contact.
}

type ContactDeleted struct {
	ID             string      `json:"id"`
	Type           string      `json:"type"`
	Timestamp      time.Time   `json:"timestamp"`
	OrganizationID string      `json:"organization_id"`
	Data           FeedDeleted `json:"data"`
}

// Deleted is the data of a deleted event: the entity's last revision + 1.
type FeedDeleted struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
}

// ContactMergedEvent replaces a deletion for a merged loser. Only readers of both
// ends receive merged_into_id; loser-only readers invalidate by ID and revision.
type ContactMergedEvent struct {
	ID             string     `json:"id"`
	Type           string     `json:"type"`
	Timestamp      time.Time  `json:"timestamp"`
	OrganizationID string     `json:"organization_id"`
	Data           FeedMerged `json:"data"`
}

// Merged invalidates the loser. The target is omitted, never null, unless the
// reader can see both ends of the redirect.
type FeedMerged struct {
	ID           string  `json:"id"`
	MergedIntoID *string `json:"merged_into_id,omitzero"`
	Revision     int64   `json:"revision"`
}

type ContactUpdated struct {
	ID             string                 `json:"id"`
	Type           string                 `json:"type"`
	Timestamp      time.Time              `json:"timestamp"`
	OrganizationID string                 `json:"organization_id"`
	Data           UpdatedContactSnapshot `json:"data"`
}

// Updated is the data of an updated event: a patch from the document at
// BaseRevision to the document at Revision. T is the entity DTO the patch
// applies to. Object is the full DTO after the change, set on webhooks only.
type UpdatedContactSnapshot struct {
	ID           string            `json:"id"`
	BaseRevision int64             `json:"base_revision"`
	Revision     int64             `json:"revision"`
	Patch        []json.RawMessage `json:"patch"`
	Object       *ContactSnapshot  `json:"object,omitzero"`
}

type DealCreated struct {
	ID             string       `json:"id"`
	Type           string       `json:"type"`
	Timestamp      time.Time    `json:"timestamp"`
	OrganizationID string       `json:"organization_id"`
	Data           DealSnapshot `json:"data"`
}

type DealSnapshot struct {
	ID         string `json:"id"`          // Deal identifier.
	Revision   int64  `json:"revision"`    // Monotonic feed revision.
	PipelineID string `json:"pipeline_id"` // Pipeline holding the deal.
	StageID    string `json:"stage_id"`    // Current stage in that pipeline.
}

type DealDeleted struct {
	ID             string      `json:"id"`
	Type           string      `json:"type"`
	Timestamp      time.Time   `json:"timestamp"`
	OrganizationID string      `json:"organization_id"`
	Data           FeedDeleted `json:"data"`
}

type DealUpdated struct {
	ID             string              `json:"id"`
	Type           string              `json:"type"`
	Timestamp      time.Time           `json:"timestamp"`
	OrganizationID string              `json:"organization_id"`
	Data           UpdatedDealSnapshot `json:"data"`
}

// Updated is the data of an updated event: a patch from the document at
// BaseRevision to the document at Revision. T is the entity DTO the patch
// applies to. Object is the full DTO after the change, set on webhooks only.
type UpdatedDealSnapshot struct {
	ID           string            `json:"id"`
	BaseRevision int64             `json:"base_revision"`
	Revision     int64             `json:"revision"`
	Patch        []json.RawMessage `json:"patch"`
	Object       *DealSnapshot     `json:"object,omitzero"`
}

type SegmentMembershipCreated struct {
	ID             string                    `json:"id"`
	Type           string                    `json:"type"`
	Timestamp      time.Time                 `json:"timestamp"`
	OrganizationID string                    `json:"organization_id"`
	Data           SegmentMembershipSnapshot `json:"data"`
}

type SegmentMembershipSnapshot struct {
	ID               string                  `json:"id"`                // Membership identifier; a new stint gets a new one.
	SegmentID        string                  `json:"segment_id"`        // Segment holding the contact.
	ContactID        string                  `json:"contact_id"`        // Member contact.
	Source           SegmentMembershipSource `json:"source"`            // Manual edit or evaluation.
	Cause            SegmentMembershipCause  `json:"cause"`             // Why the member entered; never why a frame was delivered.
	CriteriaRevision int64                   `json:"criteria_revision"` // Segment criteria revision when the member entered.
	EnteredAt        time.Time               `json:"entered_at"`        // When the member entered.
	Revision         int64                   `json:"revision"`          // Monotonic feed revision.
}

type SegmentMembershipSource string

const (
	SegmentMembershipSourceManual     SegmentMembershipSource = "manual"
	SegmentMembershipSourceEvaluation SegmentMembershipSource = "evaluation"
)

// Values returns the valid SegmentMembershipSource values.
func (SegmentMembershipSource) Values() []string {
	return []string{
		string(SegmentMembershipSourceManual),
		string(SegmentMembershipSourceEvaluation),
	}
}

// Validate reports whether e is a defined SegmentMembershipSource value.
func (e SegmentMembershipSource) Validate() error {
	switch e {
	case SegmentMembershipSourceManual, SegmentMembershipSourceEvaluation:
		return nil
	default:
		return errors.New("invalid SegmentMembershipSource: " + string(e))
	}
}

// String returns e as a plain string.
func (e SegmentMembershipSource) String() string {
	return string(e)
}

// SegmentMembershipCause is why the member entered. It is fixed at insert and
// repeated unchanged when the row is re-emitted.
type SegmentMembershipCause string

const (
	SegmentMembershipCauseManual            SegmentMembershipCause = "manual"
	SegmentMembershipCauseInitialEvaluation SegmentMembershipCause = "initial_evaluation"
	SegmentMembershipCauseCriteriaChange    SegmentMembershipCause = "criteria_change"
	SegmentMembershipCauseDataChange        SegmentMembershipCause = "data_change"
)

// Values returns the valid SegmentMembershipCause values.
func (SegmentMembershipCause) Values() []string {
	return []string{
		string(SegmentMembershipCauseManual),
		string(SegmentMembershipCauseInitialEvaluation),
		string(SegmentMembershipCauseCriteriaChange),
		string(SegmentMembershipCauseDataChange),
	}
}

// Validate reports whether e is a defined SegmentMembershipCause value.
func (e SegmentMembershipCause) Validate() error {
	switch e {
	case SegmentMembershipCauseManual, SegmentMembershipCauseInitialEvaluation, SegmentMembershipCauseCriteriaChange, SegmentMembershipCauseDataChange:
		return nil
	default:
		return errors.New("invalid SegmentMembershipCause: " + string(e))
	}
}

// String returns e as a plain string.
func (e SegmentMembershipCause) String() string {
	return string(e)
}

type SegmentMembershipDeleted struct {
	ID             string      `json:"id"`
	Type           string      `json:"type"`
	Timestamp      time.Time   `json:"timestamp"`
	OrganizationID string      `json:"organization_id"`
	Data           FeedDeleted `json:"data"`
}

type SegmentMembershipUpdated struct {
	ID             string                           `json:"id"`
	Type           string                           `json:"type"`
	Timestamp      time.Time                        `json:"timestamp"`
	OrganizationID string                           `json:"organization_id"`
	Data           UpdatedSegmentMembershipSnapshot `json:"data"`
}

// Updated is the data of an updated event: a patch from the document at
// BaseRevision to the document at Revision. T is the entity DTO the patch
// applies to. Object is the full DTO after the change, set on webhooks only.
type UpdatedSegmentMembershipSnapshot struct {
	ID           string                     `json:"id"`
	BaseRevision int64                      `json:"base_revision"`
	Revision     int64                      `json:"revision"`
	Patch        []json.RawMessage          `json:"patch"`
	Object       *SegmentMembershipSnapshot `json:"object,omitzero"`
}

type FetchContactSnapshotsInput struct {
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
}

type FetchContactSnapshotsOutput struct {
	Contacts *ListPageContactSnapshot `json:"contacts,omitzero"` // Visible contact snapshots in ID order.
}

// One page of a list, selected by page number or by cursor.
type ListPageContactSnapshot struct {
	Data     []ContactSnapshot `json:"data"`      // Items of this page; never null.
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

type FetchDealSnapshotsInput struct {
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
}

type FetchDealSnapshotsOutput struct {
	Deals *ListPageDealSnapshot `json:"deals,omitzero"` // Visible deal snapshots in ID order.
}

// One page of a list, selected by page number or by cursor.
type ListPageDealSnapshot struct {
	Data     []DealSnapshot `json:"data"`      // Items of this page; never null.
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

type FieldDefinitionLimitDetails struct {
	Limit int `json:"limit"` // Definitions allowed: 100 active, or 300 in total including archived.
}

type CreateFieldDefinitionInput struct {
	ObjectType   FieldObjectType   `json:"object_type"`   // Object type the field belongs to. Immutable.
	Key          string            `json:"key"`           // Lowercase snake_case key, unique per object type including archived fields. Immutable.
	Label        map[string]string `json:"label"`         // Field label by locale.
	Spec         FieldSpec         `json:"spec"`          // Value constraints.
	IsRequired   bool              `json:"is_required"`   // Require a value when a user creates a record. Can be turned off later, never on.
	IsUnique     bool              `json:"is_unique"`     // Reserve each value for one record. Can be turned off later, never on.
	IsFilterable bool              `json:"is_filterable"` // Allow list filters on the field. Fixed at creation.
	Sensitivity  Sensitivity       `json:"sensitivity"`   // Sensitive fields need the sensitive field keys and cannot be required or filterable. Fixed at creation.
}

// FieldObjectType names an object type that carries tenant-defined fields.
type FieldObjectType string

const (
	FieldObjectTypeContact FieldObjectType = "contact"
)

// Values returns the valid FieldObjectType values.
func (FieldObjectType) Values() []string {
	return []string{
		string(FieldObjectTypeContact),
	}
}

type BooleanFieldSpec struct {
	Kind           Kind `json:"kind"`                      // Always boolean.
	IsTrueRequired bool `json:"is_true_required,omitzero"` // Accept only true. Absent means false.
}

type DateFieldSpec struct {
	Kind Kind  `json:"kind"`         // Always date.
	Min  *Date `json:"min,omitzero"` // Earliest date allowed, inclusive.
	Max  *Date `json:"max,omitzero"` // Latest date allowed, inclusive.
}

type DecimalFieldSpec struct {
	Kind     Kind     `json:"kind"`         // Always decimal.
	MaxScale int      `json:"max_scale"`    // Most fraction digits allowed. Values are never rounded.
	Min      *Decimal `json:"min,omitzero"` // Smallest value allowed, inclusive.
	Max      *Decimal `json:"max,omitzero"` // Largest value allowed, inclusive.
}

type EmailFieldSpec struct {
	Kind Kind `json:"kind"` // Always email.
}

type IntegerFieldSpec struct {
	Kind Kind   `json:"kind"`         // Always integer.
	Min  *int64 `json:"min,omitzero"` // Smallest value allowed, inclusive.
	Max  *int64 `json:"max,omitzero"` // Largest value allowed, inclusive.
}

type MultiChoiceFieldSpec struct {
	Kind          Kind       `json:"kind"`                    // Always multi_choice.
	Options       []OptionID `json:"options"`                 // Selectable option IDs in display order.
	MinSelections int        `json:"min_selections,omitzero"` // Fewest options to select. Absent means zero.
	MaxSelections *int       `json:"max_selections,omitzero"` // Most options to select. Absent means every option.
}

type PhoneFieldSpec struct {
	Kind          Kind   `json:"kind"`                    // Always phone.
	DefaultRegion string `json:"default_region,omitzero"` // MY or SG. Omit to require international input.
}

type SingleChoiceFieldSpec struct {
	Kind    Kind       `json:"kind"`    // Always single_choice.
	Options []OptionID `json:"options"` // Selectable option IDs in display order.
}

type TextFieldSpec struct {
	Kind      Kind `json:"kind"`                // Always text.
	MinLength int  `json:"min_length,omitzero"` // Fewest code points allowed. Absent means zero.
	MaxLength int  `json:"max_length"`          // Most code points allowed.
}

// Sensitivity classifies how a field's values are exposed.
type Sensitivity string

const (
	SensitivityNormal    Sensitivity = "normal"
	SensitivitySensitive Sensitivity = "sensitive"
)

// Values returns the valid Sensitivity values.
func (Sensitivity) Values() []string {
	return []string{
		string(SensitivityNormal),
		string(SensitivitySensitive),
	}
}

type UpdateFieldDefinitionInput struct {
	ID         string                       `json:"-"`                    // Definition to update.
	Label      Patchable[map[string]string] `json:"label,omitzero"`       // New label by locale.
	IsRequired Patchable[bool]              `json:"is_required,omitzero"` // Set false to stop requiring a value; true is refused unless already set.
	IsUnique   Patchable[bool]              `json:"is_unique,omitzero"`   // Set false to stop reserving values; true is refused unless already set.
}

type ArchiveFieldDefinitionInput struct {
	ID string `json:"-"` // Definition to archive.
}

type UnarchiveFieldDefinitionInput struct {
	ID string `json:"-"` // Definition to restore.
}

type GetFieldSchemaInput struct {
	ObjectType   FieldObjectType `json:"-"` // Object type whose field schema to read.
	WithArchived bool            `json:"-"` // Also return archived definitions. Requires crm.field_schema.read.
}

type GetFieldSchemaOutput struct {
	Schema FieldSchema `json:"schema"` // Field schema at its current revision.
}

// FieldSchema is the consistent set of an object type's definitions at one
// schema revision.
type FieldSchema struct {
	ObjectType     FieldObjectType   `json:"object_type"`     // Object type the definitions belong to.
	SchemaRevision int64             `json:"schema_revision"` // Advances on every definition change.
	Definitions    []FieldDefinition `json:"definitions"`     // Definitions in creation order.
}

// FieldDefinition is a tenant-defined field as discovery returns it.
type FieldDefinition struct {
	ID           string              `json:"id"`                     // Immutable field identity.
	Key          string              `json:"key"`                    // Immutable lowercase snake_case key, unique per object type.
	Label        map[string]string   `json:"label"`                  // Field label by locale.
	Spec         FieldSpec           `json:"spec"`                   // Value constraints.
	OptionLabels []ChoiceOptionLabel `json:"option_labels,omitzero"` // Option labels in the spec's option order. Present for choice fields.
	IsRequired   bool                `json:"is_required"`            // A value is required when a user creates a record.
	IsUnique     bool                `json:"is_unique"`              // Each value is reserved for one record.
	IsFilterable bool                `json:"is_filterable"`          // Records can be filtered on the field.
	Sensitivity  Sensitivity         `json:"sensitivity"`            // Sensitive values need separate read and write permission.
	IsArchive    bool                `json:"is_archive"`             // Archived definitions keep their key and identity and are hidden from records.
}

// ChoiceOptionLabel is the label of one option of a choice field.
type ChoiceOptionLabel struct {
	Option OptionID          `json:"option"` // Option the label names, as listed in the spec.
	Label  map[string]string `json:"label"`  // Label by locale.
}

type ListLeadsInput struct {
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
	SortBy             string            `json:"-"`
	IsUnassigned       bool              `json:"-"` // Only leads without an owner.
	Status             LeadStatus        `json:"-"` // Filter by work status.
	InvalidReason      LeadInvalidReason `json:"-"` // Filter by the reason staff marked a lead invalid.
	Resolution         LeadResolution    `json:"-"` // Filter by contact resolution.
	OwnerID            *string           `json:"-"` // Filter by owner.
	OutletID           *string           `json:"-"` // Filter by outlet.
	ContactID          *string           `json:"-"` // Filter by contact.
	SourceDefinitionID *string           `json:"-"` // Filter by form.
}

type LeadStatus string

const (
	LeadStatusNew       LeadStatus = "new"
	LeadStatusContacted LeadStatus = "contacted"
	LeadStatusQualified LeadStatus = "qualified"
	LeadStatusInvalid   LeadStatus = "invalid"
)

// Values returns the valid LeadStatus values.
func (LeadStatus) Values() []string {
	return []string{
		string(LeadStatusNew),
		string(LeadStatusContacted),
		string(LeadStatusQualified),
		string(LeadStatusInvalid),
	}
}

// Validate reports whether e is a defined LeadStatus value.
func (e LeadStatus) Validate() error {
	switch e {
	case LeadStatusNew, LeadStatusContacted, LeadStatusQualified, LeadStatusInvalid:
		return nil
	default:
		return errors.New("invalid LeadStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e LeadStatus) String() string {
	return string(e)
}

type LeadInvalidReason string

const (
	LeadInvalidReasonDuplicate     LeadInvalidReason = "duplicate"
	LeadInvalidReasonUnreachable   LeadInvalidReason = "unreachable"
	LeadInvalidReasonNotInterested LeadInvalidReason = "not_interested"
	LeadInvalidReasonSpam          LeadInvalidReason = "spam"
	LeadInvalidReasonOther         LeadInvalidReason = "other"
)

// Values returns the valid LeadInvalidReason values.
func (LeadInvalidReason) Values() []string {
	return []string{
		string(LeadInvalidReasonDuplicate),
		string(LeadInvalidReasonUnreachable),
		string(LeadInvalidReasonNotInterested),
		string(LeadInvalidReasonSpam),
		string(LeadInvalidReasonOther),
	}
}

// String returns e as a plain string.
func (e LeadInvalidReason) String() string {
	return string(e)
}

// LeadResolution is the contact state of a lead, apart from its sales status.
type LeadResolution string

const (
	LeadResolutionLinked     LeadResolution = "linked"
	LeadResolutionCreated    LeadResolution = "created"
	LeadResolutionUnresolved LeadResolution = "unresolved"
)

// Values returns the valid LeadResolution values.
func (LeadResolution) Values() []string {
	return []string{
		string(LeadResolutionLinked),
		string(LeadResolutionCreated),
		string(LeadResolutionUnresolved),
	}
}

// Validate reports whether e is a defined LeadResolution value.
func (e LeadResolution) Validate() error {
	switch e {
	case LeadResolutionLinked, LeadResolutionCreated, LeadResolutionUnresolved:
		return nil
	default:
		return errors.New("invalid LeadResolution: " + string(e))
	}
}

// String returns e as a plain string.
func (e LeadResolution) String() string {
	return string(e)
}

type ListLeadsOutput struct {
	Leads *ListPageLead `json:"leads,omitzero"` // Leads, newest first unless sort=attention.
}

// One page of a list, selected by page number or by cursor.
type ListPageLead struct {
	Data     []Lead `json:"data"`      // Items of this page; never null.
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

type Lead struct {
	DealID             *string               `json:"deal_id,omitzero"`              // Converted deal, when readable.
	ID                 string                `json:"id"`                            // Lead identifier.
	OutletID           string                `json:"outlet_id"`                     // Outlet that owns the lead.
	SourceKind         LeadSourceKind        `json:"source_kind"`                   // Kind of source that produced the lead.
	SourceID           string                `json:"source_id"`                     // Source record, such as the form response.
	SourceDefinitionID *string               `json:"source_definition_id,omitzero"` // Form of a form response.
	SourceRevisionID   *string               `json:"source_revision_id,omitzero"`   // Form revision of a form response.
	SourceTitle        *string               `json:"source_title,omitzero"`         // Form title at submission.
	SubmittedAt        time.Time             `json:"submitted_at"`                  // Time of the submission.
	UTM                *LeadUTM              `json:"utm,omitzero"`                  // Campaign values of the submission.
	Resolution         LeadResolution        `json:"resolution"`                    // Whether the lead has a contact.
	UnresolvedReason   *LeadUnresolvedReason `json:"unresolved_reason,omitzero"`    // Why it has no contact.
	ContactID          *string               `json:"contact_id,omitzero"`           // Set only if the caller sees the contact here.
	Contact            *LeadContactRef       `json:"contact,omitzero"`              // Same visibility as contact_id.
	SubmittedName      string                `json:"submitted_name,omitzero"`       // Submitted name while held.
	Status             LeadStatus            `json:"status"`                        // Work status.
	InvalidReason      *LeadInvalidReason    `json:"invalid_reason,omitzero"`       // Why staff marked this lead invalid, if recorded.
	OwnerID            *string               `json:"owner_id,omitzero"`             // Staff member who works the lead.
	IsAttentionNeeded  bool                  `json:"is_attention_needed"`           // New, and unowned or over 24h old.
	Phone              string                `json:"phone,omitzero"`                // Held submitted, else contact's primary.
	CreateAt           time.Time             `json:"create_at"`                     // Time CRM recorded the lead.
	UpdateAt           time.Time             `json:"update_at"`                     // Time the lead last changed.
}

type LeadSourceKind string

const (
	LeadSourceKindFormResponse LeadSourceKind = "form_response"
)

// Values returns the valid LeadSourceKind values.
func (LeadSourceKind) Values() []string {
	return []string{
		string(LeadSourceKindFormResponse),
	}
}

// LeadUTM is the campaign of the submission. It never goes into diagnostics.
type LeadUTM struct {
	Source   string `json:"utm_source,omitzero"`   // Campaign source.
	Medium   string `json:"utm_medium,omitzero"`   // Campaign medium.
	Campaign string `json:"utm_campaign,omitzero"` // Campaign name.
	Term     string `json:"utm_term,omitzero"`     // Campaign term.
	Content  string `json:"utm_content,omitzero"`  // Campaign content.
}

type LeadUnresolvedReason string

const (
	LeadUnresolvedReasonNoContactDetails  LeadUnresolvedReason = "no_contact_details"
	LeadUnresolvedReasonEmailOnly         LeadUnresolvedReason = "email_only"
	LeadUnresolvedReasonCrossOutletHolder LeadUnresolvedReason = "cross_outlet_holder"
	LeadUnresolvedReasonAutoCreateLimit   LeadUnresolvedReason = "auto_create_limit"
	LeadUnresolvedReasonContactDeleted    LeadUnresolvedReason = "contact_deleted"
)

// Values returns the valid LeadUnresolvedReason values.
func (LeadUnresolvedReason) Values() []string {
	return []string{
		string(LeadUnresolvedReasonNoContactDetails),
		string(LeadUnresolvedReasonEmailOnly),
		string(LeadUnresolvedReasonCrossOutletHolder),
		string(LeadUnresolvedReasonAutoCreateLimit),
		string(LeadUnresolvedReasonContactDeleted),
	}
}

type LeadContactRef struct {
	ID   string `json:"id"`   // Contact identifier.
	Name string `json:"name"` // Contact's current name.
}

type GetLeadInput struct {
	ID string `json:"-"` // Lead identifier.
}

type GetLeadOutput struct {
	Lead LeadDetail `json:"lead"` // The lead.
}

type LeadDetail struct {
	DealID             *string               `json:"deal_id,omitzero"`              // Converted deal, when readable.
	ID                 string                `json:"id"`                            // Lead identifier.
	OutletID           string                `json:"outlet_id"`                     // Outlet that owns the lead.
	SourceKind         LeadSourceKind        `json:"source_kind"`                   // Kind of source that produced the lead.
	SourceID           string                `json:"source_id"`                     // Source record, such as the form response.
	SourceDefinitionID *string               `json:"source_definition_id,omitzero"` // Form of a form response.
	SourceRevisionID   *string               `json:"source_revision_id,omitzero"`   // Form revision of a form response.
	SourceTitle        *string               `json:"source_title,omitzero"`         // Form title at submission.
	SubmittedAt        time.Time             `json:"submitted_at"`                  // Time of the submission.
	UTM                *LeadUTM              `json:"utm,omitzero"`                  // Campaign values of the submission.
	Resolution         LeadResolution        `json:"resolution"`                    // Whether the lead has a contact.
	UnresolvedReason   *LeadUnresolvedReason `json:"unresolved_reason,omitzero"`    // Why it has no contact.
	ContactID          *string               `json:"contact_id,omitzero"`           // Set only if the caller sees the contact here.
	Contact            *LeadContactRef       `json:"contact,omitzero"`              // Same visibility as contact_id.
	SubmittedName      string                `json:"submitted_name,omitzero"`       // Submitted name while held.
	Status             LeadStatus            `json:"status"`                        // Work status.
	InvalidReason      *LeadInvalidReason    `json:"invalid_reason,omitzero"`       // Why staff marked this lead invalid, if recorded.
	OwnerID            *string               `json:"owner_id,omitzero"`             // Staff member who works the lead.
	IsAttentionNeeded  bool                  `json:"is_attention_needed"`           // New, and unowned or over 24h old.
	Phone              string                `json:"phone,omitzero"`                // Held submitted, else contact's primary.
	CreateAt           time.Time             `json:"create_at"`                     // Time CRM recorded the lead.
	UpdateAt           time.Time             `json:"update_at"`                     // Time the lead last changed.
	SubmittedContact   *LeadContact          `json:"submitted_contact,omitzero"`    // Submitted details while held.
}

// LeadContact is what the visitor submitted. It is unverified.
type LeadContact struct {
	Name  string  `json:"name,omitzero"`  // Submitted name.
	Phone *string `json:"phone,omitzero"` // Submitted phone number.
	Email string  `json:"email,omitzero"` // Submitted email address.
}

type LeadTransitionInvalidDetails struct {
	From LeadStatus `json:"from"` // Current status.
	To   LeadStatus `json:"to"`   // Requested status.
}

type UpdateLeadInput struct {
	ID            string                        `json:"-"`                       // Lead to update.
	Status        Patchable[LeadStatus]         `json:"status,omitzero"`         // Next sales status.
	InvalidReason Patchable[*LeadInvalidReason] `json:"invalid_reason,omitzero"` // Only for invalid leads. Null clears it; reopening clears it automatically.
	OwnerID       Patchable[*string]            `json:"owner_id,omitzero"`       // User ID of a staff member at the lead outlet, or null to unassign.
}

type LeadAlreadyOwnedDetails struct {
	OwnerID string `json:"owner_id"` // Current owner of the lead.
}

type ClaimLeadInput struct {
	ID string `json:"-"` // Lead to claim.
}

type ConvertLeadInput struct {
	ID         string  `json:"-"`                   // Qualified lead.
	PipelineID string  `json:"pipeline_id"`         // Destination pipeline, from the sales pipelines list.
	StageID    string  `json:"stage_id"`            // Stage in that pipeline.
	Name       string  `json:"name"`                // Deal name.
	OwnerID    string  `json:"owner_id,omitzero"`   // Outlet staff. Defaults to the lead owner, then the caller.
	Amount     string  `json:"amount,omitzero"`     // Deal amount.
	Currency   *string `json:"currency,omitzero"`   // ISO 4217 code. Defaults to the organization currency.
	CloseDate  string  `json:"close_date,omitzero"` // Expected close date (YYYY-MM-DD).
}

type ContactPhoneOccupiedShareAvailableDetails struct {
	IsOutletShareAvailable bool `json:"is_outlet_share_available"`
}

type ResolveLeadContactInput struct {
	ID     string             `json:"-"`               // Lead to resolve.
	Link   *LinkLeadContact   `json:"link,omitzero"`   // Link a readable contact. Supply exactly one of link and create.
	Create *CreateLeadContact `json:"create,omitzero"` // Create a person at the lead outlet.
}

type LinkLeadContact struct {
	ContactID string `json:"contact_id"` // Existing contact at this outlet.
}

type CreateLeadContact struct {
	Name   string           `json:"name"`            // Person's name.
	Phone  string           `json:"phone,omitzero"`  // Optional unverified phone.
	Email  string           `json:"email,omitzero"`  // Optional email.
	Fields map[string]Value `json:"fields,omitzero"` // Tenant-defined contact fields.
}

type ResolveOutletContactInput struct {
	Match             ContactResolveMatch `json:"match"`                       // Identity to match.
	OutletID          string              `json:"-"`                           // Home outlet for a new contact.
	Name              string              `json:"name,omitzero"`               // Name for a new person. Defaults to Unnamed contact.
	Email             string              `json:"email,omitzero"`              // Primary email for a new contact.
	PreferredLanguage Language            `json:"preferred_language,omitzero"` // Preferred language tag for a new contact.
	// Tenant-defined field values by field key for a new contact. Every
	// active required field needs a value; a matched contact is not modified.
	Fields map[string]Value `json:"fields,omitzero"`
}

type ContactResolvePhoneMatch struct {
	Type  string `json:"type"`  // Match discriminator.
	Phone string `json:"phone"` // Phone number to resolve.
}

type ShareOutletContactInput struct {
	Phone    string                   `json:"phone"`         // Phone number of the existing contact.
	OutletID string                   `json:"-"`             // Authorized receiving outlet.
	Reason   ContactOutletShareReason `json:"reason"`        // Reason for sharing this contact.
	Note     string                   `json:"note,omitzero"` // Optional note recorded in contact history.
}

type ContactOutletShareReason string

const (
	ContactOutletShareReasonWalkIn          ContactOutletShareReason = "walk_in"
	ContactOutletShareReasonCustomerRequest ContactOutletShareReason = "customer_request"
	ContactOutletShareReasonOther           ContactOutletShareReason = "other"
)

// Values returns the valid ContactOutletShareReason values.
func (ContactOutletShareReason) Values() []string {
	return []string{
		string(ContactOutletShareReasonWalkIn),
		string(ContactOutletShareReasonCustomerRequest),
		string(ContactOutletShareReasonOther),
	}
}

// Validate reports whether e is a defined ContactOutletShareReason value.
func (e ContactOutletShareReason) Validate() error {
	switch e {
	case ContactOutletShareReasonWalkIn, ContactOutletShareReasonCustomerRequest, ContactOutletShareReasonOther:
		return nil
	default:
		return errors.New("invalid ContactOutletShareReason: " + string(e))
	}
}

// String returns e as a plain string.
func (e ContactOutletShareReason) String() string {
	return string(e)
}

type SalesPipelineStageLimitDetails struct {
	Expansion string `json:"expansion"` // Requested expansion.
	Limit     int    `json:"limit"`     // Maximum stages per pipeline.
}

type ListPipelinesInput struct {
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
	Filter     *Group `json:"-"`
	Query      string `json:"-"` // Case-insensitive substring of the pipeline name.
	WithStages bool   `json:"-"` // Include up to 50 stages per pipeline.
}

type ListPipelinesOutput struct {
	SalesPipelines ListPagePipelineBrief `json:"sales_pipelines"` // Page of organization-shared pipelines.
}

// One page of a list, selected by page number or by cursor.
type ListPagePipelineBrief struct {
	Data     []PipelineBrief `json:"data"`      // Items of this page; never null.
	PageSize int             `json:"page_size"` // Effective page size after defaults and clamping.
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

type PipelineBrief struct {
	ID       string           `json:"id"`              // Pipeline identifier.
	Name     string           `json:"name"`            // Pipeline name.
	CreateAt time.Time        `json:"create_at"`       // Creation time in UTC.
	Stages   *[]PipelineStage `json:"stages,omitzero"` // Stages ordered by sequence and ID, when requested.
}

type PipelineStage struct {
	ID          string `json:"id"`          // Stage identifier.
	Name        string `json:"name"`        // Stage name.
	Sequence    uint64 `json:"sequence"`    // Zero-based position within the pipeline.
	Probability uint64 `json:"probability"` // Closing probability in percent.
}

type FetchSegmentMembershipsInput struct {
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
	Total     TotalMode `json:"-"`
	SegmentID string    `json:"-"` // Only memberships of this segment.
}

type FetchSegmentMembershipsOutput struct {
	Memberships *ListPageSegmentMembershipSnapshot `json:"memberships,omitzero"` // Memberships in (segment_id, contact_id) order.
}

// One page of a list, selected by page number or by cursor.
type ListPageSegmentMembershipSnapshot struct {
	Data     []SegmentMembershipSnapshot `json:"data"`      // Items of this page; never null.
	PageSize int                         `json:"page_size"` // Effective page size after defaults and clamping.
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

// BatchInput is the request body of an atomic batch write: the items, each
// the single operation's body restricted to the fields it writes in the same
// transaction. Results and item errors refer to items by index.
type BatchInputBatchAddSegmentMembershipItem struct {
	Items []BatchAddSegmentMembershipItem `json:"items"`
}

type BatchAddSegmentMembershipItem struct {
	SegmentID string `json:"segment_id"` // Static segment to change.
	ContactID string `json:"contact_id"` // Contact entering or leaving it.
}

// BatchOutput is the 200 body of a batch write: results[i] is the receipt of
// items[i], exactly one per item.
type BatchOutputSegmentMembershipAddResult struct {
	Results []SegmentMembershipAddResult `json:"results"`
}

// SegmentMembershipAddResult reports one pair of segment_memberships.batch_add.
type SegmentMembershipAddResult struct {
	Outcome SegmentMembershipAddOutcome `json:"outcome"` // added: the contact entered the segment; unchanged: it was already a member.
}

// SegmentMembershipAddOutcome is what segment_memberships.batch_add did to one pair.
type SegmentMembershipAddOutcome string

const (
	SegmentMembershipAddOutcomeAdded     SegmentMembershipAddOutcome = "added"
	SegmentMembershipAddOutcomeUnchanged SegmentMembershipAddOutcome = "unchanged"
)

// Values returns the valid SegmentMembershipAddOutcome values.
func (SegmentMembershipAddOutcome) Values() []string {
	return []string{
		string(SegmentMembershipAddOutcomeAdded),
		string(SegmentMembershipAddOutcomeUnchanged),
	}
}

// BatchInput is the request body of an atomic batch write: the items, each
// the single operation's body restricted to the fields it writes in the same
// transaction. Results and item errors refer to items by index.
type BatchInputBatchRemoveSegmentMembershipItem struct {
	Items []BatchRemoveSegmentMembershipItem `json:"items"`
}

type BatchRemoveSegmentMembershipItem struct {
	SegmentID string `json:"segment_id"` // Static segment to change.
	ContactID string `json:"contact_id"` // Contact entering or leaving it.
}

// BatchOutput is the 200 body of a batch write: results[i] is the receipt of
// items[i], exactly one per item.
type BatchOutputSegmentMembershipRemoveResult struct {
	Results []SegmentMembershipRemoveResult `json:"results"`
}

// SegmentMembershipRemoveResult reports one pair of segment_memberships.batch_remove.
type SegmentMembershipRemoveResult struct {
	Outcome SegmentMembershipRemoveOutcome `json:"outcome"` // removed: the contact left the segment; unchanged: it was not a member.
}

// SegmentMembershipRemoveOutcome is what segment_memberships.batch_remove did to one pair.
type SegmentMembershipRemoveOutcome string

const (
	SegmentMembershipRemoveOutcomeRemoved   SegmentMembershipRemoveOutcome = "removed"
	SegmentMembershipRemoveOutcomeUnchanged SegmentMembershipRemoveOutcome = "unchanged"
)

// Values returns the valid SegmentMembershipRemoveOutcome values.
func (SegmentMembershipRemoveOutcome) Values() []string {
	return []string{
		string(SegmentMembershipRemoveOutcomeRemoved),
		string(SegmentMembershipRemoveOutcomeUnchanged),
	}
}

type FetchSegmentSnapshotsInput struct {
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
	Total     TotalMode `json:"-"`
	SegmentID string    `json:"-"` // Only snapshots of this segment.
}

type FetchSegmentSnapshotsOutput struct {
	Snapshots *ListPageSegmentSnapshot `json:"snapshots,omitzero"` // Snapshots in ID order.
}

// One page of a list, selected by page number or by cursor.
type ListPageSegmentSnapshot struct {
	Data     []SegmentSnapshot `json:"data"`      // Items of this page; never null.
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

type SegmentSnapshot struct {
	ID                 string                `json:"id"`                            // Snapshot identifier.
	SegmentID          string                `json:"segment_id"`                    // Segment the snapshot was built from.
	Kind               SegmentKind           `json:"kind"`                          // Segment kind at build time.
	State              SegmentSnapshotState  `json:"state"`                         // building, ready or failed; members are readable once ready.
	EvaluatedAt        *time.Time            `json:"evaluated_at,omitzero"`         // When the members were evaluated. Not proof of current consent.
	CriteriaRevision   int64                 `json:"criteria_revision"`             // Segment criteria revision the snapshot copies.
	Consent            *SegmentConsent       `json:"consent,omitzero"`              // Consent clause the snapshot copies, when set.
	CriteriaAccess     SegmentCriteriaAccess `json:"criteria_access"`               // restricted: criteria hidden from the caller; no counts.
	VisibleMemberCount *int                  `json:"visible_member_count,omitzero"` // Live snapshot members the caller may read now.
	CreateAt           time.Time             `json:"create_at"`                     // When the snapshot was requested.
}

type SegmentKind string

const (
	SegmentKindStatic  SegmentKind = "static"
	SegmentKindDynamic SegmentKind = "dynamic"
)

// Values returns the valid SegmentKind values.
func (SegmentKind) Values() []string {
	return []string{
		string(SegmentKindStatic),
		string(SegmentKindDynamic),
	}
}

// Validate reports whether e is a defined SegmentKind value.
func (e SegmentKind) Validate() error {
	switch e {
	case SegmentKindStatic, SegmentKindDynamic:
		return nil
	default:
		return errors.New("invalid SegmentKind: " + string(e))
	}
}

// String returns e as a plain string.
func (e SegmentKind) String() string {
	return string(e)
}

type SegmentSnapshotState string

const (
	SegmentSnapshotStateBuilding SegmentSnapshotState = "building"
	SegmentSnapshotStateReady    SegmentSnapshotState = "ready"
	SegmentSnapshotStateFailed   SegmentSnapshotState = "failed"
)

// Values returns the valid SegmentSnapshotState values.
func (SegmentSnapshotState) Values() []string {
	return []string{
		string(SegmentSnapshotStateBuilding),
		string(SegmentSnapshotStateReady),
		string(SegmentSnapshotStateFailed),
	}
}

// Validate reports whether e is a defined SegmentSnapshotState value.
func (e SegmentSnapshotState) Validate() error {
	switch e {
	case SegmentSnapshotStateBuilding, SegmentSnapshotStateReady, SegmentSnapshotStateFailed:
		return nil
	default:
		return errors.New("invalid SegmentSnapshotState: " + string(e))
	}
}

// String returns e as a plain string.
func (e SegmentSnapshotState) String() string {
	return string(e)
}

// SegmentConsent is the optional consent clause of a dynamic segment. It is a
// membership filter, not proof of consent: senders re-check consent at send
// time.
type SegmentConsent struct {
	Channel ConsentChannel     `json:"channel"` // Channel whose consent state is read.
	Purpose ConsentPurpose     `json:"purpose"` // Purpose whose consent state is read.
	Rule    SegmentConsentRule `json:"rule"`    // exclude_denied: not denied; keeps all but withdrawn or objected. require_granted: status granted only.
}

type ConsentChannel string

const (
	ConsentChannelWhatsApp ConsentChannel = "whatsapp"
)

// Values returns the valid ConsentChannel values.
func (ConsentChannel) Values() []string {
	return []string{
		string(ConsentChannelWhatsApp),
	}
}

type ConsentPurpose string

const (
	ConsentPurposeMarketing ConsentPurpose = "marketing"
	ConsentPurposeUtility   ConsentPurpose = "utility"
)

// Values returns the valid ConsentPurpose values.
func (ConsentPurpose) Values() []string {
	return []string{
		string(ConsentPurposeMarketing),
		string(ConsentPurposeUtility),
	}
}

// SegmentConsentRule: exclude_denied means "not denied": it keeps every
// contact that is not withdrawn or objected, consent unknown included, and
// never means consented. require_granted keeps contacts whose status is
// granted.
type SegmentConsentRule string

const (
	SegmentConsentRuleExcludeDenied  SegmentConsentRule = "exclude_denied"
	SegmentConsentRuleRequireGranted SegmentConsentRule = "require_granted"
)

// Values returns the valid SegmentConsentRule values.
func (SegmentConsentRule) Values() []string {
	return []string{
		string(SegmentConsentRuleExcludeDenied),
		string(SegmentConsentRuleRequireGranted),
	}
}

// Validate reports whether e is a defined SegmentConsentRule value.
func (e SegmentConsentRule) Validate() error {
	switch e {
	case SegmentConsentRuleExcludeDenied, SegmentConsentRuleRequireGranted:
		return nil
	default:
		return errors.New("invalid SegmentConsentRule: " + string(e))
	}
}

// String returns e as a plain string.
func (e SegmentConsentRule) String() string {
	return string(e)
}

// SegmentCriteriaAccess says whether the reader may see a segment's criteria.
type SegmentCriteriaAccess string

const (
	SegmentCriteriaAccessFull       SegmentCriteriaAccess = "full"
	SegmentCriteriaAccessRestricted SegmentCriteriaAccess = "restricted"
)

// Values returns the valid SegmentCriteriaAccess values.
func (SegmentCriteriaAccess) Values() []string {
	return []string{
		string(SegmentCriteriaAccessFull),
		string(SegmentCriteriaAccessRestricted),
	}
}

type CreateSegmentSnapshotInput struct {
	SegmentID string `json:"segment_id"` // Segment to freeze.
}

type GetSegmentSnapshotInput struct {
	SnapshotID string `json:"-"` // Snapshot to retrieve.
}

type GetSegmentSnapshotOutput struct {
	Snapshot SegmentSnapshot `json:"snapshot"` // The snapshot with the caller's visible member count.
}

type FetchSegmentSnapshotMembersInput struct {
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
	Total      TotalMode `json:"-"`
	SnapshotID string    `json:"-"` // Ready snapshot whose members to list.
}

type FetchSegmentSnapshotMembersOutput struct {
	Members *ListPageSegmentSnapshotMember `json:"members,omitzero"` // Live members the caller may read.
}

// One page of a list, selected by page number or by cursor.
type ListPageSegmentSnapshotMember struct {
	Data     []SegmentSnapshotMember `json:"data"`      // Items of this page; never null.
	PageSize int                     `json:"page_size"` // Effective page size after defaults and clamping.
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

type SegmentSnapshotMember struct {
	ContactID string `json:"contact_id"` // Member contact.
}

type FetchSegmentsInput struct {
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
}

type FetchSegmentsOutput struct {
	Segments *ListPageSegment `json:"segments,omitzero"` // Segments in ID order.
}

// One page of a list, selected by page number or by cursor.
type ListPageSegment struct {
	Data     []Segment `json:"data"`      // Items of this page; never null.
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

type Segment struct {
	ID                 string                  `json:"id"`                            // Segment identifier.
	ObjectType         SegmentObjectType       `json:"object_type"`                   // Kind of record the segment holds.
	Kind               SegmentKind             `json:"kind"`                          // Static (edited by hand) or dynamic (evaluated).
	Name               string                  `json:"name"`                          // Display name.
	Description        string                  `json:"description"`                   // Description; empty when none.
	CriteriaAccess     SegmentCriteriaAccess   `json:"criteria_access"`               // restricted: criteria hidden from the caller; no counts.
	VisibleMemberCount *int                    `json:"visible_member_count,omitzero"` // Live members the caller may read now; never a stored total.
	Consent            *SegmentConsent         `json:"consent,omitzero"`              // Dynamic segments only: the consent clause, when set.
	CriteriaRevision   int64                   `json:"criteria_revision"`             // Advances on every criteria or consent change.
	Criteria           *Group                  `json:"criteria,omitzero"`             // Dynamic segments the caller may read: the criteria as sent.
	EvaluationState    *SegmentEvaluationState `json:"evaluation_state,omitzero"`     // Dynamic only: pending, current, or invalid when criteria no longer apply.
	EvaluatedAt        *time.Time              `json:"evaluated_at,omitzero"`         // Dynamic segments only: when the last full evaluation completed.
	CreateAt           time.Time               `json:"create_at"`                     // When the segment was created.
	UpdateAt           time.Time               `json:"update_at"`                     // When the segment was last updated.
}

type SegmentObjectType string

const (
	SegmentObjectTypeContact SegmentObjectType = "contact"
)

// Values returns the valid SegmentObjectType values.
func (SegmentObjectType) Values() []string {
	return []string{
		string(SegmentObjectTypeContact),
	}
}

// Validate reports whether e is a defined SegmentObjectType value.
func (e SegmentObjectType) Validate() error {
	switch e {
	case SegmentObjectTypeContact:
		return nil
	default:
		return errors.New("invalid SegmentObjectType: " + string(e))
	}
}

// String returns e as a plain string.
func (e SegmentObjectType) String() string {
	return string(e)
}

// SegmentEvaluationState is set on dynamic segments only.
type SegmentEvaluationState string

const (
	SegmentEvaluationStatePending SegmentEvaluationState = "pending"
	SegmentEvaluationStateCurrent SegmentEvaluationState = "current"
	SegmentEvaluationStateInvalid SegmentEvaluationState = "invalid"
)

// Values returns the valid SegmentEvaluationState values.
func (SegmentEvaluationState) Values() []string {
	return []string{
		string(SegmentEvaluationStatePending),
		string(SegmentEvaluationStateCurrent),
		string(SegmentEvaluationStateInvalid),
	}
}

// Validate reports whether e is a defined SegmentEvaluationState value.
func (e SegmentEvaluationState) Validate() error {
	switch e {
	case SegmentEvaluationStatePending, SegmentEvaluationStateCurrent, SegmentEvaluationStateInvalid:
		return nil
	default:
		return errors.New("invalid SegmentEvaluationState: " + string(e))
	}
}

// String returns e as a plain string.
func (e SegmentEvaluationState) String() string {
	return string(e)
}

type SegmentLimitDetails struct {
	Limit int `json:"limit"` // Dynamic segments allowed per organization.
}

type CreateSegmentInput struct {
	Name        string          `json:"name"`                 // Display name.
	Description string          `json:"description,omitzero"` // Optional description.
	Kind        SegmentKind     `json:"kind,omitzero"`        // static (default) or dynamic. A dynamic segment needs criteria.
	Criteria    *Group          `json:"criteria,omitzero"`    // Dynamic only: the criteria, over contact profile columns and tags, with at least one rule.
	Consent     *SegmentConsent `json:"consent,omitzero"`     // Dynamic only: optional consent clause with an explicit rule.
}

type DeleteSegmentInput struct {
	SegmentID string `json:"-"` // Segment to delete.
}

type GetSegmentInput struct {
	SegmentID string `json:"-"` // Segment to retrieve.
}

type GetSegmentOutput struct {
	Segment Segment `json:"segment"` // The segment with the caller's visible member count.
}

type UpdateSegmentInput struct {
	SegmentID   string                     `json:"-"`                    // Segment to update.
	Name        Patchable[string]          `json:"name,omitzero"`        // New display name.
	Description Patchable[string]          `json:"description,omitzero"` // New description; an empty string clears it.
	Criteria    Patchable[Group]           `json:"criteria,omitzero"`    // Dynamic only: new criteria; restarts evaluation and recovers an invalid segment.
	Consent     Patchable[*SegmentConsent] `json:"consent,omitzero"`     // Dynamic only: new consent clause, or null to remove it. Restarts evaluation.
}

type FetchTasksInput struct {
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
	SortBy         string     `json:"-"`
	Status         TaskStatus `json:"-"` // Filter by lifecycle state.
	DueAtLT        *time.Time `json:"-"` // Include tasks due strictly before this instant.
	DueAtGT        *time.Time `json:"-"` // Include tasks due strictly after this instant.
	AssigneeUserID *string    `json:"-"` // Filter by assigned staff user ID.
	ContactID      *string    `json:"-"` // Filter by linked contact.
	DealID         *string    `json:"-"` // Filter by linked deal.
}

type TaskStatus string

const (
	TaskStatusOpen      TaskStatus = "open"
	TaskStatusDone      TaskStatus = "done"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// Values returns the valid TaskStatus values.
func (TaskStatus) Values() []string {
	return []string{
		string(TaskStatusOpen),
		string(TaskStatusDone),
		string(TaskStatusCancelled),
	}
}

// Validate reports whether e is a defined TaskStatus value.
func (e TaskStatus) Validate() error {
	switch e {
	case TaskStatusOpen, TaskStatusDone, TaskStatusCancelled:
		return nil
	default:
		return errors.New("invalid TaskStatus: " + string(e))
	}
}

// String returns e as a plain string.
func (e TaskStatus) String() string {
	return string(e)
}

type FetchTasksOutput struct {
	Tasks *ListPageTask `json:"tasks,omitzero"` // Tasks default to descending creation time and ID.
}

// One page of a list, selected by page number or by cursor.
type ListPageTask struct {
	Data     []Task `json:"data"`      // Items of this page; never null.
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

type Task struct {
	ID               string           `json:"id"`                          // Task identifier.
	OrganizationID   string           `json:"organization_id"`             // Organization that owns the task.
	OutletID         string           `json:"outlet_id,omitzero"`          // Home outlet, when applicable.
	Title            string           `json:"title"`                       // Follow-up title.
	Note             *string          `json:"note,omitzero"`               // Follow-up details.
	DueAt            *time.Time       `json:"due_at,omitzero"`             // Follow-up deadline.
	RemindAt         *time.Time       `json:"remind_at,omitzero"`          // Scheduled assignee reminder.
	AssigneeUserID   *string          `json:"assignee_user_id,omitzero"`   // Assigned staff user.
	ContactID        *string          `json:"contact_id,omitzero"`         // Linked contact.
	DealID           *string          `json:"deal_id,omitzero"`            // Linked deal.
	Status           TaskStatus       `json:"status"`                      // Current lifecycle state.
	CompletedAt      *time.Time       `json:"completed_at,omitzero"`       // When the task was completed.
	CompletedBy      *TaskActor       `json:"completed_by,omitzero"`       // Actor that completed the task.
	CreatedBy        TaskActor        `json:"created_by"`                  // Actor that opened the task.
	AgentRunID       *string          `json:"agent_run_id,omitzero"`       // Agent execution that created the task.
	AgentOperationID *string          `json:"agent_operation_id,omitzero"` // Durable Agentic operation that created the task.
	CreateAt         time.Time        `json:"create_at"`                   // Creation time.
	UpdateAt         time.Time        `json:"update_at"`                   // Last modification time.
	Capabilities     TaskCapabilities `json:"capabilities"`                // The caller's authorization for this task.
}

type TaskActor struct {
	Kind ContactAuditActorKind `json:"kind"` // Kind of principal responsible for the action.
}

type ContactAuditActorKind string

const (
	ContactAuditActorKindUser         ContactAuditActorKind = "user"
	ContactAuditActorKindService      ContactAuditActorKind = "service"
	ContactAuditActorKindSystem       ContactAuditActorKind = "system"
	ContactAuditActorKindOrganization ContactAuditActorKind = "organization"
)

// Values returns the valid ContactAuditActorKind values.
func (ContactAuditActorKind) Values() []string {
	return []string{
		string(ContactAuditActorKindUser),
		string(ContactAuditActorKindService),
		string(ContactAuditActorKindSystem),
		string(ContactAuditActorKindOrganization),
	}
}

// TaskCapabilities exposes the update authorization shared by editing and
// status transitions. Lifecycle checks still apply.
type TaskCapabilities struct {
	ID        string `json:"id"`         // Identifier of the task this decision applies to.
	CanUpdate bool   `json:"can_update"` // Whether the caller is authorized to edit or change the status of this task.
}

type CreateTaskInput struct {
	Title          string     `json:"title"`                     // Follow-up title.
	Note           *string    `json:"note,omitzero"`             // Optional follow-up details.
	DueAt          *time.Time `json:"due_at,omitzero"`           // Deadline for the follow-up.
	RemindAt       *time.Time `json:"remind_at,omitzero"`        // Requested reminder time, on or before the deadline.
	AssigneeUserID *string    `json:"assignee_user_id,omitzero"` // User ID of a staff member in the task's scope.
	ContactID      *string    `json:"contact_id,omitzero"`       // Live contact to link. Mutually exclusive with deal_id.
	DealID         *string    `json:"deal_id,omitzero"`          // Deal to link. Mutually exclusive with contact_id.
	OutletID       *string    `json:"outlet_id,omitzero"`        // Home outlet for unlinked tasks.
}

type TaskIDInput struct {
	ID string `json:"-"` // Task identifier.
}

type GetTaskOutput struct {
	Task Task `json:"task"` // The requested task.
}

type UpdateTaskInput struct {
	ID             string                `json:"-"`                         // Task to update.
	Title          Patchable[string]     `json:"title,omitzero"`            // Replacement title.
	Note           Patchable[*string]    `json:"note,omitzero"`             // Replacement note or null to clear it.
	DueAt          Patchable[*time.Time] `json:"due_at,omitzero"`           // Replacement deadline or null to clear it.
	RemindAt       Patchable[*time.Time] `json:"remind_at,omitzero"`        // New reminder time or null to clear.
	AssigneeUserID Patchable[*string]    `json:"assignee_user_id,omitzero"` // New staff user ID or null to unassign.
	ContactID      Patchable[*string]    `json:"contact_id,omitzero"`       // New contact link or null to clear.
	DealID         Patchable[*string]    `json:"deal_id,omitzero"`          // Replacement deal link or null to clear it.
}

type CancelTaskInput struct {
	ID string `json:"-"` // Task to cancel.
}

type CompleteTaskInput struct {
	ID string `json:"-"` // Task to complete.
}

type ReopenTaskInput struct {
	ID string `json:"-"` // Task to reopen.
}

// ExternalEventScalar is the "kind"-discriminated union (boolean|number|string). Set exactly one member.
type ExternalEventScalar struct {
	Boolean *ExternalEventBoolean // "boolean"
	Number  *ExternalEventNumber  // "number"
	String  *ExternalEventString  // "string"
}

// MarshalJSON encodes the set member with its "kind" pinned.
func (u ExternalEventScalar) MarshalJSON() ([]byte, error) {
	set := 0
	if u.Boolean != nil {
		set++
	}
	if u.Number != nil {
		set++
	}
	if u.String != nil {
		set++
	}
	if set != 1 {
		return nil, errors.New("ExternalEventScalar: set exactly one member")
	}
	if u.Boolean != nil {
		m := *u.Boolean
		m.Kind = "boolean"
		return json.Marshal(m)
	}
	if u.Number != nil {
		m := *u.Number
		m.Kind = "number"
		return json.Marshal(m)
	}
	m := *u.String
	m.Kind = "string"
	return json.Marshal(m)
}

// UnmarshalJSON decodes the member selected by "kind".
func (u *ExternalEventScalar) UnmarshalJSON(data []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return errors.New("ExternalEventScalar: want a JSON object")
	}
	var kind string
	if err := json.Unmarshal(object["kind"], &kind); err != nil {
		return errors.New("ExternalEventScalar: kind must be a string")
	}
	*u = ExternalEventScalar{}
	switch kind {
	case "boolean":
		u.Boolean = new(ExternalEventBoolean)
		if err := json.Unmarshal(data, u.Boolean); err != nil {
			return fmt.Errorf("ExternalEventScalar: boolean: %w", err)
		}
	case "number":
		u.Number = new(ExternalEventNumber)
		if err := json.Unmarshal(data, u.Number); err != nil {
			return fmt.Errorf("ExternalEventScalar: number: %w", err)
		}
	case "string":
		u.String = new(ExternalEventString)
		if err := json.Unmarshal(data, u.String); err != nil {
			return fmt.Errorf("ExternalEventScalar: string: %w", err)
		}
	default:
		return fmt.Errorf("ExternalEventScalar: unknown kind %q", kind)
	}
	return nil
}

// Value is the "kind"-discriminated union (boolean|date|decimal|email|integer|multi_choice|phone|single_choice|text). Set exactly one member.
type Value struct {
	Boolean      *BooleanValue      // "boolean"
	Date         *DateValue         // "date"
	Decimal      *DecimalValue      // "decimal"
	Email        *EmailValue        // "email"
	Integer      *IntegerValue      // "integer"
	MultiChoice  *MultiChoiceValue  // "multi_choice"
	Phone        *PhoneValue        // "phone"
	SingleChoice *SingleChoiceValue // "single_choice"
	Text         *TextValue         // "text"
}

// MarshalJSON encodes the set member with its "kind" pinned.
func (u Value) MarshalJSON() ([]byte, error) {
	set := 0
	if u.Boolean != nil {
		set++
	}
	if u.Date != nil {
		set++
	}
	if u.Decimal != nil {
		set++
	}
	if u.Email != nil {
		set++
	}
	if u.Integer != nil {
		set++
	}
	if u.MultiChoice != nil {
		set++
	}
	if u.Phone != nil {
		set++
	}
	if u.SingleChoice != nil {
		set++
	}
	if u.Text != nil {
		set++
	}
	if set != 1 {
		return nil, errors.New("Value: set exactly one member")
	}
	if u.Boolean != nil {
		m := *u.Boolean
		m.Kind = "boolean"
		return json.Marshal(m)
	}
	if u.Date != nil {
		m := *u.Date
		m.Kind = "date"
		return json.Marshal(m)
	}
	if u.Decimal != nil {
		m := *u.Decimal
		m.Kind = "decimal"
		return json.Marshal(m)
	}
	if u.Email != nil {
		m := *u.Email
		m.Kind = "email"
		return json.Marshal(m)
	}
	if u.Integer != nil {
		m := *u.Integer
		m.Kind = "integer"
		return json.Marshal(m)
	}
	if u.MultiChoice != nil {
		m := *u.MultiChoice
		m.Kind = "multi_choice"
		return json.Marshal(m)
	}
	if u.Phone != nil {
		m := *u.Phone
		m.Kind = "phone"
		return json.Marshal(m)
	}
	if u.SingleChoice != nil {
		m := *u.SingleChoice
		m.Kind = "single_choice"
		return json.Marshal(m)
	}
	m := *u.Text
	m.Kind = "text"
	return json.Marshal(m)
}

// UnmarshalJSON decodes the member selected by "kind".
func (u *Value) UnmarshalJSON(data []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return errors.New("Value: want a JSON object")
	}
	var kind string
	if err := json.Unmarshal(object["kind"], &kind); err != nil {
		return errors.New("Value: kind must be a string")
	}
	*u = Value{}
	switch kind {
	case "boolean":
		if v, ok := object["value"]; !ok || string(v) == "null" {
			return errors.New("Value: boolean: value is required")
		}
		u.Boolean = new(BooleanValue)
		if err := json.Unmarshal(data, u.Boolean); err != nil {
			return fmt.Errorf("Value: boolean: %w", err)
		}
	case "date":
		if v, ok := object["value"]; !ok || string(v) == "null" {
			return errors.New("Value: date: value is required")
		}
		u.Date = new(DateValue)
		if err := json.Unmarshal(data, u.Date); err != nil {
			return fmt.Errorf("Value: date: %w", err)
		}
	case "decimal":
		if v, ok := object["value"]; !ok || string(v) == "null" {
			return errors.New("Value: decimal: value is required")
		}
		u.Decimal = new(DecimalValue)
		if err := json.Unmarshal(data, u.Decimal); err != nil {
			return fmt.Errorf("Value: decimal: %w", err)
		}
	case "email":
		if v, ok := object["value"]; !ok || string(v) == "null" {
			return errors.New("Value: email: value is required")
		}
		u.Email = new(EmailValue)
		if err := json.Unmarshal(data, u.Email); err != nil {
			return fmt.Errorf("Value: email: %w", err)
		}
	case "integer":
		if v, ok := object["value"]; !ok || string(v) == "null" {
			return errors.New("Value: integer: value is required")
		}
		u.Integer = new(IntegerValue)
		if err := json.Unmarshal(data, u.Integer); err != nil {
			return fmt.Errorf("Value: integer: %w", err)
		}
	case "multi_choice":
		if v, ok := object["value"]; !ok || string(v) == "null" {
			return errors.New("Value: multi_choice: value is required")
		}
		u.MultiChoice = new(MultiChoiceValue)
		if err := json.Unmarshal(data, u.MultiChoice); err != nil {
			return fmt.Errorf("Value: multi_choice: %w", err)
		}
	case "phone":
		if v, ok := object["value"]; !ok || string(v) == "null" {
			return errors.New("Value: phone: value is required")
		}
		u.Phone = new(PhoneValue)
		if err := json.Unmarshal(data, u.Phone); err != nil {
			return fmt.Errorf("Value: phone: %w", err)
		}
	case "single_choice":
		if v, ok := object["value"]; !ok || string(v) == "null" {
			return errors.New("Value: single_choice: value is required")
		}
		u.SingleChoice = new(SingleChoiceValue)
		if err := json.Unmarshal(data, u.SingleChoice); err != nil {
			return fmt.Errorf("Value: single_choice: %w", err)
		}
	case "text":
		if v, ok := object["value"]; !ok || string(v) == "null" {
			return errors.New("Value: text: value is required")
		}
		u.Text = new(TextValue)
		if err := json.Unmarshal(data, u.Text); err != nil {
			return fmt.Errorf("Value: text: %w", err)
		}
	default:
		return fmt.Errorf("Value: unknown kind %q", kind)
	}
	return nil
}

// FieldSpec is the "kind"-discriminated union (boolean|date|decimal|email|integer|multi_choice|phone|single_choice|text). Set exactly one member.
type FieldSpec struct {
	Boolean      *BooleanFieldSpec      // "boolean"
	Date         *DateFieldSpec         // "date"
	Decimal      *DecimalFieldSpec      // "decimal"
	Email        *EmailFieldSpec        // "email"
	Integer      *IntegerFieldSpec      // "integer"
	MultiChoice  *MultiChoiceFieldSpec  // "multi_choice"
	Phone        *PhoneFieldSpec        // "phone"
	SingleChoice *SingleChoiceFieldSpec // "single_choice"
	Text         *TextFieldSpec         // "text"
}

// MarshalJSON encodes the set member with its "kind" pinned.
func (u FieldSpec) MarshalJSON() ([]byte, error) {
	set := 0
	if u.Boolean != nil {
		set++
	}
	if u.Date != nil {
		set++
	}
	if u.Decimal != nil {
		set++
	}
	if u.Email != nil {
		set++
	}
	if u.Integer != nil {
		set++
	}
	if u.MultiChoice != nil {
		set++
	}
	if u.Phone != nil {
		set++
	}
	if u.SingleChoice != nil {
		set++
	}
	if u.Text != nil {
		set++
	}
	if set != 1 {
		return nil, errors.New("FieldSpec: set exactly one member")
	}
	if u.Boolean != nil {
		m := *u.Boolean
		m.Kind = "boolean"
		return json.Marshal(m)
	}
	if u.Date != nil {
		m := *u.Date
		m.Kind = "date"
		return json.Marshal(m)
	}
	if u.Decimal != nil {
		m := *u.Decimal
		m.Kind = "decimal"
		return json.Marshal(m)
	}
	if u.Email != nil {
		m := *u.Email
		m.Kind = "email"
		return json.Marshal(m)
	}
	if u.Integer != nil {
		m := *u.Integer
		m.Kind = "integer"
		return json.Marshal(m)
	}
	if u.MultiChoice != nil {
		m := *u.MultiChoice
		m.Kind = "multi_choice"
		return json.Marshal(m)
	}
	if u.Phone != nil {
		m := *u.Phone
		m.Kind = "phone"
		return json.Marshal(m)
	}
	if u.SingleChoice != nil {
		m := *u.SingleChoice
		m.Kind = "single_choice"
		return json.Marshal(m)
	}
	m := *u.Text
	m.Kind = "text"
	return json.Marshal(m)
}

// UnmarshalJSON decodes the member selected by "kind".
func (u *FieldSpec) UnmarshalJSON(data []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return errors.New("FieldSpec: want a JSON object")
	}
	var kind string
	if err := json.Unmarshal(object["kind"], &kind); err != nil {
		return errors.New("FieldSpec: kind must be a string")
	}
	*u = FieldSpec{}
	switch kind {
	case "boolean":
		u.Boolean = new(BooleanFieldSpec)
		if err := json.Unmarshal(data, u.Boolean); err != nil {
			return fmt.Errorf("FieldSpec: boolean: %w", err)
		}
	case "date":
		u.Date = new(DateFieldSpec)
		if err := json.Unmarshal(data, u.Date); err != nil {
			return fmt.Errorf("FieldSpec: date: %w", err)
		}
	case "decimal":
		if v, ok := object["max_scale"]; !ok || string(v) == "null" {
			return errors.New("FieldSpec: decimal: max_scale is required")
		}
		u.Decimal = new(DecimalFieldSpec)
		if err := json.Unmarshal(data, u.Decimal); err != nil {
			return fmt.Errorf("FieldSpec: decimal: %w", err)
		}
	case "email":
		u.Email = new(EmailFieldSpec)
		if err := json.Unmarshal(data, u.Email); err != nil {
			return fmt.Errorf("FieldSpec: email: %w", err)
		}
	case "integer":
		u.Integer = new(IntegerFieldSpec)
		if err := json.Unmarshal(data, u.Integer); err != nil {
			return fmt.Errorf("FieldSpec: integer: %w", err)
		}
	case "multi_choice":
		if v, ok := object["options"]; !ok || string(v) == "null" {
			return errors.New("FieldSpec: multi_choice: options is required")
		}
		u.MultiChoice = new(MultiChoiceFieldSpec)
		if err := json.Unmarshal(data, u.MultiChoice); err != nil {
			return fmt.Errorf("FieldSpec: multi_choice: %w", err)
		}
	case "phone":
		u.Phone = new(PhoneFieldSpec)
		if err := json.Unmarshal(data, u.Phone); err != nil {
			return fmt.Errorf("FieldSpec: phone: %w", err)
		}
	case "single_choice":
		if v, ok := object["options"]; !ok || string(v) == "null" {
			return errors.New("FieldSpec: single_choice: options is required")
		}
		u.SingleChoice = new(SingleChoiceFieldSpec)
		if err := json.Unmarshal(data, u.SingleChoice); err != nil {
			return fmt.Errorf("FieldSpec: single_choice: %w", err)
		}
	case "text":
		if v, ok := object["max_length"]; !ok || string(v) == "null" {
			return errors.New("FieldSpec: text: max_length is required")
		}
		u.Text = new(TextFieldSpec)
		if err := json.Unmarshal(data, u.Text); err != nil {
			return fmt.Errorf("FieldSpec: text: %w", err)
		}
	default:
		return fmt.Errorf("FieldSpec: unknown kind %q", kind)
	}
	return nil
}

// ContactResolveMatch is the "type"-discriminated union (phone). Set exactly one member.
type ContactResolveMatch struct {
	Phone *ContactResolvePhoneMatch // "phone"
}

// MarshalJSON encodes the set member with its "type" pinned.
func (u ContactResolveMatch) MarshalJSON() ([]byte, error) {
	set := 0
	if u.Phone != nil {
		set++
	}
	if set != 1 {
		return nil, errors.New("ContactResolveMatch: set exactly one member")
	}
	m := *u.Phone
	m.Type = "phone"
	return json.Marshal(m)
}

// UnmarshalJSON decodes the member selected by "type".
func (u *ContactResolveMatch) UnmarshalJSON(data []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return errors.New("ContactResolveMatch: want a JSON object")
	}
	var kind string
	if err := json.Unmarshal(object["type"], &kind); err != nil {
		return errors.New("ContactResolveMatch: type must be a string")
	}
	*u = ContactResolveMatch{}
	switch kind {
	case "phone":
		if _, ok := object["phone"]; !ok {
			return errors.New("ContactResolveMatch: phone: phone is required")
		}
		u.Phone = new(ContactResolvePhoneMatch)
		if err := json.Unmarshal(data, u.Phone); err != nil {
			return fmt.Errorf("ContactResolveMatch: phone: %w", err)
		}
	default:
		return fmt.Errorf("ContactResolveMatch: unknown type %q", kind)
	}
	return nil
}
