// Code generated automatically. DO NOT EDIT.
// Contract: appointment v1, bundle digest sha256:7e9c7adf5e68a1e23db9340bfe4ae328cf2ef3e8869eaa7a3b22d8e41d829c15.
package appointmentv1

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
)

// CLIArgument describes a positional path value or a query flag. WireName
// locates its schema in the public contract.
type CLIArgument struct {
	Name     string
	WireName string
	In       string
	Required bool
}

// CLIBinding binds an ordinary command to the published Go client. The CLI can
// override presentation by PublicID and work with the concrete input returned
// by Bind, which also accepts the JSON document supplied through --input.
// Invoke returns the original success bytes, or a nil slice for no content.
// Errors retain the generated client's types. A keyed invocation requires the
// caller's persisted key.
type CLIBinding struct {
	PublicID    string
	Command     string
	Summary     string
	Arguments   []CLIArgument
	HasBody     bool
	Keyed       bool
	Idempotency string
	Bind        func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error)
	Invoke      func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error)

	// FilterFields maps wire field names to explicit allowed operators in declaration order.
	// It is nil when the operation has no explicit allowlist.
	// A missing field has no explicit operator restriction.
	FilterFields map[string][]string

	// Batch is set on an atomic batch write; nil otherwise.
	Batch *CLIBatch
}

// CLIBatch describes an atomic batch write (body {"items":[...]}): the CLI
// chunks its input by MaxItems, binds and invokes each chunk as its own
// request (key "<key>.<n>"), and maps item problems back to global indices.
// ItemErrors are the codes a BATCH_REJECTED lists by item index.
type CLIBatch struct {
	Verb       string
	MaxItems   int
	ItemErrors []string
}

// CLIBindings returns a fresh descriptor for each published operation.
func CLIBindings() []CLIBinding {
	return []CLIBinding{
		{
			PublicID:    "appointment.availability.get",
			Command:     "appointment availability get",
			Summary:     "Search Availability",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "attendee-id", WireName: "attendee_id", In: "query", Required: false},
				{Name: "offering-id", WireName: "offering_id", In: "query", Required: true},
				{Name: "from-date", WireName: "from_date", In: "query", Required: true},
				{Name: "until-date", WireName: "until_date", In: "query", Required: true},
				{Name: "duration-minutes", WireName: "duration_minutes", In: "query", Required: true},
				{Name: "place-count", WireName: "place_count", In: "query", Required: true},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "choices", WireName: "choices", In: "query", Required: false},
				{Name: "additional-staff", WireName: "additional_staff", In: "query", Required: false},
				{Name: "language", WireName: "language", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchAvailabilityLocalizedInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("appointment.availability.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"attendee-id":      {value: &input.AttendeeID, required: false},
					"offering-id":      {value: &input.OfferingID, required: true},
					"from-date":        {value: &input.FromDate, required: true},
					"until-date":       {value: &input.UntilDate, required: true},
					"duration-minutes": {value: &input.DurationMinutes, required: true},
					"place-count":      {value: &input.PlaceCount, required: true},
					"limit":            {value: &input.Limit, required: false},
					"choices":          {value: &input.Choices, required: false},
					"additional-staff": {value: &input.AdditionalStaff, required: false},
					"language":         {value: &input.Language, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchAvailabilityLocalizedInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.availability.get: expected *FetchAvailabilityLocalizedInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.availability.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output SearchAvailabilityOutput
				err := client.callSearchAvailability(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.bookings.cancel",
			Command:     "appointment bookings cancel",
			Summary:     "Cancel Booking",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CancelBookingRequest)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CancelBookingRequest)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.bookings.cancel: expected *CancelBookingRequest input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("appointment.bookings.cancel: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output InventoryReceipt
				err := client.callCancelBooking(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.bookings.create",
			Command:     "appointment bookings create",
			Summary:     "Create Booking",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(CreateBookingRequest)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*CreateBookingRequest)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.bookings.create: expected *CreateBookingRequest input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("appointment.bookings.create: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output CreateBookingResult
				err := client.callCreateBooking(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.bookings.get",
			Command:     "appointment bookings get",
			Summary:     "Get Booking",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "with-allocations", WireName: "with_allocations", In: "query", Required: false},
				{Name: "language", WireName: "language", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchBookingsByIDLocalizedInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("appointment.bookings.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":               {value: &input.ID, required: true},
					"with-allocations": {value: &input.WithAllocations, required: false},
					"language":         {value: &input.Language, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchBookingsByIDLocalizedInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.bookings.get: expected *FetchBookingsByIDLocalizedInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.bookings.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetBookingOutput
				err := client.callGetBooking(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.bookings.list",
			Command:     "appointment bookings list",
			Summary:     "List Bookings",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "with-allocations", WireName: "with_allocations", In: "query", Required: false},
				{Name: "start-at", WireName: "start_at", In: "query", Required: false},
				{Name: "end-at", WireName: "end_at", In: "query", Required: false},
				{Name: "resource-id", WireName: "resource_id", In: "query", Required: false},
				{Name: "offering-id", WireName: "offering_id", In: "query", Required: false},
				{Name: "party-contact-id", WireName: "party_contact_id", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "contact-id", WireName: "contact_id", In: "query", Required: false},
				{Name: "occurrence-id", WireName: "occurrence_id", In: "query", Required: false},
				{Name: "series-id", WireName: "series_id", In: "query", Required: false},
				{Name: "status", WireName: "status", In: "query", Required: false},
				{Name: "language", WireName: "language", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchBookingsLocalizedInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("appointment.bookings.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"with-allocations": {value: &input.WithAllocations, required: false},
					"start-at":         {value: &input.StartAt, required: false},
					"end-at":           {value: &input.EndAt, required: false},
					"resource-id":      {value: &input.ResourceID, required: false},
					"offering-id":      {value: &input.OfferingID, required: false},
					"party-contact-id": {value: &input.PartyContactID, required: false},
					"sort":             {value: &input.SortBy, required: false},
					"page":             {value: &input.Page, required: false},
					"limit":            {value: &input.PageSize, required: false},
					"after":            {value: &input.After, required: false},
					"before":           {value: &input.Before, required: false},
					"total":            {value: &input.Total, required: false},
					"contact-id":       {value: &input.ContactID, required: false},
					"occurrence-id":    {value: &input.OccurrenceID, required: false},
					"series-id":        {value: &input.SeriesID, required: false},
					"status":           {value: &input.Status, required: false},
					"language":         {value: &input.Language, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchBookingsLocalizedInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.bookings.list: expected *FetchBookingsLocalizedInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.bookings.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListBookingsOutput
				err := client.callListBookings(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.bookings.preview_cancel",
			Command:     "appointment bookings preview-cancel",
			Summary:     "Preview Cancel Booking",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PreviewCancelBookingInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PreviewCancelBookingInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.bookings.preview_cancel: expected *PreviewCancelBookingInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.bookings.preview_cancel: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output CancelBookingPreview
				err := client.callPreviewCancelBooking(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.bookings.preview_create",
			Command:     "appointment bookings preview-create",
			Summary:     "Preview Booking",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "safe",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PreviewBookingInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PreviewBookingInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.bookings.preview_create: expected *PreviewBookingInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.bookings.preview_create: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output CreateBookingPreview
				err := client.callPreviewBooking(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.bookings.preview_record",
			Command:     "appointment bookings preview-record",
			Summary:     "Preview Record Past Booking",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "safe",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PreviewRecordBookingInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PreviewRecordBookingInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.bookings.preview_record: expected *PreviewRecordBookingInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.bookings.preview_record: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output RecordedPreview
				err := client.callPreviewRecordPastBooking(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.bookings.preview_reschedule",
			Command:     "appointment bookings preview-reschedule",
			Summary:     "Preview Reschedule Booking",
			HasBody:     true,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(PreviewRescheduleBookingInput)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*PreviewRescheduleBookingInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.bookings.preview_reschedule: expected *PreviewRescheduleBookingInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.bookings.preview_reschedule: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output MoveBookingPreview
				err := client.callPreviewRescheduleBooking(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.bookings.record",
			Command:     "appointment bookings record",
			Summary:     "Record Past Booking",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(RecordPastBookingRequest)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, nil); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*RecordPastBookingRequest)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.bookings.record: expected *RecordPastBookingRequest input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("appointment.bookings.record: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output RecordPastBookingResult
				err := client.callRecordPastBooking(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.bookings.reschedule",
			Command:     "appointment bookings reschedule",
			Summary:     "Reschedule Booking",
			HasBody:     true,
			Keyed:       true,
			Idempotency: "keyed",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(RescheduleBookingRequest)
				if err := bindCLIBody(body, &input); err != nil {
					return nil, err
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id": {value: &input.ID, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*RescheduleBookingRequest)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.bookings.reschedule: expected *RescheduleBookingRequest input, got %T", input)
				}
				if !validCLIKey(key) {
					return nil, fmt.Errorf("appointment.bookings.reschedule: idempotency key must contain 1–128 visible ASCII characters")
				}
				opts = append(append([]RequestOption(nil), opts...), WithIdempotencyKey(key))
				var raw jsontext.Value
				var output RescheduleBookingResult
				err := client.callRescheduleBooking(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.effective_weeks.get",
			Command:     "appointment effective-weeks get",
			Summary:     "Get Effective Week",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "resource-id", WireName: "resource_id", In: "query", Required: false},
				{Name: "outlet-id", WireName: "outlet_id", In: "query", Required: false},
				{Name: "from-date", WireName: "from_date", In: "query", Required: true},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(EffectiveWeekInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("appointment.effective_weeks.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"resource-id": {value: &input.ResourceIDs, required: false},
					"outlet-id":   {value: &input.OutletID, required: false},
					"from-date":   {value: &input.FromDate, required: true},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*EffectiveWeekInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.effective_weeks.get: expected *EffectiveWeekInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.effective_weeks.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output EffectiveWeekOutput
				err := client.callGetEffectiveWeek(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.offering_categories.get",
			Command:     "appointment offering-categories get",
			Summary:     "Get Offering Category",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "language", WireName: "language", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchOfferingCategoriesByIDLocalizedInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("appointment.offering_categories.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":       {value: &input.ID, required: true},
					"language": {value: &input.Language, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchOfferingCategoriesByIDLocalizedInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.offering_categories.get: expected *FetchOfferingCategoriesByIDLocalizedInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.offering_categories.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetOfferingCategoryOutput
				err := client.callGetOfferingCategory(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.offering_categories.list",
			Command:     "appointment offering-categories list",
			Summary:     "List Offering Categories",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "is-active", WireName: "is_active", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "q", WireName: "q", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "language", WireName: "language", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchOfferingCategoriesLocalizedInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("appointment.offering_categories.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"is-active": {value: &input.IsActive, required: false},
					"page":      {value: &input.Page, required: false},
					"limit":     {value: &input.PageSize, required: false},
					"after":     {value: &input.After, required: false},
					"before":    {value: &input.Before, required: false},
					"total":     {value: &input.Total, required: false},
					"q":         {value: &input.SearchTerm, required: false},
					"sort":      {value: &input.SortBy, required: false},
					"language":  {value: &input.Language, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchOfferingCategoriesLocalizedInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.offering_categories.list: expected *FetchOfferingCategoriesLocalizedInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.offering_categories.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListOfferingCategoriesOutput
				err := client.callListOfferingCategories(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.offerings.get",
			Command:     "appointment offerings get",
			Summary:     "Get Offering",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "language", WireName: "language", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchOfferingsByIDLocalizedInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("appointment.offerings.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":       {value: &input.ID, required: true},
					"language": {value: &input.Language, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchOfferingsByIDLocalizedInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.offerings.get: expected *FetchOfferingsByIDLocalizedInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.offerings.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetOfferingOutput
				err := client.callGetOffering(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.offerings.list",
			Command:     "appointment offerings list",
			Summary:     "List Offerings",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "q", WireName: "q", In: "query", Required: false},
				{Name: "sort", WireName: "sort", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "mode", WireName: "mode", In: "query", Required: false},
				{Name: "category-id", WireName: "category_id", In: "query", Required: false},
				{Name: "eligible-resource-id", WireName: "eligible_resource_id", In: "query", Required: false},
				{Name: "is-active", WireName: "is_active", In: "query", Required: false},
				{Name: "language", WireName: "language", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchOfferingsLocalizedInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("appointment.offerings.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"q":                    {value: &input.SearchTerm, required: false},
					"sort":                 {value: &input.SortBy, required: false},
					"page":                 {value: &input.Page, required: false},
					"limit":                {value: &input.PageSize, required: false},
					"after":                {value: &input.After, required: false},
					"before":               {value: &input.Before, required: false},
					"total":                {value: &input.Total, required: false},
					"mode":                 {value: &input.Mode, required: false},
					"category-id":          {value: &input.CategoryID, required: false},
					"eligible-resource-id": {value: &input.EligibleResourceID, required: false},
					"is-active":            {value: &input.IsActive, required: false},
					"language":             {value: &input.Language, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchOfferingsLocalizedInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.offerings.list: expected *FetchOfferingsLocalizedInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.offerings.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListOfferingsOutput
				err := client.callListOfferings(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.resources.get",
			Command:     "appointment resources get",
			Summary:     "Get Resource",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "id", WireName: "id", In: "path", Required: true},
				{Name: "language", WireName: "language", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchResourcesByIDLocalizedInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("appointment.resources.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"id":       {value: &input.ID, required: true},
					"language": {value: &input.Language, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchResourcesByIDLocalizedInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.resources.get: expected *FetchResourcesByIDLocalizedInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.resources.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetResourceOutput
				err := client.callGetResource(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.resources.list",
			Command:     "appointment resources list",
			Summary:     "List Resources",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "search", WireName: "search", In: "query", Required: false},
				{Name: "page", WireName: "page", In: "query", Required: false},
				{Name: "limit", WireName: "limit", In: "query", Required: false},
				{Name: "after", WireName: "after", In: "query", Required: false},
				{Name: "before", WireName: "before", In: "query", Required: false},
				{Name: "total", WireName: "total", In: "query", Required: false},
				{Name: "kind", WireName: "kind", In: "query", Required: false},
				{Name: "is-active", WireName: "is_active", In: "query", Required: false},
				{Name: "language", WireName: "language", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(FetchResourcesLocalizedInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("appointment.resources.list: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"search":    {value: &input.Search, required: false},
					"page":      {value: &input.Page, required: false},
					"limit":     {value: &input.PageSize, required: false},
					"after":     {value: &input.After, required: false},
					"before":    {value: &input.Before, required: false},
					"total":     {value: &input.Total, required: false},
					"kind":      {value: &input.Kind, required: false},
					"is-active": {value: &input.IsActive, required: false},
					"language":  {value: &input.Language, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*FetchResourcesLocalizedInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.resources.list: expected *FetchResourcesLocalizedInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.resources.list: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output ListResourcesOutput
				err := client.callListResources(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
		{
			PublicID:    "appointment.settings.get",
			Command:     "appointment settings get",
			Summary:     "Get Effective Setting",
			HasBody:     false,
			Keyed:       false,
			Idempotency: "safe",
			Arguments: []CLIArgument{
				{Name: "offering-id", WireName: "offering_id", In: "query", Required: false},
				{Name: "outlet-id", WireName: "outlet_id", In: "query", Required: false},
			},
			Bind: func(arguments map[string]jsontext.Value, body jsontext.Value) (any, error) {
				input := new(GetEffectiveAppointmentSettingInput)
				if len(body) != 0 {
					return nil, fmt.Errorf("appointment.settings.get: unexpected JSON body")
				}
				if err := bindCLIArguments(arguments, map[string]cliArgumentTarget{
					"offering-id": {value: &input.OfferingID, required: false},
					"outlet-id":   {value: &input.OutletID, required: false},
				}); err != nil {
					return nil, err
				}
				return input, nil
			},
			Invoke: func(ctx context.Context, client *Client, input any, key string, opts ...RequestOption) (jsontext.Value, error) {
				request, ok := input.(*GetEffectiveAppointmentSettingInput)
				if !ok || request == nil {
					return nil, fmt.Errorf("appointment.settings.get: expected *GetEffectiveAppointmentSettingInput input, got %T", input)
				}
				if key != "" {
					return nil, fmt.Errorf("appointment.settings.get: unexpected idempotency key")
				}
				var raw jsontext.Value
				var output GetEffectiveAppointmentSettingOutput
				err := client.callGetEffectiveSetting(ctx, request, &output, &raw, opts)
				return raw, err
			},
		},
	}
}

type cliArgumentTarget struct {
	value    any
	required bool
}

func bindCLIArguments(arguments map[string]jsontext.Value, targets map[string]cliArgumentTarget) error {
	for name, raw := range arguments {
		target, ok := targets[name]
		if !ok {
			return fmt.Errorf("unknown argument %q", name)
		}
		if target.required && bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return fmt.Errorf("argument %q cannot be null", name)
		}
		if err := jsonv2.Unmarshal(raw, target.value, jsonv2.RejectUnknownMembers(true)); err != nil {
			return fmt.Errorf("argument %q: %w", name, err)
		}
	}
	for name, target := range targets {
		if _, ok := arguments[name]; target.required && !ok {
			return fmt.Errorf("argument %q is required", name)
		}
	}
	return nil
}

func bindCLIBody[T any](body jsontext.Value, input **T) error {
	if err := jsonv2.Unmarshal(body, input, jsonv2.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("JSON body: %w", err)
	}
	if *input == nil {
		return fmt.Errorf("JSON body cannot be null")
	}
	return nil
}

func validCLIKey(key string) bool {
	if len(key) < 1 || len(key) > 128 {
		return false
	}
	for i := range len(key) {
		if key[i] < '!' || key[i] > '~' {
			return false
		}
	}
	return true
}
