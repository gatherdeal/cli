// Code generated automatically. DO NOT EDIT.
// Contract: appointment v1, bundle digest sha256:1baa65d1a7f0b7c2e72330827a89616174860756eef074f05436dd94b2edbdba.
package appointmentv1

import (
	"context"
	"encoding/json/jsontext"
	"net/http"
	"net/url"
)

// GetEffectiveSetting calls GET /v1/settings/effective (appointment.settings.get).
//
// GetEffectiveSetting returns the booking rules in effect for a service,
// an outlet or the organization: notice, cancellation, opening-hour and overlap
// rules.
func (c *Client) GetEffectiveSetting(ctx context.Context, input *GetEffectiveAppointmentSettingInput, opts ...RequestOption) (*GetEffectiveAppointmentSettingOutput, error) {
	var out GetEffectiveAppointmentSettingOutput
	if err := c.callGetEffectiveSetting(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetEffectiveSetting(ctx context.Context, input *GetEffectiveAppointmentSettingInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/settings/effective"
	q := url.Values{}
	if input != nil {
		if input.OfferingID != "" {
			q.Set("offering_id", input.OfferingID)
		}
		if input.OutletID != "" {
			q.Set("outlet_id", input.OutletID)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}
