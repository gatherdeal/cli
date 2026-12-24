// Code generated automatically. DO NOT EDIT.
// Contract: appointment v1, bundle digest sha256:1baa65d1a7f0b7c2e72330827a89616174860756eef074f05436dd94b2edbdba.
package appointmentv1

import (
	"context"
	"encoding/json/jsontext"
	"net/http"
	"net/url"
	"strconv"
)

// SearchAvailability calls GET /v1/availability (appointment.availability.get).
//
// SearchAvailability lists the times at which a service can be booked within a
// range of dates: free times of an on_demand service, or sessions with enough
// free places of a scheduled one.
//
// API keys and delegated logins get only times that need no staff confirmation:
// never a refused time, nor a session that conflicts with opening hours,
// time off or closures. Listing a time does not reserve it. Overlaps of a
// customer are checked only when attendee_id is given. An empty list may come
// without a reason, for example for an inactive service or dates outside the
// booking window. A large result can exceed the size limits of some clients:
// ask for a few days at a time.
func (c *Client) SearchAvailability(ctx context.Context, input *FetchAvailabilityLocalizedInput, opts ...RequestOption) (*SearchAvailabilityOutput, error) {
	var out SearchAvailabilityOutput
	if err := c.callSearchAvailability(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callSearchAvailability(ctx context.Context, input *FetchAvailabilityLocalizedInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/availability"
	q := url.Values{}
	if input != nil {
		if input.AttendeeID != "" {
			q.Set("attendee_id", input.AttendeeID)
		}
		if input.OfferingID != "" {
			q.Set("offering_id", input.OfferingID)
		}
		if input.FromDate != "" {
			q.Set("from_date", input.FromDate)
		}
		if input.UntilDate != "" {
			q.Set("until_date", input.UntilDate)
		}
		if input.DurationMinutes != 0 {
			q.Set("duration_minutes", strconv.FormatInt(int64(input.DurationMinutes), 10))
		}
		if input.PlaceCount != 0 {
			q.Set("place_count", strconv.FormatInt(int64(input.PlaceCount), 10))
		}
		if input.Limit != nil {
			q.Set("limit", strconv.FormatInt(int64(*input.Limit), 10))
		}
		if len(input.Choices) > 0 {
			q["choices"] = input.Choices
		}
		if len(input.AdditionalStaff) > 0 {
			q["additional_staff"] = input.AdditionalStaff
		}
		if input.Language != "" {
			q.Set("language", string(input.Language))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}
