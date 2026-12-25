// Code generated automatically. DO NOT EDIT.
// Contract: identity v1, bundle digest sha256:70c381b90ad218179e6ff3c9dfeedd8579ac380342aa13079488b50465781c48.
package identityv1

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"net/http"
	"net/url"
)

// FetchOrganizationOpeningDays calls GET /v1/organizations/:id/opening-days (identity.organizations.opening_days.get).
//
// FetchOrganizationOpeningDays returns the hours that apply to the organization
// on each local date from from to to, at most 62 days. Precedence is
// already applied: the organization's special day covering a date, else its
// normal week. A closed day has empty intervals and a level; special_day,
// when present, is the reason, with its name and the public holiday it answers.
// Without special_day the normal week closes it. A public holiday nobody
// decided is open as normal. No level means no hours are stated, which differs
// from closed. Outlets can differ: ask the outlet's opening days for one
// outlet.
func (c *Client) FetchOrganizationOpeningDays(ctx context.Context, input *FetchOrganizationOpeningDaysInput, opts ...RequestOption) (*FetchOpeningDaysOutput, error) {
	var out FetchOpeningDaysOutput
	if err := c.callFetchOrganizationOpeningDays(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchOrganizationOpeningDays(ctx context.Context, input *FetchOrganizationOpeningDaysInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchOrganizationOpeningDays: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/organizations/%s/opening-days", url.PathEscape(input.OrganizationID))
	q := url.Values{}
	{
		if input.From != "" {
			q.Set("from", input.From)
		}
		if input.To != "" {
			q.Set("to", input.To)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}
