// Code generated automatically. DO NOT EDIT.
// Contract: appointment v1, bundle digest sha256:7e9c7adf5e68a1e23db9340bfe4ae328cf2ef3e8869eaa7a3b22d8e41d829c15.
package appointmentv1

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type AdmissionRefusalDetails struct {
	Pointer string `json:"pointer,omitzero"` // JSON pointer to the refused part of the request. Absent when it is not one part.
	// Ids of the places of a booking that caused the refusal. Absent when none are named. A booking
	// holds no more places than the largest party a service allows.
	AdmissionIDs []string `json:"admission_ids,omitzero"`
}

type UnassignedNotAllowedDetails struct {
	// policy: the settings do not allow booking before staff are assigned. offering: the service does
	// not allow it.
	Reason UnassignedRefusal `json:"reason"`
}

type UnassignedRefusal string

const (
	UnassignedRefusalPolicy   UnassignedRefusal = "policy"
	UnassignedRefusalOffering UnassignedRefusal = "offering"
)

// Values returns the valid UnassignedRefusal values.
func (UnassignedRefusal) Values() []string {
	return []string{
		string(UnassignedRefusalPolicy),
		string(UnassignedRefusalOffering),
	}
}

// String returns e as a plain string.
func (e UnassignedRefusal) String() string {
	return string(e)
}

type AdditionalStaffNotAllowedDetails struct {
	// not_on_demand, no_person_requirement, several_person_requirements and several_people_needed:
	// the service takes nobody else. staff_open and staff_unknown: assign somebody first.
	// already_on_booking: choose someone else. too_many: remove someone first.
	// takes_over_unavailable: not returned. handover_outside: a handover
	// is not inside the appointment. phases_interrupted: the service's steps have a gap, which
	// cannot be handed over. not_eligible: who takes over must do the service.
	Reason     AdditionalStaffRefusal `json:"reason"`
	ResourceID string                 `json:"resource_id"` // Id of the staff member the refusal is about, where one was named.
}

type AdditionalStaffRefusal string

const (
	AdditionalStaffRefusalNotOnDemand               AdditionalStaffRefusal = "not_on_demand"
	AdditionalStaffRefusalNoPersonRequirement       AdditionalStaffRefusal = "no_person_requirement"
	AdditionalStaffRefusalSeveralPersonRequirements AdditionalStaffRefusal = "several_person_requirements"
	AdditionalStaffRefusalSeveralPeopleNeeded       AdditionalStaffRefusal = "several_people_needed"
	AdditionalStaffRefusalStaffOpen                 AdditionalStaffRefusal = "staff_open"
	AdditionalStaffRefusalStaffUnknown              AdditionalStaffRefusal = "staff_unknown"
	AdditionalStaffRefusalAlreadyOnBooking          AdditionalStaffRefusal = "already_on_booking"
	AdditionalStaffRefusalTooMany                   AdditionalStaffRefusal = "too_many"
	AdditionalStaffRefusalTakesOverUnavailable      AdditionalStaffRefusal = "takes_over_unavailable"
	AdditionalStaffRefusalHandoverOutside           AdditionalStaffRefusal = "handover_outside"
	AdditionalStaffRefusalPhasesInterrupted         AdditionalStaffRefusal = "phases_interrupted"
	AdditionalStaffRefusalNotEligible               AdditionalStaffRefusal = "not_eligible"
)

// Values returns the valid AdditionalStaffRefusal values.
func (AdditionalStaffRefusal) Values() []string {
	return []string{
		string(AdditionalStaffRefusalNotOnDemand),
		string(AdditionalStaffRefusalNoPersonRequirement),
		string(AdditionalStaffRefusalSeveralPersonRequirements),
		string(AdditionalStaffRefusalSeveralPeopleNeeded),
		string(AdditionalStaffRefusalStaffOpen),
		string(AdditionalStaffRefusalStaffUnknown),
		string(AdditionalStaffRefusalAlreadyOnBooking),
		string(AdditionalStaffRefusalTooMany),
		string(AdditionalStaffRefusalTakesOverUnavailable),
		string(AdditionalStaffRefusalHandoverOutside),
		string(AdditionalStaffRefusalPhasesInterrupted),
		string(AdditionalStaffRefusalNotEligible),
	}
}

// String returns e as a plain string.
func (e AdditionalStaffRefusal) String() string {
	return string(e)
}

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

// String returns e as a plain string.
func (e RateClass) String() string {
	return string(e)
}

// Details of the FEATURE_NOT_ENTITLED error.
type FeatureNotEntitledDetails struct {
	MissingFeatures []FeatureKey `json:"missing_features"` // Required feature keys that the organization does not hold, sorted.
}

// FeatureKey identifies one feature that a plan can include, such as
// "crm.access". An operation that requires a feature outside the organization's
// plan is refused, and the refusal names the missing features.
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

// String returns e as a plain string.
func (e FeatureKey) String() string {
	return string(e)
}

type FetchAvailabilityLocalizedInput struct {
	// Contact id of the customer who would attend. Only with it are overlaps with that customer's
	// other bookings checked, as the settings say. Needs permission to read or write bookings.
	AttendeeID string `json:"-"`
	OfferingID string `json:"-"` // Service to find times for.
	FromDate   string `json:"-"` // First date to search, in the time zone of the service.
	UntilDate  string `json:"-"` // Last date to search, included. At most 60 dates from from_date to until_date.
	// Length of the appointment in minutes. It must be a length the service allows; for a scheduled
	// service only sessions of exactly this length are returned.
	DurationMinutes int `json:"-"`
	PlaceCount      int `json:"-"` // Number of places (people) to book. Outside the service party_min to party_max the list is empty.
	// Most times to return, 1 to 1000; 100 when absent. A longer result is cut off without a next
	// page: search fewer dates.
	Limit *int `json:"-"`
	// Staff, room or equipment already chosen, at most one per requirement, each as
	// requirement_id:resource_id. Only times with these are returned. Only for on_demand services.
	Choices []string `json:"-"`
	// Staff to serve beside the main one of a new booking of an on_demand service: only times when all
	// are free for their part. Each is a resource id (see resources); for one who takes over, the id, a
	// colon and the minutes from the start, for example id:30. At most 9. Needs permission to write
	// bookings.
	AdditionalStaff []string `json:"-"`
	Language        Language `json:"-"` // Canonical content language. Overrides Accept-Language for localized fields.
}

// The result of a search for free times.
type SearchAvailabilityOutput struct {
	Availability Availability `json:"availability"` // The times found.
}

type Availability struct {
	Zone       string                  `json:"zone"`       // IANA time zone of the service. The searched dates are read in it.
	Candidates []AvailabilityCandidate `json:"candidates"` // Bookable times, earliest first.
	// Why the list is empty, when known: no_availability_rule (no opening hours are set up),
	// customer_overlap (the customer of attendee_id is busy at every time) or offering_unavailable
	// (the service lacks active staff, rooms or equipment). Absent otherwise.
	EmptyReason UnavailabilityReason `json:"empty_reason,omitzero"`
}

type AvailabilityCandidate struct {
	// Seat types of this time with their prices. Absent when there are none; for on_demand times API
	// keys and delegated logins do not get them.
	PlaceClasses []AvailabilityClass `json:"place_classes,omitzero"`
	OccurrenceID string              `json:"occurrence_id,omitzero"` // Id of the session, for a scheduled service. Absent for a free time of an on_demand service.
	StartAt      time.Time           `json:"start_at"`               // Start of the appointment (UTC).
	EndAt        time.Time           `json:"end_at"`                 // End of the appointment (UTC).
	// The unit rate, not the total: with basis per_place it is per place, with per_party for the whole
	// booking. Absent when a per_place time has several seat types; read place_classes.
	DisplayPrice *Price `json:"display_price,omitzero"`
	// The cancellation deadline of a booking made for this time, in minutes before start_at. 0 means
	// up to the start.
	CancellationCutoffMinutes int `json:"cancellation_cutoff_minutes"`
	// Places still free in the session. Absent for a free time of an on_demand service for API keys
	// and delegated logins.
	AvailablePlaces *int `json:"available_places,omitzero"`
	// Who may be chosen for this time, for each requirement that offers a choice. The list does not
	// have to name everyone who is qualified. Empty when nothing can be chosen, and for sessions.
	Choices []AvailabilitySelection `json:"choices"`
	// Staff, rooms and equipment that make this time possible, per requirement: those sent in
	// choices, the others picked automatically. Not reserved and not promised. Empty for sessions.
	Assignments []AvailabilitySelection `json:"assignments"`
}

// One seat type of a time, with its price and places.
type AvailabilityClass struct {
	PlaceClassID string `json:"place_class_id"` // Id of the seat type at this time.
	// Id of the seat type of the service that this one comes from (see place_classes of the service).
	// Absent when there is none.
	TemplateID     string              `json:"template_id,omitzero"`
	Label          string              `json:"label"`              // Name of the seat type.
	SourceLanguage Language            `json:"source_language"`    // Language the label was written in.
	Localized      PlaceClassLocalized `json:"localized"`          // The label in the language chosen for this request, and which language that is.
	PriceBasis     PriceBasis          `json:"price_basis"`        // per_party: one price for the whole booking. per_place: the price is for each place.
	Price          string              `json:"price"`              // Price of this seat type, as a decimal amount.
	Currency       string              `json:"currency"`           // ISO 4217 currency code of price.
	Limit          int                 `json:"limit,omitzero"`     // Number of places of this type in the session. Absent when the type has no limit of its own.
	Available      *int                `json:"available,omitzero"` // Places of this type still free. Present only together with limit.
}

type PlaceClassLocalized struct {
	// The label in the best available language for the request, or as
	// originally written when there is none, with the language it is in.
	Label *Valuestring `json:"label,omitzero"`
}

// A field value together with the language it is in.
type Valuestring struct {
	Value    string   `json:"value"`    // The value, in the language given by language.
	Language Language `json:"language"` // Language the value is actually in, which may not be the requested one.
}

// What a price is for: per_party (the whole booking) or per_place (each place).
type PriceBasis string

const (
	PriceBasisPerParty PriceBasis = "per_party"
	PriceBasisPerPlace PriceBasis = "per_place"
)

// Values returns the valid PriceBasis values.
func (PriceBasis) Values() []string {
	return []string{
		string(PriceBasisPerParty),
		string(PriceBasisPerPlace),
	}
}

// String returns e as a plain string.
func (e PriceBasis) String() string {
	return string(e)
}

type Price struct {
	Basis PriceBasis `json:"basis"` // per_party: one price for the whole booking. per_place: the price is for each place.
	// The price to show, not a quote: the binding price is fixed when the booking is made. For a scheduled service and
	// for a session this is the lowest price if prices differ by seat type. For an on_demand service, price on the
	// service is its own price for a single appointment, and a staff member, room or equipment chosen for a requirement
	// may have a different one, which display_price counts.
	Amount   string `json:"amount"`
	Currency string `json:"currency"` // ISO 4217 currency code of amount.
	// Whether seat types of a scheduled service or of a session have different prices; amount is then the lowest.
	// In price of an on_demand service it is always false, and says nothing about prices by the staff, room or equipment
	// chosen for a requirement. In display_price of a service it is true when they differ, and amount is the lowest.
	HasVaryingPrices bool `json:"has_varying_prices"`
}

type AvailabilitySelection struct {
	RequirementID string   `json:"requirement_id"` // Id of the requirement of the service (see offerings).
	ResourceIDs   []string `json:"resource_ids"`   // Ids of staff, rooms or equipment (see resources).
}

// Why a time is not available. Each field of this type names the values it can
// hold.
type UnavailabilityReason string

const (
	UnavailabilityReasonNoAvailabilityRule    UnavailabilityReason = "no_availability_rule"
	UnavailabilityReasonPlaceClassRetired     UnavailabilityReason = "place_class_retired"
	UnavailabilityReasonCustomerOverlap       UnavailabilityReason = "customer_overlap"
	UnavailabilityReasonAttendeeAlreadyBooked UnavailabilityReason = "attendee_already_booked"
	UnavailabilityReasonOutsideAvailability   UnavailabilityReason = "outside_availability"
	UnavailabilityReasonCapacityUnavailable   UnavailabilityReason = "capacity_unavailable"
	UnavailabilityReasonBookingWindowClosed   UnavailabilityReason = "booking_window_closed"
	UnavailabilityReasonOfferingUnavailable   UnavailabilityReason = "offering_unavailable"
	UnavailabilityReasonAlreadyEnded          UnavailabilityReason = "already_ended"
)

// Values returns the valid UnavailabilityReason values.
func (UnavailabilityReason) Values() []string {
	return []string{
		string(UnavailabilityReasonNoAvailabilityRule),
		string(UnavailabilityReasonPlaceClassRetired),
		string(UnavailabilityReasonCustomerOverlap),
		string(UnavailabilityReasonAttendeeAlreadyBooked),
		string(UnavailabilityReasonOutsideAvailability),
		string(UnavailabilityReasonCapacityUnavailable),
		string(UnavailabilityReasonBookingWindowClosed),
		string(UnavailabilityReasonOfferingUnavailable),
		string(UnavailabilityReasonAlreadyEnded),
	}
}

type EffectiveWeekInput struct {
	// Staff, room or equipment to include. Repeat to ask for up to 50. Without it only the hours of
	// the outlet or organization are returned. Without it, or with more than one, an API key limited
	// to certain outlets must name the outlet, with the X-GD-Outlet-ID header or the outlet_id query
	// parameter.
	ResourceIDs []string `json:"-"`
	// Outlet of the request. The X-GD-Outlet-ID header does the same. With exactly one resource_id the
	// outlet of that resource is read.
	OutletID string `json:"-"`
	FromDate string `json:"-"` // First of the seven dates returned.
}

// The opening hours of one week.
type EffectiveWeekOutput struct {
	EffectiveWeek EffectiveWeek `json:"effective_week"` // The week.
}

type EffectiveWeek struct {
	Zone string `json:"zone"` // IANA time zone of days.
	// Seven days from from_date. With exactly one resource_id they are that resource; otherwise those
	// of the outlet or organization.
	Days          []EffectiveDay          `json:"days"`
	OutletWeek    *ResolvedWeek           `json:"outlet_week,omitzero"`    // Hours of the outlet or organization. Present only with resource_id.
	ResourceWeeks []ResourceEffectiveWeek `json:"resource_weeks,omitzero"` // Hours of each requested resource. Present only with resource_id.
}

type EffectiveDay struct {
	Date string `json:"date"` // Calendar date in the time zone of the week.
	// The day cut into open and closed spans, in time order.
	// One a minute at most, over 26 hours on the longest day of a clock change (Antarctica/Troll).
	Intervals []EffectiveInterval `json:"intervals"`
}

type EffectiveInterval struct {
	StartAt time.Time  `json:"start_at"` // Start of the span (UTC).
	EndAt   time.Time  `json:"end_at"`   // End of the span (UTC), not included.
	IsOpen  bool       `json:"is_open"`  // Whether it is open for appointments by opening hours. Existing bookings are not considered.
	Level   HoursLevel `json:"level"`    // Whose hours decide this span: organization, outlet or resource.
	// Set when a dated exception decides instead of the weekly hours: open (extra opening), closed
	// (closure such as a holiday) or busy (time blocked, such as time off).
	Exception ExceptionKind `json:"exception,omitzero"`
}

// Whose opening hours decide: organization, outlet or resource (a staff member,
// room or equipment).
type HoursLevel string

const (
	HoursLevelOrganization HoursLevel = "organization"
	HoursLevelOutlet       HoursLevel = "outlet"
	HoursLevelResource     HoursLevel = "resource"
)

// Values returns the valid HoursLevel values.
func (HoursLevel) Values() []string {
	return []string{
		string(HoursLevelOrganization),
		string(HoursLevelOutlet),
		string(HoursLevelResource),
	}
}

// String returns e as a plain string.
func (e HoursLevel) String() string {
	return string(e)
}

type ExceptionKind string

type ResolvedWeek struct {
	Zone string         `json:"zone"` // IANA time zone of these days.
	Days []EffectiveDay `json:"days"` // Seven days in order.
}

type ResourceEffectiveWeek struct {
	ResourceID string         `json:"resource_id"` // Id of the resource.
	Zone       string         `json:"zone"`        // IANA time zone of these days.
	Days       []EffectiveDay `json:"days"`        // Seven days in order.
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

type FetchBookingsLocalizedInput struct {
	WithAllocations bool       `json:"-"` // Adds allocations: the staff, rooms and equipment of each booking, with their names. Needs no further permission.
	StartAt         *time.Time `json:"-"` // Only bookings that start at or after this time.
	EndAt           *time.Time `json:"-"` // Only bookings that start at or before this time. It looks at the start, not the end.
	ResourceID      string     `json:"-"` // Only bookings that this staff member, room or equipment serves, or served last for a closed one.
	OfferingID      string     `json:"-"` // Only bookings of this service.
	PartyContactID  string     `json:"-"` // Only bookings where this contact booked or is the person the booking is for.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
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
	Total        TotalMode       `json:"-"`
	ContactID    string          `json:"-"` // Only bookings made by this contact.
	OccurrenceID string          `json:"-"` // Only bookings on this session or private time slot.
	SeriesID     string          `json:"-"` // Only bookings of this course or repeat booking.
	Status       []BookingStatus `json:"-"` // Only bookings with one of these statuses. Voided bookings are left out unless asked for here.
	Language     Language        `json:"-"` // Canonical content language. Overrides Accept-Language for localized fields.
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

type BookingStatus string

const (
	BookingStatusWaitlisted BookingStatus = "waitlisted"
	BookingStatusPending    BookingStatus = "pending"
	BookingStatusConfirmed  BookingStatus = "confirmed"
	BookingStatusCheckedIn  BookingStatus = "checked_in"
	BookingStatusCompleted  BookingStatus = "completed"
	BookingStatusNoShow     BookingStatus = "no_show"
	BookingStatusCancelled  BookingStatus = "cancelled"
	BookingStatusVoided     BookingStatus = "voided"
)

// Values returns the valid BookingStatus values.
func (BookingStatus) Values() []string {
	return []string{
		string(BookingStatusWaitlisted),
		string(BookingStatusPending),
		string(BookingStatusConfirmed),
		string(BookingStatusCheckedIn),
		string(BookingStatusCompleted),
		string(BookingStatusNoShow),
		string(BookingStatusCancelled),
		string(BookingStatusVoided),
	}
}

// String returns e as a plain string.
func (e BookingStatus) String() string {
	return string(e)
}

type ListBookingsOutput struct {
	Bookings ListPageBooking `json:"bookings"` // The bookings of this page.
}

// One page of a list, selected by page number or by cursor.
type ListPageBooking struct {
	Data     []Booking `json:"data"`      // Items of this page; never null.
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

type Booking struct {
	// The booker's name, given instead of contact_id to a caller that may not read that customer record. No phone
	// number or e-mail address.
	Guest *BookingGuest `json:"guest,omitzero"`
	// Name of the person the booking is for, given instead of recipient_contact_id to a caller that may not read that
	// customer record. No phone number or e-mail address.
	Recipient      *BookingGuest       `json:"recipient,omitzero"`
	SourceLanguage Language            `json:"source_language"` // Language label was written in.
	Localized      OccurrenceLocalized `json:"localized"`       // label in the language chosen for this request, and which language that is.
	Admissions     []Admission         `json:"admissions"`      // One entry for each place, cancelled ones included.
	// Staff, rooms and equipment assigned now; empty when none is assigned or visible, as after the appointment is
	// closed. Present only when requested with with_allocations.
	Allocations        []BookingAllocation `json:"allocations,omitzero"`
	Zone               string              `json:"zone,omitzero"`                 // IANA time zone in which to show start_at and end_at. Absent when none is stored.
	StartAt            time.Time           `json:"start_at"`                      // Start of the appointment (UTC).
	CreateAt           time.Time           `json:"create_at"`                     // When the booking was made (UTC).
	EndAt              time.Time           `json:"end_at"`                        // End of the appointment (UTC).
	OfferingID         string              `json:"offering_id,omitzero"`          // Id of the booked service. Absent when there is none.
	Label              string              `json:"label,omitzero"`                // Name of the session, or of the service for a time the customer picked. Absent when there is none.
	ID                 string              `json:"id"`                            // Id of the booking.
	OutletID           string              `json:"outlet_id,omitzero"`            // Outlet of the booking. Absent when it belongs to no outlet.
	OccurrenceID       string              `json:"occurrence_id"`                 // Id of the session, or of the private time slot, that the booking is on.
	ContactID          string              `json:"contact_id,omitzero"`           // Contact who booked. Absent when there is none or guest is given instead.
	RecipientContactID string              `json:"recipient_contact_id,omitzero"` // Contact the booking is for. Absent when there is none or recipient is given instead.
	PlaceCount         int                 `json:"place_count"`                   // Number of places that are not cancelled.
	Mode               OfferingMode        `json:"mode"`                          // scheduled: places in a session set in advance. on_demand: a time picked for this customer.
	// waitlisted: waiting for a place; no time is held. pending: waiting to be confirmed until pending_expires_at.
	// Then, until the service closes it, it may still read pending, but its time is offered again and it cannot
	// be moved. confirmed: agreed and expected. checked_in: the customer arrived. completed: attendance recorded
	// and booking closed. no_show: the customer did not arrive. cancelled. voided: recorded by mistake and
	// withdrawn; not a cancellation.
	Status           BookingStatus `json:"status"`
	PendingExpiresAt *time.Time    `json:"pending_expires_at,omitzero"` // Deadline to confirm a pending booking (UTC). Absent when there is no deadline.
	WaitlistPosition int           `json:"waitlist_position,omitzero"`  // Position in the waiting line of the session, starting at 1. Absent when not waiting.
	SeriesID         string        `json:"series_id,omitzero"`          // Id of the course or repeat booking this booking is part of. Absent for a single booking.
	SeriesIndex      *int          `json:"series_index,omitzero"`       // Position of this date in the series, starting at 0. Absent for a single booking.
	Origin           BookingOrigin `json:"origin"`                      // normal: booked ahead. recorded: entered by an administrator after the appointment had ended.
	Terms            AcceptedTerms `json:"terms"`                       // The agreed price. A cancelled booking still shows the agreed terms; they are not an amount owed.
}

// BookingGuest names a customer whose record the caller may not read.
type BookingGuest struct {
	Name string `json:"name"` // Display name of the customer.
}

type OccurrenceLocalized struct {
	// The label in the best available language for the request, or as
	// originally written when there is none, with the language it is in.
	Label *Valuestring `json:"label,omitzero"`
}

type Admission struct {
	// Name of the person who takes this place, given instead of contact_id to a caller that may not read that
	// customer record. No phone number or e-mail address.
	Guest           *BookingGuest `json:"guest,omitzero"`
	PlaceClassLabel string        `json:"place_class_label"` // Name of the seat type of this place.
	// booked: expected. checked_in: arrived. attended: recorded as attended. no_show: did not arrive.
	// cancelled: the place was given up. voided: it was recorded by mistake and withdrawn.
	AttendanceState AttendanceState `json:"attendance_state"`
	ID              string          `json:"id"`                  // Id of the place.
	PlaceClassID    string          `json:"place_class_id"`      // Id of the seat type of this place.
	ContactID       string          `json:"contact_id,omitzero"` // Contact who takes this place. Absent when none is named or guest is given instead.
}

type AttendanceState string

const (
	AttendanceStateBooked    AttendanceState = "booked"
	AttendanceStateCheckedIn AttendanceState = "checked_in"
	AttendanceStateAttended  AttendanceState = "attended"
	AttendanceStateNoShow    AttendanceState = "no_show"
	AttendanceStateCancelled AttendanceState = "cancelled"
	AttendanceStateVoided    AttendanceState = "voided"
)

// Values returns the valid AttendanceState values.
func (AttendanceState) Values() []string {
	return []string{
		string(AttendanceStateBooked),
		string(AttendanceStateCheckedIn),
		string(AttendanceStateAttended),
		string(AttendanceStateNoShow),
		string(AttendanceStateCancelled),
		string(AttendanceStateVoided),
	}
}

// String returns e as a plain string.
func (e AttendanceState) String() string {
	return string(e)
}

type BookingAllocation struct {
	SourceLanguage Language          `json:"source_language"` // Language label was written in.
	Localized      ResourceLocalized `json:"localized"`       // label in the language chosen for this request, and which language that is.
	// Id of the requirement of the service that is filled. Absent for a person added to the booking beside those the
	// service asks for.
	RequirementID string       `json:"requirement_id,omitzero"`
	ResourceID    string       `json:"resource_id"` // Id of the staff member, room or equipment.
	Kind          ResourceKind `json:"kind"`        // What it is: a person, a room or equipment.
	Label         string       `json:"label"`       // Name of the staff member, room or equipment.
	// Both or neither: set only by a handover, on the person it cuts short and on
	// those who take over.
	StartAt *time.Time `json:"start_at,omitzero"`
	EndAt   *time.Time `json:"end_at,omitzero"`
}

type ResourceLocalized struct {
	// The label in the best available language for the request, or as
	// originally written when there is none, with the language it is in.
	Label *Valuestring `json:"label,omitzero"`
}

// What a resource is: person (staff, someone who performs services), space (a
// room or place) or equipment.
type ResourceKind string

const (
	ResourceKindPerson    ResourceKind = "person"
	ResourceKindSpace     ResourceKind = "space"
	ResourceKindEquipment ResourceKind = "equipment"
)

// Values returns the valid ResourceKind values.
func (ResourceKind) Values() []string {
	return []string{
		string(ResourceKindPerson),
		string(ResourceKindSpace),
		string(ResourceKindEquipment),
	}
}

// String returns e as a plain string.
func (e ResourceKind) String() string {
	return string(e)
}

// How a service is booked: on_demand (the customer picks a free time) or
// scheduled (the customer takes places in a session set in advance).
type OfferingMode string

const (
	OfferingModeOnDemand  OfferingMode = "on_demand"
	OfferingModeScheduled OfferingMode = "scheduled"
)

// Values returns the valid OfferingMode values.
func (OfferingMode) Values() []string {
	return []string{
		string(OfferingModeOnDemand),
		string(OfferingModeScheduled),
	}
}

// String returns e as a plain string.
func (e OfferingMode) String() string {
	return string(e)
}

// BookingOrigin says how a booking entered the system.
type BookingOrigin string

const (
	BookingOriginNormal   BookingOrigin = "normal"
	BookingOriginRecorded BookingOrigin = "recorded"
)

// Values returns the valid BookingOrigin values.
func (BookingOrigin) Values() []string {
	return []string{
		string(BookingOriginNormal),
		string(BookingOriginRecorded),
	}
}

// String returns e as a plain string.
func (e BookingOrigin) String() string {
	return string(e)
}

type AcceptedTerms struct {
	Price AcceptedPrice `json:"price"` // The agreed price.
}

type AcceptedPrice struct {
	Basis    PriceBasis     `json:"basis"`    // How the price is counted.
	Currency string         `json:"currency"` // Currency of the amounts, as an ISO 4217 code.
	Lines    []AcceptedLine `json:"lines"`
	Total    string         `json:"total"` // Total of all lines, as a decimal string.
}

type AcceptedLine struct {
	CancellationCutoffMinutes *int   `json:"cancellation_cutoff_minutes"` // Minutes before the start after which a cancellation is late. Null when there is no cut-off.
	SeriesIndex               *int   `json:"series_index,omitzero"`       // Position of the date in a series, starting at 0. Absent outside a series.
	PlaceClassID              string `json:"place_class_id,omitzero"`     // Id of the seat type. Absent when the service has none.
	Quantity                  int    `json:"quantity"`                    // Number of places at this price.
	UnitPrice                 string `json:"unit_price"`                  // Price of one place, as a decimal string.
}

type MakeupRefusalDetails struct {
	Pointer string `json:"pointer"` // JSON pointer to the refused part of the request.
}

type AvailabilitySlotUnavailableDetails struct {
	Pointer       string               `json:"pointer,omitzero"`        // JSON pointer to the request member at fault, when there is one.
	ResourceID    string               `json:"resource_id,omitzero"`    // Id of the resource that is not available, when one resource is the cause.
	ResourceKind  ResourceKind         `json:"resource_kind,omitzero"`  // Kind of that resource.
	ResourceLabel string               `json:"resource_label,omitzero"` // Name of that resource.
	Reason        UnavailabilityReason `json:"reason"`                  // Why the time cannot be taken.
}

type PlaceClassRequiredDetails struct {
	Pointer      string             `json:"pointer"`       // JSON pointer to the part of the request that needs a class.
	PlaceClasses []PlaceClassChoice `json:"place_classes"` // The classes to choose from.
}

type PlaceClassChoice struct {
	PlaceClassID string `json:"place_class_id"`       // Id of the class in this session.
	TemplateID   string `json:"template_id,omitzero"` // Id of the service's class it was made from.
	Label        string `json:"label"`                // Name of the class.
}

type ConstraintSubject struct {
	// What the finding is about: offering (service), person (staff), resource, occurrence (session) or
	// booking.
	Kind ConstraintSubjectKind `json:"kind"`
}

type ConstraintSubjectKind string

const (
	ConstraintSubjectKindOffering   ConstraintSubjectKind = "offering"
	ConstraintSubjectKindPerson     ConstraintSubjectKind = "person"
	ConstraintSubjectKindResource   ConstraintSubjectKind = "resource"
	ConstraintSubjectKindOccurrence ConstraintSubjectKind = "occurrence"
	ConstraintSubjectKindBooking    ConstraintSubjectKind = "booking"
)

// Values returns the valid ConstraintSubjectKind values.
func (ConstraintSubjectKind) Values() []string {
	return []string{
		string(ConstraintSubjectKindOffering),
		string(ConstraintSubjectKindPerson),
		string(ConstraintSubjectKindResource),
		string(ConstraintSubjectKindOccurrence),
		string(ConstraintSubjectKindBooking),
	}
}

// String returns e as a plain string.
func (e ConstraintSubjectKind) String() string {
	return string(e)
}

type ConstraintDetails struct {
	StartAt  time.Time `json:"start_at"`           // Start of the checked time (UTC).
	EndAt    time.Time `json:"end_at"`             // End of the checked time (UTC).
	CutoffAt time.Time `json:"cutoff_at,omitzero"` // The cancellation deadline that has passed (UTC). Absent for other rules.
}

type CreateBookingRequest struct {
	// True, or left out, creates the booking as confirmed. False holds it as pending until staff confirm it in
	// the web app; otherwise it is cancelled when the hold ends, and the customer may be told. With
	// is_waitlist_accepted a full session puts the booking on the waitlist, and true is refused.
	IsConfirmedImmediately *bool              `json:"is_confirmed_immediately,omitzero"`
	ContactID              string             `json:"contact_id"`                    // CRM contact id of the customer who books.
	RecipientContactID     string             `json:"recipient_contact_id,omitzero"` // CRM contact id of the person served, when it is not the customer.
	Places                 []BookingPlace     `json:"places"`                        // The places booked. A free time takes exactly one entry, without a class.
	IsWaitlistAccepted     bool               `json:"is_waitlist_accepted,omitzero"` // True joins the waitlist when the session is full.
	Destination            BookingDestination `json:"destination"`                   // Session or free time to book.
	AcceptedTerms          SentTerms          `json:"accepted_terms"`                // The price shown.
	// Ties the write to the preview. A delegated login or an API key has to send
	// it.
	ExpectedReviewDigest string `json:"expected_review_digest,omitzero"`
}

// BookingPlace is one group of places of a new booking.
type BookingPlace struct {
	PlaceClassID string   `json:"place_class_id,omitzero"` // Id of the class (seat type) of these places. Required when the session sells classes.
	Quantity     int      `json:"quantity"`                // Number of places.
	ContactIDs   []string `json:"contact_ids,omitzero"`    // CRM contact ids of the people taking these places, at most one per place.
}

type PrivateBookingDestination struct {
	Kind            OfferingMode     `json:"kind"`             // Always on_demand.
	OfferingID      string           `json:"offering_id"`      // Id of the service to book.
	StartAt         time.Time        `json:"start_at"`         // Start time, as an RFC 3339 time with offset.
	DurationMinutes int              `json:"duration_minutes"` // Length in minutes, one the service offers.
	Choices         []ResourceChoice `json:"choices,omitzero"` // Staff, rooms and equipment picked, one entry per requirement. What is left out is assigned by the service.
	// People who serve beside the one staff member that the service asks for; a service that asks for no person or
	// for several takes none. New and recorded bookings only: a move keeps who was added.
	AdditionalStaff []AdditionalStaffEntry `json:"additional_staff,omitzero"`
}

type ResourceChoice struct {
	RequirementID string `json:"requirement_id,omitzero"` // Id of the service requirement that is filled.
	ResourceID    string `json:"resource_id,omitzero"`    // Id of the resource (person, room or equipment) that fills it.
}

// AdditionalStaffEntry is one person to serve beside the main person.
type AdditionalStaffEntry struct {
	ResourceID         string              `json:"resource_id"`                   // Id of an active staff member of the outlet of the service.
	Mode               AdditionalStaffMode `json:"mode"`                          // together: serves for the whole appointment. takes_over: starts at the handover.
	StartOffsetMinutes int                 `json:"start_offset_minutes,omitzero"` // Minutes from the appointment start. Required for takes_over; refused for together.
}

// AdditionalStaffMode is how an added person serves.
type AdditionalStaffMode string

const (
	AdditionalStaffModeTogether  AdditionalStaffMode = "together"
	AdditionalStaffModeTakesOver AdditionalStaffMode = "takes_over"
)

// Values returns the valid AdditionalStaffMode values.
func (AdditionalStaffMode) Values() []string {
	return []string{
		string(AdditionalStaffModeTogether),
		string(AdditionalStaffModeTakesOver),
	}
}

// Validate reports whether e is a defined AdditionalStaffMode value.
func (e AdditionalStaffMode) Validate() error {
	switch e {
	case AdditionalStaffModeTogether, AdditionalStaffModeTakesOver:
		return nil
	default:
		return errors.New("invalid AdditionalStaffMode: " + string(e))
	}
}

// String returns e as a plain string.
func (e AdditionalStaffMode) String() string {
	return string(e)
}

type ScheduledBookingDestination struct {
	Places       []PlaceSelection `json:"places,omitzero"` // For a move only: the places by class in the new session. Without it the classes stay.
	Kind         OfferingMode     `json:"kind"`            // Always scheduled.
	OccurrenceID string           `json:"occurrence_id"`   // Id of the session.
}

// PlaceSelection is a number of places of one seat type.
type PlaceSelection struct {
	PlaceClassID string `json:"place_class_id,omitzero"` // Id of the class (seat type) of these places.
	Quantity     int    `json:"quantity"`                // Number of places.
}

// The price you agree to. Send the accepted_terms that the preview answered,
// unchanged.
type SentTerms struct {
	Price SentPrice `json:"price"` // The agreed price.
}

// The price in accepted_terms.
type SentPrice struct {
	Basis    string         `json:"basis"`    // Send back what the preview answered.
	Currency *string        `json:"currency"` // Send back what the preview answered.
	Lines    []AcceptedLine `json:"lines"`
	Total    string         `json:"total"` // Total of all lines, as a decimal string.
}

type InventoryReceipt struct {
	ID string `json:"id"` // Id of the record that was written.
}

type FetchBookingsByIDLocalizedInput struct {
	ID              string   `json:"-"` // Id of the booking.
	WithAllocations bool     `json:"-"` // Adds allocations: the staff, rooms and equipment of the booking, with their names. Needs no further permission.
	Language        Language `json:"-"` // Canonical content language. Overrides Accept-Language for localized fields.
}

type GetBookingOutput struct {
	Booking Booking `json:"booking"` // The booking.
}

type CancelBookingRequest struct {
	// Who asked for the cancellation: the customer or the business. Never claim the customer did when
	// they did not.
	RequestedBy     MoveRequester `json:"requested_by"`
	ExpectedVersion int           `json:"expected_version"` // Version of the booking that was shown.
	ID              string        `json:"-"`                // Id of the record.
	// Ties the write to the preview. A delegated login or an API key has to send
	// it.
	ExpectedReviewDigest string `json:"expected_review_digest,omitzero"`
	Reason               string `json:"reason"` // Why it is cancelled. The customer may see it.
}

type MoveRequester string

const (
	MoveRequesterBusiness MoveRequester = "business"
	MoveRequesterCustomer MoveRequester = "customer"
)

// Values returns the valid MoveRequester values.
func (MoveRequester) Values() []string {
	return []string{
		string(MoveRequesterBusiness),
		string(MoveRequesterCustomer),
	}
}

// String returns e as a plain string.
func (e MoveRequester) String() string {
	return string(e)
}

type PreviewCancelBookingInput struct {
	RequestedBy MoveRequester `json:"requested_by"` // Who asked for the cancellation: the customer or the business.
	ID          string        `json:"-"`            // Id of the booking.
	Reason      string        `json:"reason"`       // Why it is cancelled. The customer may see it.
}

type CancelBookingPreview struct {
	Terms       AcceptedTerms       `json:"terms"`             // The price and cancellation cut-off the booking has afterwards.
	Findings    []BookingFinding    `json:"findings,omitzero"` // Rules that the write breaks, with how each one is enforced.
	Labels      []ReviewLabel       `json:"labels"`            // Display names of the ids in review, seat types included.
	Review      CancelBookingReview `json:"review"`            // The facts of what the cancellation does.
	WriteInputs CancelWriteInputs   `json:"write_inputs"`      // Inputs to add to the caller's own to do what review shows.
}

// BookingFinding is a rule that a booking preview finds broken.
type BookingFinding struct {
	Code string `json:"code"` // Which rule is broken, for example APPOINTMENT_OUTSIDE_HOURS.
	// notify: the write goes through and notes it. confirm, block: the write is refused; only staff in
	// the GatherDeal web app can accept a confirm finding.
	Enforcement Enforcement           `json:"enforcement"`
	Subject     ConstraintSubject     `json:"subject"` // What the finding is about.
	Details     BookingFindingDetails `json:"details"` // The time the finding is about.
}

// How a finding applies: block refuses the request and cannot be waived;
// confirm refuses it until a permitted caller acknowledges the finding and
// gives a reason; notify does not refuse and is reported as a warning.
type Enforcement string

const (
	EnforcementBlock   Enforcement = "block"
	EnforcementConfirm Enforcement = "confirm"
	EnforcementNotify  Enforcement = "notify"
)

// Values returns the valid Enforcement values.
func (Enforcement) Values() []string {
	return []string{
		string(EnforcementBlock),
		string(EnforcementConfirm),
		string(EnforcementNotify),
	}
}

// BookingFindingDetails is the time a finding of a booking preview is about.
type BookingFindingDetails struct {
	StartAt time.Time `json:"start_at"` // Start of the checked time (UTC).
	EndAt   time.Time `json:"end_at"`   // End of the checked time (UTC).
}

// ReviewLabel names one id of a review.
type ReviewLabel struct {
	ID   string `json:"id"`   // Id as it appears in review.
	Name string `json:"name"` // Display name.
}

// CancelBookingReview holds the facts of a cancellation.
type CancelBookingReview struct {
	BookingID            string            `json:"booking_id"`                 // Id of the booking.
	BookingVersion       int               `json:"booking_version"`            // Version of the booking.
	ContactID            string            `json:"contact_id"`                 // Id of the contact who booked.
	OfferingID           string            `json:"offering_id"`                // Id of the service.
	OutletID             string            `json:"outlet_id,omitzero"`         // Id of the outlet. Absent without outlets.
	TimeZone             string            `json:"time_zone"`                  // Time zone of the appointment.
	OccurrenceID         string            `json:"occurrence_id"`              // Id of the session or time booked.
	StartAt              time.Time         `json:"start_at"`                   // Start of the appointment.
	EndAt                time.Time         `json:"end_at"`                     // End of the appointment.
	ResourceIDs          []string          `json:"resource_ids"`               // Ids of the assigned staff, rooms and equipment.
	IsUnassigned         bool              `json:"is_unassigned"`              // Whether staff is still to be assigned.
	Price                AcceptedPrice     `json:"price"`                      // Price of the booking.
	CancellationDeadline time.Time         `json:"cancellation_deadline_at"`   // Time after which a cancellation by the customer is late.
	MeetingLinkHash      string            `json:"meeting_link_hash,omitzero"` // Fingerprint of the meeting link. Absent without a link.
	RequestedBy          MoveRequester     `json:"requested_by"`               // Who asked for the cancellation.
	Reason               string            `json:"reason"`                     // Reason given. The customer may see it.
	Messages             []ReviewedMessage `json:"messages"`                   // Messages that will be queued for the customer.
	NoMessageReason      NoMessageReason   `json:"no_message_reason,omitzero"` // Why no message is queued. Absent when there are messages.
	MayNotifyOthers      bool              `json:"has_waitlist_notice"`        // Whether waitlisted customers may be told that a place is free.
	NoticeCodes          []string          `json:"notice_codes"`               // Codes of the rules the cancellation breaks without being refused.
}

// ReviewedMessage is a message that will be queued for a customer.
type ReviewedMessage struct {
	Kind      BookingMessageKind `json:"kind"`            // What the message tells the customer.
	ContactID string             `json:"contact_id"`      // Id of the contact who receives it.
	DueAt     time.Time          `json:"due_at,omitzero"` // When it is sent. Absent for a message sent at once.
}

// What a message to the customer is about. `upcoming` is the reminder, sent some
// time before the start; the others are sent when the change happens.
type BookingMessageKind string

const (
	BookingMessageKindWaitlistOffer  BookingMessageKind = "waitlist_offer"
	BookingMessageKindCreated        BookingMessageKind = "created"
	BookingMessageKindConfirmed      BookingMessageKind = "confirmed"
	BookingMessageKindRescheduled    BookingMessageKind = "rescheduled"
	BookingMessageKindCancelled      BookingMessageKind = "cancelled"
	BookingMessageKindUpcoming       BookingMessageKind = "upcoming"
	BookingMessageKindWaitlisted     BookingMessageKind = "waitlisted"
	BookingMessageKindWaitlistClosed BookingMessageKind = "waitlist_closed"
	BookingMessageKindChanged        BookingMessageKind = "changed"
)

// Values returns the valid BookingMessageKind values.
func (BookingMessageKind) Values() []string {
	return []string{
		string(BookingMessageKindWaitlistOffer),
		string(BookingMessageKindCreated),
		string(BookingMessageKindConfirmed),
		string(BookingMessageKindRescheduled),
		string(BookingMessageKindCancelled),
		string(BookingMessageKindUpcoming),
		string(BookingMessageKindWaitlisted),
		string(BookingMessageKindWaitlistClosed),
		string(BookingMessageKindChanged),
	}
}

// String returns e as a plain string.
func (e BookingMessageKind) String() string {
	return string(e)
}

// NoMessageReason says why no message is queued for the customer.
type NoMessageReason string

const (
	NoMessageReasonNoChannel         NoMessageReason = "no_channel"
	NoMessageReasonStatusMessagesOff NoMessageReason = "status_messages_off"
	NoMessageReasonWaitlisted        NoMessageReason = "waitlisted"
	NoMessageReasonNothingChanged    NoMessageReason = "nothing_changed"
)

// Values returns the valid NoMessageReason values.
func (NoMessageReason) Values() []string {
	return []string{
		string(NoMessageReasonNoChannel),
		string(NoMessageReasonStatusMessagesOff),
		string(NoMessageReasonWaitlisted),
		string(NoMessageReasonNothingChanged),
	}
}

// String returns e as a plain string.
func (e NoMessageReason) String() string {
	return string(e)
}

type CancelWriteInputs struct {
	ExpectedVersion int `json:"expected_version"` // Version of the booking that was shown.
	// Ties the cancellation to the preview. A delegated login or an API key has
	// to send it.
	ExpectedReviewDigest string `json:"expected_review_digest"`
}

type RescheduleBookingRequest struct {
	ExpectedVersion int                `json:"expected_version"`        // Version of the booking that was shown.
	ID              string             `json:"-"`                       // Id of the record.
	Destination     BookingDestination `json:"destination"`             // Session or free time to move to.
	RequestedBy     MoveRequester      `json:"requested_by"`            // Who asked for the move: the customer or the business. Never claim the customer did when they did not.
	AcceptedTerms   *SentTerms         `json:"accepted_terms,omitzero"` // The price shown. Only for a move the customer asked for.
	// Ties the write to the preview. A delegated login or an API key has to send
	// it.
	ExpectedReviewDigest string `json:"expected_review_digest,omitzero"`
}

type CustomerActionDetails struct {
	Action CustomerAction `json:"action"` // The action the service does not offer to customers.
}

type CustomerAction string

const (
	CustomerActionBook       CustomerAction = "book"
	CustomerActionReschedule CustomerAction = "reschedule"
	CustomerActionCancel     CustomerAction = "cancel"
	CustomerActionAmend      CustomerAction = "amend"
)

// Values returns the valid CustomerAction values.
func (CustomerAction) Values() []string {
	return []string{
		string(CustomerActionBook),
		string(CustomerActionReschedule),
		string(CustomerActionCancel),
		string(CustomerActionAmend),
	}
}

// String returns e as a plain string.
func (e CustomerAction) String() string {
	return string(e)
}

type CustomerUpcomingLimitDetails struct {
	Limit int `json:"limit"` // Most upcoming appointments a customer may hold.
}

type PreviewRescheduleBookingInput struct {
	ID          string             `json:"-"`            // Id of the booking.
	Destination BookingDestination `json:"destination"`  // Session or free time to move to.
	RequestedBy MoveRequester      `json:"requested_by"` // Who asked for the move: the customer or the business.
}

type MoveBookingPreview struct {
	Terms       AcceptedTerms     `json:"terms"`             // The price and cancellation cut-off the booking has afterwards.
	Findings    []BookingFinding  `json:"findings,omitzero"` // Rules that the write breaks, with how each one is enforced.
	Labels      []ReviewLabel     `json:"labels"`            // Display names of the ids in review, seat types included.
	Review      MoveBookingReview `json:"review"`            // The facts of what the move does.
	WriteInputs MoveWriteInputs   `json:"write_inputs"`      // Inputs to add to the caller's own to do what review shows.
}

// MoveBookingReview holds the facts of a move.
type MoveBookingReview struct {
	BookingID               string            `json:"booking_id"`                     // Id of the booking.
	BookingVersion          int               `json:"booking_version"`                // Version of the booking.
	ContactID               string            `json:"contact_id"`                     // Id of the contact who booked.
	OfferingID              string            `json:"offering_id"`                    // Id of the service.
	OutletID                string            `json:"outlet_id,omitzero"`             // Id of the outlet. Absent without outlets.
	TimeZone                string            `json:"time_zone"`                      // Time zone of the appointment.
	OccurrenceID            string            `json:"occurrence_id"`                  // Id of the session or time booked.
	StartAt                 time.Time         `json:"start_at"`                       // Start of the appointment.
	EndAt                   time.Time         `json:"end_at"`                         // End of the appointment.
	ResourceIDs             []string          `json:"resource_ids"`                   // Ids of the assigned staff, rooms and equipment.
	IsUnassigned            bool              `json:"is_unassigned"`                  // Whether staff is still to be assigned.
	Price                   AcceptedPrice     `json:"price"`                          // Price of the booking.
	CancellationDeadline    time.Time         `json:"cancellation_deadline_at"`       // Time after which a cancellation by the customer is late.
	MeetingLinkHash         string            `json:"meeting_link_hash,omitzero"`     // Fingerprint of the meeting link. Absent without a link.
	AdditionalStaff         []ReviewedStaff   `json:"additional_staff,omitzero"`      // People serving beside the main person before the move; their ids are in resource_ids too. Absent without any.
	NewAdditionalStaff      []ReviewedStaff   `json:"new_additional_staff,omitzero"`  // People serving beside the main person after the move. Absent without any.
	NewOccurrenceID         string            `json:"new_occurrence_id"`              // Id of the session or time after the move.
	NewTimeZone             string            `json:"new_time_zone"`                  // Time zone of the appointment after the move.
	NewStartAt              time.Time         `json:"new_start_at"`                   // Start after the move.
	NewEndAt                time.Time         `json:"new_end_at"`                     // End after the move.
	NewResourceIDs          []string          `json:"new_resource_ids"`               // Ids of the staff, rooms and equipment after the move.
	NewIsUnassigned         bool              `json:"is_new_unassigned"`              // Whether staff is still to be assigned after the move.
	NewPrice                AcceptedPrice     `json:"new_price"`                      // Price after the move.
	NewCancellationDeadline time.Time         `json:"new_cancellation_deadline_at"`   // Time after which a cancellation is late, after the move.
	NewMeetingLinkHash      string            `json:"new_meeting_link_hash,omitzero"` // Fingerprint of the meeting link after the move. Absent without a link.
	RequestedBy             MoveRequester     `json:"requested_by"`                   // Who asked for the move.
	Messages                []ReviewedMessage `json:"messages"`                       // Messages that will be queued for the customer.
	NoMessageReason         NoMessageReason   `json:"no_message_reason,omitzero"`     // Why no message is queued. Absent when there are messages.
	MayNotifyOthers         bool              `json:"has_waitlist_notice"`            // Whether waitlisted customers may be told that a place is free.
	NoticeCodes             []string          `json:"notice_codes"`                   // Codes of the rules the move breaks without being refused.
}

// ReviewedStaff is one person serving beside the main person of a review.
type ReviewedStaff struct {
	ResourceID         string    `json:"resource_id"`                   // Id of the staff member.
	Mode               StaffMode `json:"mode"`                          // together: serves for the whole appointment. takes_over: starts at the handover.
	StartOffsetMinutes int       `json:"start_offset_minutes,omitzero"` // Minutes from the appointment start to the handover. Only for takes_over.
}

// StaffMode is how an added person shares the booking with its main person.
type StaffMode string

const (
	StaffModeTogether  StaffMode = "together"
	StaffModeTakesOver StaffMode = "takes_over"
)

// Values returns the valid StaffMode values.
func (StaffMode) Values() []string {
	return []string{
		string(StaffModeTogether),
		string(StaffModeTakesOver),
	}
}

// String returns e as a plain string.
func (e StaffMode) String() string {
	return string(e)
}

type MoveWriteInputs struct {
	ExpectedVersion int `json:"expected_version"` // Version of the booking that was shown.
	// Ties the move to the preview. A delegated login or an API key has to send
	// it.
	ExpectedReviewDigest string     `json:"expected_review_digest"`
	AcceptedTerms        *SentTerms `json:"accepted_terms,omitzero"` // The price shown. Only for a move the customer asked for.
}

type PreviewBookingInput struct {
	// True, or left out, creates the booking as confirmed. False holds it as pending until staff confirm it in
	// the web app; otherwise it is cancelled when the hold ends, and the customer may be told. With
	// is_waitlist_accepted a full session puts the booking on the waitlist, and true is refused.
	IsConfirmedImmediately *bool              `json:"is_confirmed_immediately,omitzero"`
	ContactID              string             `json:"contact_id"`                    // CRM contact id of the customer who books.
	RecipientContactID     string             `json:"recipient_contact_id,omitzero"` // CRM contact id of the person served, when it is not the customer.
	Places                 []BookingPlace     `json:"places"`                        // The places booked. A free time takes exactly one entry, without a class.
	IsWaitlistAccepted     bool               `json:"is_waitlist_accepted,omitzero"` // True joins the waitlist when the session is full.
	Destination            BookingDestination `json:"destination"`                   // Session or free time to book.
}

type CreateBookingPreview struct {
	Terms       AcceptedTerms       `json:"terms"`             // The price and cancellation cut-off the booking has afterwards.
	Findings    []BookingFinding    `json:"findings,omitzero"` // Rules that the write breaks, with how each one is enforced.
	Labels      []ReviewLabel       `json:"labels"`            // Display names of the ids in review, seat types included.
	Review      CreateBookingReview `json:"review"`            // The facts of what creating the booking does.
	WriteInputs CreateWriteInputs   `json:"write_inputs"`      // Inputs to add to the caller's own to do what review shows.
}

// CreateBookingReview holds the facts of a booking about to be made.
type CreateBookingReview struct {
	ContactID            string          `json:"contact_id"`                 // Id of the contact who books.
	OfferingID           string          `json:"offering_id"`                // Id of the service.
	OutletID             string          `json:"outlet_id,omitzero"`         // Id of the outlet. Absent without outlets.
	TimeZone             string          `json:"time_zone"`                  // Time zone of the appointment.
	OccurrenceID         string          `json:"occurrence_id,omitzero"`     // Id of the session. Absent when a free time is booked.
	StartAt              time.Time       `json:"start_at"`                   // Start of the appointment.
	EndAt                time.Time       `json:"end_at"`                     // End of the appointment.
	ResourceIDs          []string        `json:"resource_ids"`               // Ids of the assigned staff, rooms and equipment.
	IsUnassigned         bool            `json:"is_unassigned"`              // Whether staff is still to be assigned.
	Price                AcceptedPrice   `json:"price"`                      // Price of the booking.
	CancellationDeadline time.Time       `json:"cancellation_deadline_at"`   // Time after which a cancellation by the customer is late.
	MeetingLinkHash      string          `json:"meeting_link_hash,omitzero"` // Fingerprint of the meeting link. Absent without a link.
	AdditionalStaff      []ReviewedStaff `json:"additional_staff,omitzero"`  // People serving beside the main person; their ids are in resource_ids too. Absent without any.
	PlaceCount           int             `json:"place_count"`                // Number of places booked.
	// Status the new booking gets. A pending one is cancelled unless staff confirm it in the web app before
	// its hold ends, and the customer may be told.
	Status BookingStatus `json:"status"`
	// How long a pending booking is held, in seconds; the hold ends at the start of the appointment at the
	// latest. Absent for other statuses.
	HoldSeconds     int               `json:"hold_seconds,omitzero"`
	Messages        []ReviewedMessage `json:"messages"`                   // Messages that will be queued for the customer.
	NoMessageReason NoMessageReason   `json:"no_message_reason,omitzero"` // Why no message is queued. Absent when there are messages.
	NoticeCodes     []string          `json:"notice_codes"`               // Codes of the rules the booking breaks without being refused.
}

type CreateWriteInputs struct {
	// Ties the booking to the preview. A delegated login or an API key has to
	// send it.
	ExpectedReviewDigest string    `json:"expected_review_digest"`
	AcceptedTerms        SentTerms `json:"accepted_terms"` // The price shown.
}

type AssignedPerformerDetails struct {
	ResourceID string `json:"resource_id"` // Id of the person resource that cannot be named.
	Label      string `json:"label"`       // Name of that person.
}

type RecordPastBookingRequest struct {
	ContactID          string              `json:"contact_id"`                    // CRM contact id of the customer who booked.
	RecipientContactID string              `json:"recipient_contact_id,omitzero"` // CRM contact id of the person served, when it is not the customer.
	Places             []RecordedPlace     `json:"places"`                        // One place: [{"quantity": 1}].
	Destination        RecordedDestination `json:"destination"`                   // The appointment that took place.
	AcceptedTerms      SentTerms           `json:"accepted_terms"`                // The terms that the preview of this recording returned. The write is refused when they have changed.
	Outcome            RecordedOutcome     `json:"outcome"`                       // Whether the customer attended or did not show up.
	Note               string              `json:"note"`                          // Why it is recorded afterwards. Kept on the booking's history.
}

// RecordedPlace is the one place of a recorded appointment.
type RecordedPlace struct {
	Quantity int `json:"quantity"` // Always 1.
}

// RecordedDestination is the on-demand destination of a recorded appointment.
type RecordedDestination struct {
	Kind            OfferingMode           `json:"kind"`                      // Always on_demand.
	OfferingID      string                 `json:"offering_id"`               // Id of the service that was performed.
	StartAt         time.Time              `json:"start_at"`                  // When the appointment started, as an RFC 3339 time with offset.
	DurationMinutes int                    `json:"duration_minutes"`          // How long it took, in minutes. It must have ended by now.
	Choices         []ResourceChoice       `json:"choices,omitzero"`          // Who and what served: one entry for each requirement of the service, except that no entry names staff when is_staff_unknown is true.
	IsStaffUnknown  *bool                  `json:"is_staff_unknown,omitzero"` // True records the appointment without naming staff, because who served is not known. Then choices names no staff.
	AdditionalStaff []AdditionalStaffEntry `json:"additional_staff,omitzero"` // People who served beside the one staff member that the service asks for.
}

type RecordedOutcome string

const (
	RecordedOutcomeAttended RecordedOutcome = "attended"
	RecordedOutcomeNoShow   RecordedOutcome = "no_show"
)

// Values returns the valid RecordedOutcome values.
func (RecordedOutcome) Values() []string {
	return []string{
		string(RecordedOutcomeAttended),
		string(RecordedOutcomeNoShow),
	}
}

// Validate reports whether e is a defined RecordedOutcome value.
func (e RecordedOutcome) Validate() error {
	switch e {
	case RecordedOutcomeAttended, RecordedOutcomeNoShow:
		return nil
	default:
		return errors.New("invalid RecordedOutcome: " + string(e))
	}
}

// String returns e as a plain string.
func (e RecordedOutcome) String() string {
	return string(e)
}

type PreviewRecordBookingInput struct {
	ContactID          string              `json:"contact_id"`                    // CRM contact id of the customer who booked.
	RecipientContactID string              `json:"recipient_contact_id,omitzero"` // CRM contact id of the person served, when it is not the customer.
	Places             []RecordedPlace     `json:"places"`                        // One place: [{"quantity": 1}].
	Destination        RecordedDestination `json:"destination"`                   // The appointment that took place.
}

type RecordedPreview struct {
	Terms       AcceptedTerms            `json:"terms"`             // What the recording would charge.
	Findings    []BookingFinding         `json:"findings,omitzero"` // Scheduling rules this time breaks. Absent when none.
	WriteInputs RecordBookingWriteInputs `json:"write_inputs"`      // Inputs to add to the caller's own to record what was shown.
}

// RecordBookingWriteInputs is what a caller adds to its own inputs to record
// what the preview showed.
type RecordBookingWriteInputs struct {
	AcceptedTerms SentTerms `json:"accepted_terms"` // The terms that the preview of this recording returned. The write is refused when they have changed.
}

type FetchOfferingCategoriesLocalizedInput struct {
	IsActive *bool `json:"-"` // Only categories in use (true) or not in use (false). Both when absent.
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
	SortBy   string   `json:"-"`
	Language Language `json:"-"` // Canonical content language. Overrides Accept-Language for localized fields.
}

type ListOfferingCategoriesOutput struct {
	OfferingCategories ListPageOfferingCategory `json:"offering_categories"` // The categories of this page.
}

// One page of a list, selected by page number or by cursor.
type ListPageOfferingCategory struct {
	Data     []OfferingCategory `json:"data"`      // Items of this page; never null.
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

// A group of services.
type OfferingCategory struct {
	SourceLanguage Language                  `json:"source_language"`          // Language the category texts were written in.
	Localized      OfferingCategoryLocalized `json:"localized"`                // The category name in the language chosen for this request, and which language that is.
	ID             string                    `json:"id"`                       // Id of the category.
	CreateAt       time.Time                 `json:"create_at"`                // When the category was created (UTC).
	UpdateAt       time.Time                 `json:"update_at"`                // When the category was last changed (UTC).
	OrganizationID string                    `json:"organization_id,omitzero"` // Organization that owns the category.
	OutletID       string                    `json:"outlet_id,omitzero"`       // Outlet the category belongs to. Absent for a category that belongs to no outlet.
	Name           string                    `json:"name"`                     // Name of the category.
	Description    string                    `json:"description"`              // Description of the category. Empty when there is none.
	IsActive       bool                      `json:"is_active"`                // Whether the category is in use.
}

type OfferingCategoryLocalized struct {
	// The name in the best available language for the request, or as
	// originally written when there is none, with the language it is in.
	Name *Valuestring `json:"name,omitzero"`
}

type FetchOfferingCategoriesByIDLocalizedInput struct {
	ID       string   `json:"-"` // Id of the category.
	Language Language `json:"-"` // Canonical content language. Overrides Accept-Language for localized fields.
}

type GetOfferingCategoryOutput struct {
	OfferingCategory OfferingCategory `json:"offering_category"` // The category.
}

type FetchOfferingsLocalizedInput struct {
	SearchTerm string `json:"-"` // Free-text search query matched against searchable fields.
	// Comma-separated sort fields, e.g. "name" or "-create_at,name". Each field
	// sorts ascending unless prefixed with "-" for descending.
	SortBy string `json:"-"`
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
	Total              TotalMode     `json:"-"`
	Mode               *OfferingMode `json:"-"` // Only services booked this way: on_demand or scheduled.
	CategoryID         string        `json:"-"` // Only services of this category.
	EligibleResourceID string        `json:"-"` // Only services that this staff member, room or equipment can fill a requirement of.
	IsActive           *bool         `json:"-"` // Only active (true) or inactive (false) services. Both when absent.
	Language           Language      `json:"-"` // Canonical content language. Overrides Accept-Language for localized fields.
}

type ListOfferingsOutput struct {
	Offerings ListPageOffering `json:"offerings"` // The services of this page.
}

// One page of a list, selected by page number or by cursor.
type ListPageOffering struct {
	Data     []Offering `json:"data"`      // Items of this page; never null.
	PageSize int        `json:"page_size"` // Effective page size after defaults and clamping.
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

type Offering struct {
	SourceLanguage Language          `json:"source_language"`      // Language the service texts were written in.
	Localized      OfferingLocalized `json:"localized"`            // The service name in the language chosen for this request, and which language that is.
	ID             string            `json:"id"`                   // Id of the service. Use it as offering_id in availability.
	OutletID       string            `json:"outlet_id,omitzero"`   // Outlet that offers the service. Absent for a service that belongs to no outlet.
	CategoryID     string            `json:"category_id,omitzero"` // Category of the service. Absent when it has none.
	Name           string            `json:"name"`                 // Name of the service.
	IsActive       bool              `json:"is_active"`            // Whether the service is offered now. An inactive service has no free times.
	// How the service is booked. on_demand: the customer picks a free time. scheduled: the customer
	// takes places in a session set in advance.
	Mode     OfferingMode `json:"mode"`
	Duration Duration     `json:"duration"`  // How long one appointment lasts: a fixed length (kind fixed) or a range of lengths (kind range).
	PartyMin int          `json:"party_min"` // Fewest places (people) one search or booking may ask for.
	PartyMax int          `json:"party_max"` // Most places (people) one search or booking may ask for.
	// The service's own price. A staff member, room or equipment may have an own price, charged instead when it is
	// chosen for the requirement; seat types priced per_place keep theirs. People added to a booking change neither price
	// nor length. Read it in requirements.members.price when getting one service, or display_price of an availability
	// time. The binding price is fixed when the booking is made.
	Price Price `json:"price"`
	// The lowest amount a customer may pay for a single appointment (for each place when basis is per_place), counting
	// the own prices of active staff, rooms and equipment; has_varying_prices true means it depends on who or what
	// is chosen. A starting price, not a quote: not every time or length has it, as the cheapest one may be picked only
	// when the others are busy. It is the service's own price when none has an own price, also when nobody is active.
	// Absent for a scheduled or inactive service: show price then.
	DisplayPrice        *Price                       `json:"display_price,omitzero"`
	RequirementsSummary []OfferingRequirementSummary `json:"requirements_summary"` // What one appointment needs, one entry per requirement: staff, rooms or equipment.
}

// The service texts in the language chosen for the request.
type OfferingLocalized struct {
	// The name in the best available language for the request, or as
	// originally written when there is none, with the language it is in.
	Name *Valuestring `json:"name,omitzero"`
}

type FixedDuration struct {
	Kind    DurationKind `json:"kind"`    // fixed: every appointment has the same length.
	Minutes int          `json:"minutes"` // Length of an appointment in minutes.
}

type DurationKind string

type RangeDuration struct {
	Kind        DurationKind `json:"kind"`         // range: the length is chosen within bounds.
	MinMinutes  int          `json:"min_minutes"`  // Shortest length in minutes.
	MaxMinutes  int          `json:"max_minutes"`  // Longest length in minutes.
	StepMinutes int          `json:"step_minutes"` // Step in minutes between allowed lengths, counted from min_minutes.
}

type OfferingRequirementSummary struct {
	// What is needed: person (staff, someone who performs the service), space (a room or place) or
	// equipment.
	Kind       ResourceKind `json:"kind"`
	Quantity   int          `json:"quantity"`     // How many of them one appointment needs.
	AnyOfCount int          `json:"any_of_count"` // How many staff, rooms or equipment are set up to fill this requirement.
}

type FetchOfferingsByIDLocalizedInput struct {
	ID       string   `json:"-"` // Id of the service.
	Language Language `json:"-"` // Canonical content language. Overrides Accept-Language for localized fields.
}

type GetOfferingOutput struct {
	Offering OfferingDetail `json:"offering"` // The service.
}

type OfferingDetail struct {
	Phases []CatalogPhase `json:"phases"` // Consecutive parts of one appointment, in order. Empty when the service is not split into parts.
	// Seat types of the service, each with its own price and number of places. Absent when the service
	// has none.
	PlaceClasses   []PlaceTemplateView `json:"place_classes,omitzero"`
	SourceLanguage Language            `json:"source_language"`      // Language the service texts were written in.
	Localized      OfferingLocalized   `json:"localized"`            // The service name in the language chosen for this request, and which language that is.
	ID             string              `json:"id"`                   // Id of the service. Use it as offering_id in availability.
	OutletID       string              `json:"outlet_id,omitzero"`   // Outlet that offers the service. Absent for a service that belongs to no outlet.
	CategoryID     string              `json:"category_id,omitzero"` // Category of the service. Absent when it has none.
	Name           string              `json:"name"`                 // Name of the service.
	IsActive       bool                `json:"is_active"`            // Whether the service is offered now. An inactive service has no free times.
	// How the service is booked. on_demand: the customer picks a free time. scheduled: the customer
	// takes places in a session set in advance.
	Mode     OfferingMode `json:"mode"`
	Duration Duration     `json:"duration"`  // How long one appointment lasts: a fixed length (kind fixed) or a range of lengths (kind range).
	PartyMin int          `json:"party_min"` // Fewest places (people) one search or booking may ask for.
	PartyMax int          `json:"party_max"` // Most places (people) one search or booking may ask for.
	// The service's own price. A staff member, room or equipment may have an own price, charged instead when it is
	// chosen for the requirement; seat types priced per_place keep theirs. People added to a booking change neither price
	// nor length. Read it in requirements.members.price when getting one service, or display_price of an availability
	// time. The binding price is fixed when the booking is made.
	Price Price `json:"price"`
	// The lowest amount a customer may pay for a single appointment (for each place when basis is per_place), counting
	// the own prices of active staff, rooms and equipment; has_varying_prices true means it depends on who or what
	// is chosen. A starting price, not a quote: not every time or length has it, as the cheapest one may be picked only
	// when the others are busy. It is the service's own price when none has an own price, also when nobody is active.
	// Absent for a scheduled or inactive service: show price then.
	DisplayPrice *Price                `json:"display_price,omitzero"`
	Requirements []OfferingRequirement `json:"requirements"` // What one appointment needs and who or what can fill each need.
}

// One part of an appointment. Its position in the list, from 0, is what
// phase_positions refers to.
type CatalogPhase struct {
	DurationMinutes int `json:"duration_minutes"` // Length of this part in minutes.
}

// A seat type of a service.
type PlaceTemplateView struct {
	ID             string              `json:"id"`              // Id of the seat type.
	Label          string              `json:"label"`           // Name of the seat type.
	Price          string              `json:"price"`           // Price of one place of this type, as a decimal amount in the currency of the service.
	SourceLanguage Language            `json:"source_language"` // Language the label was written in.
	Localized      PlaceClassLocalized `json:"localized"`       // The label in the language chosen for this request, and which language that is.
}

type OfferingRequirement struct {
	Quantity int `json:"quantity"` // How many of the members one appointment needs.
	// exclusive: the appointment takes each chosen one for itself. shareable: it may run at the same
	// time as other shareable appointments of the same one.
	Engagement Engagement `json:"engagement"`
	// Which entries of phases this requirement is busy in, counted from 0. Empty means the whole
	// appointment.
	PhasePositions []int  `json:"phase_positions"`
	ID             string `json:"id"` // Id of the requirement. Use it in availability choices.
	// What is needed: person (staff, someone who performs the service), space (a room or place) or
	// equipment.
	Kind    ResourceKind     `json:"kind"`
	Members []OfferingMember `json:"members"` // The staff, rooms or equipment that can fill this requirement.
}

// Whether what a requirement takes may serve other appointments at the same
// time: exclusive or shareable.
type Engagement string

const (
	EngagementExclusive Engagement = "exclusive"
	EngagementShareable Engagement = "shareable"
)

// Values returns the valid Engagement values.
func (Engagement) Values() []string {
	return []string{
		string(EngagementExclusive),
		string(EngagementShareable),
	}
}

// String returns e as a plain string.
func (e Engagement) String() string {
	return string(e)
}

type OfferingMember struct {
	ResourceID string `json:"resource_id"` // Id of the staff member, room or equipment (see resources).
	// Length of the appointment in minutes when this one is chosen for the requirement. Absent when the service
	// duration applies. People added to a booking do not change it.
	DurationMinutes *int `json:"duration_minutes,omitzero"`
	// Own price when this one is chosen for the requirement, as a decimal amount in the currency of the service.
	// Absent when the service price applies. People added to a booking do not change it.
	Price *string `json:"price,omitzero"`
}

type FetchResourcesLocalizedInput struct {
	// Text to find in the resource label, in any letter case. The account name of a staff member is
	// not searched.
	Search string `json:"-"`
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
	Total    TotalMode     `json:"-"`
	Kind     *ResourceKind `json:"-"` // Only this kind: person (staff), space or equipment.
	IsActive *bool         `json:"-"` // Only active (true) or inactive (false) resources. Both when absent.
	Language Language      `json:"-"` // Canonical content language. Overrides Accept-Language for localized fields.
}

type ListResourcesOutput struct {
	Resources ListPageResourceListItem `json:"resources"` // The resources of this page.
}

// One page of a list, selected by page number or by cursor.
type ListPageResourceListItem struct {
	Data     []ResourceListItem `json:"data"`      // Items of this page; never null.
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

type ResourceListItem struct {
	SourceLanguage   Language          `json:"source_language"`            // Language the label was written in.
	Localized        ResourceLocalized `json:"localized"`                  // The label in the language chosen for this request, and which language that is.
	ID               string            `json:"id"`                         // Id of the resource.
	OutletID         string            `json:"outlet_id,omitzero"`         // Outlet the resource belongs to. Absent for a resource that belongs to no outlet.
	Kind             ResourceKind      `json:"kind"`                       // person (staff, someone who performs services), space (a room or place) or equipment.
	Label            string            `json:"label"`                      // Display name of the resource.
	IsActive         bool              `json:"is_active"`                  // Whether the resource is in use. An inactive one is not offered for new appointments.
	ConcurrentLimit  *int              `json:"concurrent_limit,omitzero"`  // Most shareable appointments it takes at the same time. Absent when no limit is set.
	PhysicalCapacity *int              `json:"physical_capacity,omitzero"` // Most places (people) a room holds. Absent for staff and equipment, and when not set.
}

type FetchResourcesByIDLocalizedInput struct {
	ID       string   `json:"-"` // Id of the resource.
	Language Language `json:"-"` // Canonical content language. Overrides Accept-Language for localized fields.
}

type GetResourceOutput struct {
	Resource Resource `json:"resource"` // The resource.
}

type Resource struct {
	SourceLanguage   Language          `json:"source_language"`            // Language the label was written in.
	Localized        ResourceLocalized `json:"localized"`                  // The label in the language chosen for this request, and which language that is.
	ID               string            `json:"id"`                         // Id of the resource.
	OutletID         string            `json:"outlet_id,omitzero"`         // Outlet the resource belongs to. Absent for a resource that belongs to no outlet.
	Kind             ResourceKind      `json:"kind"`                       // person (staff, someone who performs services), space (a room or place) or equipment.
	Label            string            `json:"label"`                      // Display name of the resource.
	IsActive         bool              `json:"is_active"`                  // Whether the resource is in use. An inactive one is not offered for new appointments.
	ConcurrentLimit  *int              `json:"concurrent_limit,omitzero"`  // Most shareable appointments it takes at the same time. Absent when no limit is set.
	PhysicalCapacity *int              `json:"physical_capacity,omitzero"` // Most places (people) a room holds. Absent for staff and equipment, and when not set.
}

type GetEffectiveAppointmentSettingInput struct {
	// Service whose rules to read. Without it: the rules of the outlet of the request, or of the
	// organization when there is none. An API key limited to certain outlets must then name the
	// outlet, with the X-GD-Outlet-ID header or the outlet_id query parameter.
	OfferingID string `json:"-"`
	// Outlet of the request. The X-GD-Outlet-ID header does the same. With offering_id it must be
	// the outlet of that service.
	OutletID string `json:"-"`
}

type GetEffectiveAppointmentSettingOutput struct {
	AppointmentSetting EffectiveAppointmentSetting `json:"appointment_setting"` // The rules in effect.
}

type EffectiveAppointmentSetting struct {
	Zone string `json:"zone"` // IANA time zone the rules are applied in.
	// What happens when a staff member would have two appointments at once. block: refused. confirm:
	// only staff may accept it, in the web app. notify: accepted with a warning. allow: not checked.
	PersonOverlapEnforcement PolicyEnforcement `json:"person_overlap_enforcement"`
	// What happens for a time outside opening hours. block: refused. confirm: only staff may accept
	// it, in the web app.
	OutsideHoursEnforcement PolicyEnforcement `json:"outside_hours_enforcement"`
	// What happens for a time on a closure such as a holiday. block: refused. confirm: only staff may
	// accept it, in the web app.
	ClosedExceptionEnforcement PolicyEnforcement `json:"closed_exception_enforcement"`
	// What happens for a start time that is not on the grid of grid_minutes. block: refused. confirm:
	// only staff may accept it, in the web app. allow: not checked.
	OffGridEnforcement PolicyEnforcement `json:"off_grid_enforcement"`
	// What happens with less notice than lead_minutes. block: refused. confirm: only staff may accept
	// it, in the web app. notify: staff get a warning, anyone else is treated as with confirm. allow:
	// not checked.
	LeadEnforcement PolicyEnforcement `json:"lead_enforcement"`
	// What happens for a time further ahead than horizon_days. block: refused. confirm: only staff may
	// accept it, in the web app. allow: not checked.
	HorizonEnforcement PolicyEnforcement `json:"horizon_enforcement"`
	// What happens when a booking is cancelled or changed after its cancellation deadline. block:
	// refused. confirm: only staff may accept it, in the web app.
	CancelCutoffEnforcement PolicyEnforcement `json:"cancel_cutoff_enforcement"`
	// What happens when a customer would have two appointments at once. block: refused. confirm: only
	// staff may accept it, in the web app. notify: accepted with a warning. allow: not checked.
	CustomerOverlapEnforcement PolicyEnforcement `json:"customer_overlap_enforcement"`
	GridMinutes                int               `json:"grid_minutes"`                // Start times fall on multiples of this many minutes, counted from midnight in the zone.
	LeadMinutes                int               `json:"lead_minutes"`                // Shortest notice before the start, in minutes.
	HorizonDays                int               `json:"horizon_days"`                // How many days ahead of today can be booked.
	SetupBufferMinutes         int               `json:"setup_buffer_minutes"`        // Minutes kept free before each appointment for preparation.
	CleanupBufferMinutes       int               `json:"cleanup_buffer_minutes"`      // Minutes kept free after each appointment for cleanup.
	CheckInBeforeMinutes       int               `json:"check_in_before_minutes"`     // Check-in opens this many minutes before the start.
	CheckInAfterMinutes        int               `json:"check_in_after_minutes"`      // Check-in closes this many minutes after the end.
	NoShowAfterMinutes         int               `json:"no_show_after_minutes"`       // A booking can be marked as a no-show from this many minutes after the start.
	NoShowCloseAfterMinutes    int               `json:"no_show_close_after_minutes"` // Marking a no-show closes this many minutes after the end.
	CancellationCutoffMinutes  int               `json:"cancellation_cutoff_minutes"` // The cancellation deadline of a booking, in minutes before the start. 0 means up to the start.
	LateEnrollmentMaxMissed    int               `json:"late_enrollment_max_missed"`  // Most sessions of a series that may already be missed when a customer joins it late.
	MakeupWindowDays           int               `json:"makeup_window_days"`          // Days after a missed session within which a make-up session can be booked. 0 means no make-ups.
	IsMakeupFree               bool              `json:"is_makeup_free"`              // Whether a make-up booking costs nothing.
	IsMakeupSameSeriesOnly     bool              `json:"is_makeup_same_series_only"`  // Whether a make-up must be in the same series as the missed session.
	// How long, in seconds, an unconfirmed booking holds its place before it lapses; it lapses at the
	// start at the latest.
	PendingBookingTTLSeconds int `json:"pending_booking_ttl_seconds"`
	WaitlistLimit            int `json:"waitlist_limit"`             // Most bookings on the waiting list of one session. 0 means no waiting list.
	WaitlistOfferTTLSeconds  int `json:"waitlist_offer_ttl_seconds"` // How long, in seconds, a waiting customer has to accept a place offered.
	// For bookings customers make themselves, for example in chat. auto_confirm: confirmed at once.
	// staff_review: staff confirm them.
	CustomerConfirmationPolicy CustomerConfirmationPolicy `json:"customer_confirmation_policy"`
	// Whether booking status messages to customers are really sent: a messaging channel is set and
	// they are switched on.
	IsStatusMessagingActive bool `json:"is_status_messaging_active"`
}

// What a rule does when a booking breaks it: block, confirm, notify or allow.
type PolicyEnforcement string

const (
	PolicyEnforcementBlock   PolicyEnforcement = "block"
	PolicyEnforcementConfirm PolicyEnforcement = "confirm"
	PolicyEnforcementNotify  PolicyEnforcement = "notify"
	PolicyEnforcementAllow   PolicyEnforcement = "allow"
)

// Values returns the valid PolicyEnforcement values.
func (PolicyEnforcement) Values() []string {
	return []string{
		string(PolicyEnforcementBlock),
		string(PolicyEnforcementConfirm),
		string(PolicyEnforcementNotify),
		string(PolicyEnforcementAllow),
	}
}

// What happens to a booking customers make themselves: auto_confirm (confirmed at
// once) or staff_review (staff confirm it).
type CustomerConfirmationPolicy string

const (
	CustomerConfirmationPolicyStaffReview CustomerConfirmationPolicy = "staff_review"
	CustomerConfirmationPolicyAutoConfirm CustomerConfirmationPolicy = "auto_confirm"
)

// Values returns the valid CustomerConfirmationPolicy values.
func (CustomerConfirmationPolicy) Values() []string {
	return []string{
		string(CustomerConfirmationPolicyStaffReview),
		string(CustomerConfirmationPolicyAutoConfirm),
	}
}

// String returns e as a plain string.
func (e CustomerConfirmationPolicy) String() string {
	return string(e)
}

// BookingDestination is the "kind"-discriminated union (on_demand|scheduled). Set exactly one member.
type BookingDestination struct {
	OnDemand  *PrivateBookingDestination   // "on_demand"
	Scheduled *ScheduledBookingDestination // "scheduled"
}

// MarshalJSON encodes the set member with its "kind" pinned.
func (u BookingDestination) MarshalJSON() ([]byte, error) {
	set := 0
	if u.OnDemand != nil {
		set++
	}
	if u.Scheduled != nil {
		set++
	}
	if set != 1 {
		return nil, errors.New("BookingDestination: set exactly one member")
	}
	if u.OnDemand != nil {
		m := *u.OnDemand
		m.Kind = "on_demand"
		return json.Marshal(m)
	}
	m := *u.Scheduled
	m.Kind = "scheduled"
	return json.Marshal(m)
}

// UnmarshalJSON decodes the member selected by "kind".
func (u *BookingDestination) UnmarshalJSON(data []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return errors.New("BookingDestination: want a JSON object")
	}
	var kind string
	if err := json.Unmarshal(object["kind"], &kind); err != nil {
		return errors.New("BookingDestination: kind must be a string")
	}
	*u = BookingDestination{}
	switch kind {
	case "on_demand":
		if v, ok := object["offering_id"]; !ok || string(v) == "null" {
			return errors.New("BookingDestination: on_demand: offering_id is required")
		}
		if v, ok := object["start_at"]; !ok || string(v) == "null" {
			return errors.New("BookingDestination: on_demand: start_at is required")
		}
		if v, ok := object["duration_minutes"]; !ok || string(v) == "null" {
			return errors.New("BookingDestination: on_demand: duration_minutes is required")
		}
		u.OnDemand = new(PrivateBookingDestination)
		if err := json.Unmarshal(data, u.OnDemand); err != nil {
			return fmt.Errorf("BookingDestination: on_demand: %w", err)
		}
	case "scheduled":
		if v, ok := object["occurrence_id"]; !ok || string(v) == "null" {
			return errors.New("BookingDestination: scheduled: occurrence_id is required")
		}
		u.Scheduled = new(ScheduledBookingDestination)
		if err := json.Unmarshal(data, u.Scheduled); err != nil {
			return fmt.Errorf("BookingDestination: scheduled: %w", err)
		}
	default:
		return fmt.Errorf("BookingDestination: unknown kind %q", kind)
	}
	return nil
}

// Duration is the "kind"-discriminated union (fixed|range). Set exactly one member.
type Duration struct {
	Fixed *FixedDuration // "fixed"
	Range *RangeDuration // "range"
}

// MarshalJSON encodes the set member with its "kind" pinned.
func (u Duration) MarshalJSON() ([]byte, error) {
	set := 0
	if u.Fixed != nil {
		set++
	}
	if u.Range != nil {
		set++
	}
	if set != 1 {
		return nil, errors.New("Duration: set exactly one member")
	}
	if u.Fixed != nil {
		m := *u.Fixed
		m.Kind = "fixed"
		return json.Marshal(m)
	}
	m := *u.Range
	m.Kind = "range"
	return json.Marshal(m)
}

// UnmarshalJSON decodes the member selected by "kind".
func (u *Duration) UnmarshalJSON(data []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return errors.New("Duration: want a JSON object")
	}
	var kind string
	if err := json.Unmarshal(object["kind"], &kind); err != nil {
		return errors.New("Duration: kind must be a string")
	}
	*u = Duration{}
	switch kind {
	case "fixed":
		if v, ok := object["minutes"]; !ok || string(v) == "null" {
			return errors.New("Duration: fixed: minutes is required")
		}
		u.Fixed = new(FixedDuration)
		if err := json.Unmarshal(data, u.Fixed); err != nil {
			return fmt.Errorf("Duration: fixed: %w", err)
		}
	case "range":
		if v, ok := object["min_minutes"]; !ok || string(v) == "null" {
			return errors.New("Duration: range: min_minutes is required")
		}
		if v, ok := object["max_minutes"]; !ok || string(v) == "null" {
			return errors.New("Duration: range: max_minutes is required")
		}
		if v, ok := object["step_minutes"]; !ok || string(v) == "null" {
			return errors.New("Duration: range: step_minutes is required")
		}
		u.Range = new(RangeDuration)
		if err := json.Unmarshal(data, u.Range); err != nil {
			return fmt.Errorf("Duration: range: %w", err)
		}
	default:
		return fmt.Errorf("Duration: unknown kind %q", kind)
	}
	return nil
}
