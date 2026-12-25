// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:cf2e43e19f083b0ce1bd88c9072cae77bdfdb669c87eeddf8946678b547103ad.
package crmv1

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// ListDeals calls GET /v1/deals (crm.deals.list).
//
// ListDeals lists deals visible to the caller with their pipelines and stages.
// Use when browsing deals or finding deals in a pipeline or stage.
func (c *Client) ListDeals(ctx context.Context, input *ListDealsInput, opts ...RequestOption) (*ListDealsOutput, error) {
	var out ListDealsOutput
	if err := c.callListDeals(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListDeals(ctx context.Context, input *ListDealsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/deals"
	q := url.Values{}
	if input != nil {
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
		if input.SortBy != "" {
			q.Set("sort", input.SortBy)
		}
		if input.Filter != nil {
			filterJSON, err := json.Marshal(input.Filter)
			if err != nil {
				return fmt.Errorf("encode query parameter %q: %w", "filter", err)
			}
			q.Set("filter", base64.RawURLEncoding.EncodeToString(filterJSON))
		}
		if input.PipelineID != nil {
			q.Set("pipeline_id", *input.PipelineID)
		}
		if input.StageID != nil {
			q.Set("stage_id", *input.StageID)
		}
		if input.Query != "" {
			q.Set("q", input.Query)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListDealsAll walks forward through every page of ListDeals with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListDealsAll(ctx context.Context, input *ListDealsInput, opts ...RequestOption) iter.Seq2[DealBrief, error] {
	return func(yield func(DealBrief, error) bool) {
		var zero DealBrief
		var in ListDealsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListDealsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListDeals(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Deals
			if page.Data == nil {
				yield(zero, errors.New("ListDealsAll: response has no page"))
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
				yield(zero, errors.New("ListDealsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListDealsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateSalesPipelineDeal calls POST /v1/deals (crm.deals.create).
//
// Creates a deal in a given pipeline stage and returns its ID. Use when adding
// a sales opportunity.
func (c *Client) CreateSalesPipelineDeal(ctx context.Context, input *CreateSalesPipelineDealInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateSalesPipelineDeal(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateSalesPipelineDeal(ctx context.Context, input *CreateSalesPipelineDealInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/deals"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// GetDeal calls GET /v1/deals/:id (crm.deals.get).
//
// GetDeal retrieves one deal with its pipeline and stage. Use when a known
// deal's details or current revision are needed.
func (c *Client) GetDeal(ctx context.Context, input *GetDealInput, opts ...RequestOption) (*GetDealOutput, error) {
	var out GetDealOutput
	if err := c.callGetDeal(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetDeal(ctx context.Context, input *GetDealInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetDeal: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/deals/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// UpdateDeal calls PATCH /v1/deals/:id (crm.deals.update).
//
// UpdateDeal updates a deal's stage, priority, type or remark, using its
// current revision. Use when moving a deal through its pipeline or changing
// those details.
func (c *Client) UpdateDeal(ctx context.Context, input *UpdateDealInput, opts ...RequestOption) (*DealRevisionOutput, error) {
	var out DealRevisionOutput
	if err := c.callUpdateDeal(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callUpdateDeal(ctx context.Context, input *UpdateDealInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("UpdateDeal: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/deals/%s", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPatch, path, nil, body, out, raw, opts)
}

// ListDealContacts calls GET /v1/deals/:id/contacts (crm.deal_contacts.list).
//
// ListDealContacts lists the contacts linked to a deal that the caller may
// read. Use when the people on a deal are needed; pass contact_id to the
// contacts operations.
func (c *Client) ListDealContacts(ctx context.Context, input *ListDealContactsInput, opts ...RequestOption) (*ListDealContactsOutput, error) {
	var out ListDealContactsOutput
	if err := c.callListDealContacts(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListDealContacts(ctx context.Context, input *ListDealContactsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("ListDealContacts: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/deals/%s/contacts", url.PathEscape(input.ID))
	q := url.Values{}
	{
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
		if input.SortBy != "" {
			q.Set("sort", input.SortBy)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListDealContactsAll walks forward through every page of ListDealContacts with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListDealContactsAll(ctx context.Context, input *ListDealContactsInput, opts ...RequestOption) iter.Seq2[DealContact, error] {
	return func(yield func(DealContact, error) bool) {
		var zero DealContact
		var in ListDealContactsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListDealContactsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListDealContacts(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Contacts
			if page == nil {
				yield(zero, errors.New("ListDealContactsAll: response has no page"))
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
				yield(zero, errors.New("ListDealContactsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListDealContactsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}
