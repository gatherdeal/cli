// Code generated automatically. DO NOT EDIT.
// Contract: appointment v1, bundle digest sha256:7e9c7adf5e68a1e23db9340bfe4ae328cf2ef3e8869eaa7a3b22d8e41d829c15.
package appointmentv1

import (
	"context"
	"encoding/json/jsontext"
	"net/http"
	"net/url"
)

// GetEffectiveWeek calls GET /v1/availability/effective-week (appointment.effective_weeks.get).
//
// GetEffectiveWeek returns the opening hours of seven days as they apply, with
// closures, extra openings and time off taken into account. Existing bookings
// are not considered: use availability to find free times.
func (c *Client) GetEffectiveWeek(ctx context.Context, input *EffectiveWeekInput, opts ...RequestOption) (*EffectiveWeekOutput, error) {
	var out EffectiveWeekOutput
	if err := c.callGetEffectiveWeek(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetEffectiveWeek(ctx context.Context, input *EffectiveWeekInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/availability/effective-week"
	q := url.Values{}
	if input != nil {
		if len(input.ResourceIDs) > 0 {
			q["resource_id"] = input.ResourceIDs
		}
		if input.OutletID != "" {
			q.Set("outlet_id", input.OutletID)
		}
		if input.FromDate != "" {
			q.Set("from_date", input.FromDate)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}
