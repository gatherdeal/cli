// Code generated automatically. DO NOT EDIT.
// Contract: appointment v1, bundle digest sha256:7e9c7adf5e68a1e23db9340bfe4ae328cf2ef3e8869eaa7a3b22d8e41d829c15.
package appointmentv1

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// ListBookings calls GET /v1/bookings (appointment.bookings.list).
//
// ListBookings lists bookings. sort takes one of start_at, -start_at,
// create_at, -create_at, pending_expires_at or -pending_expires_at; the last
// two list only pending bookings and need numbered pages. The customer's name
// is given also to a caller that may not read customer records; phone numbers
// and e-mail addresses are never included.
func (c *Client) ListBookings(ctx context.Context, input *FetchBookingsLocalizedInput, opts ...RequestOption) (*ListBookingsOutput, error) {
	var out ListBookingsOutput
	if err := c.callListBookings(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListBookings(ctx context.Context, input *FetchBookingsLocalizedInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/bookings"
	q := url.Values{}
	if input != nil {
		if input.WithAllocations {
			q.Set("with_allocations", "true")
		}
		if input.StartAt != nil && !input.StartAt.IsZero() {
			q.Set("start_at", input.StartAt.Format(time.RFC3339Nano))
		}
		if input.EndAt != nil && !input.EndAt.IsZero() {
			q.Set("end_at", input.EndAt.Format(time.RFC3339Nano))
		}
		if input.ResourceID != "" {
			q.Set("resource_id", input.ResourceID)
		}
		if input.OfferingID != "" {
			q.Set("offering_id", input.OfferingID)
		}
		if input.PartyContactID != "" {
			q.Set("party_contact_id", input.PartyContactID)
		}
		if input.SortBy != "" {
			q.Set("sort", input.SortBy)
		}
		if input.Page != 0 {
			q.Set("page", strconv.FormatInt(int64(input.Page), 10))
		}
		if input.PageSize != 0 {
			q.Set("limit", strconv.FormatInt(int64(input.PageSize), 10))
		}
		if input.After != "" {
			q.Set("after", input.After)
		}
		if input.Before != "" {
			q.Set("before", input.Before)
		}
		if input.Total != "" {
			q.Set("total", string(input.Total))
		}
		if input.ContactID != "" {
			q.Set("contact_id", input.ContactID)
		}
		if input.OccurrenceID != "" {
			q.Set("occurrence_id", input.OccurrenceID)
		}
		if input.SeriesID != "" {
			q.Set("series_id", input.SeriesID)
		}
		if len(input.Status) > 0 {
			vals := make([]string, len(input.Status))
			for i, v := range input.Status {
				vals[i] = string(v)
			}
			q["status"] = vals
		}
		if input.Language != "" {
			q.Set("language", string(input.Language))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListBookingsAll walks forward through every page of ListBookings with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListBookingsAll(ctx context.Context, input *FetchBookingsLocalizedInput, opts ...RequestOption) iter.Seq2[Booking, error] {
	return func(yield func(Booking, error) bool) {
		var zero Booking
		var in FetchBookingsLocalizedInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListBookingsAll: before is not supported; the iterator walks forward only"))
			return
		}
		in.Page = 0
		in.Total = "none"
		if in.PageSize == 0 {
			in.PageSize = 100
		}
		seen := map[string]struct{}{}
		for {
			if err := ctx.Err(); err != nil {
				yield(zero, err)
				return
			}
			out, err := c.ListBookings(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Bookings
			if page.Data == nil {
				yield(zero, errors.New("ListBookingsAll: response has no page"))
				return
			}
			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}
			if !page.HasNextPage {
				return
			}
			if page.NextCursor == "" {
				yield(zero, errors.New("ListBookingsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListBookingsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateBooking calls POST /v1/bookings (appointment.bookings.create).
//
// Creates a booking for an existing CRM contact and may message the customer at
// once. The booking is confirmed unless is_confirmed_immediately is false: then
// it is pending until staff confirm it in the web app, else it is cancelled
// when the hold ends and the customer may be told. Preview it first and send
// back the preview's write_inputs.
func (c *Client) CreateBooking(ctx context.Context, input *CreateBookingRequest, opts ...RequestOption) (*CreateBookingResult, error) {
	var out CreateBookingResult
	if err := c.callCreateBooking(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateBooking(ctx context.Context, input *CreateBookingRequest, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/bookings"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// GetBooking calls GET /v1/bookings/:id (appointment.bookings.get).
//
// GetBooking returns one booking with its time, status, places and agreed
// price. The customer's name is given also to a caller that may not read
// customer records; phone numbers and e-mail addresses are never included.
func (c *Client) GetBooking(ctx context.Context, input *FetchBookingsByIDLocalizedInput, opts ...RequestOption) (*GetBookingOutput, error) {
	var out GetBookingOutput
	if err := c.callGetBooking(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetBooking(ctx context.Context, input *FetchBookingsByIDLocalizedInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetBooking: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/bookings/%s", url.PathEscape(input.ID))
	q := url.Values{}
	{
		if input.WithAllocations {
			q.Set("with_allocations", "true")
		}
		if input.Language != "" {
			q.Set("language", string(input.Language))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// CancelBooking calls POST /v1/bookings/:id/cancel (appointment.bookings.cancel).
//
// Cancels a booking and may message the customer at once. Preview it first and
// send back the preview's write_inputs.
func (c *Client) CancelBooking(ctx context.Context, input *CancelBookingRequest, opts ...RequestOption) (*InventoryReceipt, error) {
	var out InventoryReceipt
	if err := c.callCancelBooking(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCancelBooking(ctx context.Context, input *CancelBookingRequest, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("CancelBooking: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/bookings/%s/cancel", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// PreviewCancelBooking calls POST /v1/bookings/:id/cancel/preview (appointment.bookings.preview_cancel).
//
// Returns what cancelling this booking would do: its terms, findings and
// review. Nothing is written; the cancellation needs the returned write_inputs.
func (c *Client) PreviewCancelBooking(ctx context.Context, input *PreviewCancelBookingInput, opts ...RequestOption) (*CancelBookingPreview, error) {
	var out CancelBookingPreview
	if err := c.callPreviewCancelBooking(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPreviewCancelBooking(ctx context.Context, input *PreviewCancelBookingInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("PreviewCancelBooking: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/bookings/%s/cancel/preview", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// RescheduleBooking calls POST /v1/bookings/:id/reschedule (appointment.bookings.reschedule).
//
// Moves a booking to another session or time and may message the customer at
// once. Preview it first and send back the preview's write_inputs.
func (c *Client) RescheduleBooking(ctx context.Context, input *RescheduleBookingRequest, opts ...RequestOption) (*RescheduleBookingResult, error) {
	var out RescheduleBookingResult
	if err := c.callRescheduleBooking(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callRescheduleBooking(ctx context.Context, input *RescheduleBookingRequest, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("RescheduleBooking: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/bookings/%s/reschedule", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// PreviewRescheduleBooking calls POST /v1/bookings/:id/reschedule/preview (appointment.bookings.preview_reschedule).
//
// Returns what moving this booking would do: its terms, findings and review.
// Nothing is written; the move needs the returned write_inputs.
func (c *Client) PreviewRescheduleBooking(ctx context.Context, input *PreviewRescheduleBookingInput, opts ...RequestOption) (*MoveBookingPreview, error) {
	var out MoveBookingPreview
	if err := c.callPreviewRescheduleBooking(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPreviewRescheduleBooking(ctx context.Context, input *PreviewRescheduleBookingInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("PreviewRescheduleBooking: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/bookings/%s/reschedule/preview", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// PreviewBooking calls POST /v1/bookings/preview (appointment.bookings.preview_create).
//
// Returns what creating this booking would do: its terms, findings and
// review. review.status says what the booking becomes: confirmed, unless
// is_confirmed_immediately is false or it joins the waitlist. A pending one is
// cancelled when review.hold_seconds end, unless staff confirm it in the web
// app, and the customer may be told. Nothing is written; the create needs the
// returned write_inputs.
func (c *Client) PreviewBooking(ctx context.Context, input *PreviewBookingInput, opts ...RequestOption) (*CreateBookingPreview, error) {
	var out CreateBookingPreview
	if err := c.callPreviewBooking(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPreviewBooking(ctx context.Context, input *PreviewBookingInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/bookings/preview"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// RecordPastBooking calls POST /v1/bookings/record (appointment.bookings.record).
//
// Records an appointment that has already ended. Sends nothing to the customer.
// Needs the administrator permission. Use one idempotency key per source
// record.
func (c *Client) RecordPastBooking(ctx context.Context, input *RecordPastBookingRequest, opts ...RequestOption) (*RecordPastBookingResult, error) {
	var out RecordPastBookingResult
	if err := c.callRecordPastBooking(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callRecordPastBooking(ctx context.Context, input *RecordPastBookingRequest, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/bookings/record"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// PreviewRecordPastBooking calls POST /v1/bookings/record/preview (appointment.bookings.preview_record).
//
// PreviewRecordPastBooking returns the terms and scheduling findings of
// recording a past appointment. Nothing is written; the record needs the
// returned write_inputs. Needs the administrator permission.
func (c *Client) PreviewRecordPastBooking(ctx context.Context, input *PreviewRecordBookingInput, opts ...RequestOption) (*RecordedPreview, error) {
	var out RecordedPreview
	if err := c.callPreviewRecordPastBooking(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPreviewRecordPastBooking(ctx context.Context, input *PreviewRecordBookingInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/bookings/record/preview"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
